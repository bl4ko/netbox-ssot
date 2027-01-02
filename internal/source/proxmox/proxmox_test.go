package proxmox

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/luthermonson/go-proxmox"
)

func TestProxmoxOSTypeToPlatformName(t *testing.T) {
	tests := []struct {
		name   string
		osType string
		want   string
	}{
		{name: "linux 2.6 kernel", osType: "l26", want: "Other 2.6.x Linux (64-bit)"},
		{name: "windows 11", osType: "win11", want: "Windows 11"},
		{name: "windows 10", osType: "win10", want: "Windows 10"},
		{name: "empty type", osType: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := proxmoxOSTypeToPlatformName(tt.osType); got != tt.want {
				t.Errorf("proxmoxOSTypeToPlatformName(%q) = %q, want %q", tt.osType, got, tt.want)
			}
		})
	}
}

func TestSyncVMsReturnsErrorWhenFailedVMsOutnumberNodes(t *testing.T) {
	testLogger, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "test")
	nbi := inventory.NewNetboxInventory(ctx, testLogger, &parser.NetboxConfig{}, false)
	nbi.NetboxAPI = service.FailingMockNetboxClient

	vms := make([]*proxmox.VirtualMachine, 0, 3)
	for i := range 3 {
		vms = append(vms, &proxmox.VirtualMachine{
			Name:                 fmt.Sprintf("vm%d", i),
			Status:               "stopped",
			VirtualMachineConfig: &proxmox.VirtualMachineConfig{},
		})
	}
	ps := &ProxmoxSource{
		Config: common.Config{
			Logger:       testLogger,
			Ctx:          ctx,
			SourceConfig: &parser.SourceConfig{Name: "test"},
		},
		Vms: map[string][]*proxmox.VirtualMachine{"node1": vms},
	}

	done := make(chan error, 1)
	go func() { done <- ps.syncVMs(nbi) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("syncVMs() error = nil, want platform creation error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("syncVMs() did not return: error fan-out deadlocked")
	}
}

func TestExtractVMNetMeta(t *testing.T) {
	t.Parallel()

	vm := &proxmox.VirtualMachine{
		VirtualMachineConfig: &proxmox.VirtualMachineConfig{
			Nets: map[string]string{
				"net0": "virtio=bc:24:11:aa:bb:cc,bridge=vmbr0",
				"net1": "e1000=52:54:00:11:22:33,bridge=vmbr1",
			},
			IPConfigs: map[string]string{
				"ipconfig0": "ip=dhcp,ip6=auto",
				"ipconfig1": "ip=10.20.0.5/24,gw=10.20.0.1,ip6=2001:db8::5/64,gw6=2001:db8::1",
			},
		},
	}

	meta := extractVMNetMeta(vm)
	if !meta.configuredMACs["BC:24:11:AA:BB:CC"] || !meta.configuredMACs["52:54:00:11:22:33"] {
		t.Fatalf("configuredMACs = %v, want both NIC MACs", meta.configuredMACs)
	}
	if got := meta.ipStatus("ipv4", "BC:24:11:AA:BB:CC", "eth0"); *got != objects.IPAddressStatusDHCP {
		t.Errorf("net0 ipv4 status = %v, want DHCP", *got)
	}
	if got := meta.ipStatus("ipv6", "BC:24:11:AA:BB:CC", "eth0"); *got != objects.IPAddressStatusSLAAC {
		t.Errorf("net0 ipv6 status = %v, want SLAAC", *got)
	}
	if got := meta.ipStatus("ipv4", "52:54:00:11:22:33", "eth1"); *got != objects.IPAddressStatusActive {
		t.Errorf("net1 ipv4 status = %v, want Active", *got)
	}
	if meta.defaultGW4 != "10.20.0.1" {
		t.Errorf("defaultGW4 = %q, want 10.20.0.1", meta.defaultGW4)
	}
	if meta.defaultGW6 != "2001:db8::1" {
		t.Errorf("defaultGW6 = %q, want 2001:db8::1", meta.defaultGW6)
	}
}

func TestExtractContainerNetMeta(t *testing.T) {
	t.Parallel()

	ct := &proxmox.Container{
		ContainerConfig: &proxmox.ContainerConfig{
			Nets: map[string]string{
				"net0": "name=eth0,bridge=vmbr0,hwaddr=bc:24:11:01:02:03,ip=dhcp,ip6=auto",
				"net1": "name=eth1,bridge=vmbr1,hwaddr=bc:24:11:04:05:06,ip=10.10.0.20/24,gw=10.10.0.1,ip6=dhcp",
			},
		},
	}

	meta := extractContainerNetMeta(ct)
	if got := meta.ipStatus("ipv4", "BC:24:11:01:02:03", "eth0"); *got != objects.IPAddressStatusDHCP {
		t.Errorf("eth0 ipv4 status = %v, want DHCP", *got)
	}
	if got := meta.ipStatus("ipv6", "BC:24:11:01:02:03", "eth0"); *got != objects.IPAddressStatusSLAAC {
		t.Errorf("eth0 ipv6 status = %v, want SLAAC", *got)
	}
	if got := meta.ipStatus("ipv4", "", "eth1"); *got != objects.IPAddressStatusActive {
		t.Errorf("eth1 ipv4 status = %v, want Active", *got)
	}
	if got := meta.ipStatus("ipv6", "", "eth1"); *got != objects.IPAddressStatusDHCP {
		t.Errorf("eth1 ipv6 status = %v, want DHCP", *got)
	}
	if meta.defaultGW4 != "10.10.0.1" {
		t.Errorf("defaultGW4 = %q, want 10.10.0.1", meta.defaultGW4)
	}
}

func writeProxmoxTestJSON(t *testing.T, w http.ResponseWriter, status int, v interface{}) {
	t.Helper()
	resp, err := json.Marshal(v)
	if err != nil {
		t.Errorf("marshal test response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	_, _ = w.Write(resp)
}

func newProxmoxTestInventory(ctx context.Context, t *testing.T, l *logger.Logger) (
	*inventory.NetboxInventory,
	map[string]string,
	map[string]int,
	*map[string]interface{},
) {
	t.Helper()
	ipStatuses := map[string]string{}
	ipIDs := map[string]int{}
	vmPatch := map[string]interface{}{}
	nextID := 100
	ssotTags := []*objects.Tag{{Name: constants.SsotTagName, Slug: constants.SsotTagName}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			if r.URL.Path == "/api/status" || r.URL.Path == "/api/status/" {
				_, _ = io.WriteString(w, `{"netbox-version":"4.2.10"}`)
				return
			}
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		case http.MethodPost:
			body, _ := io.ReadAll(r.Body)
			var payload map[string]interface{}
			_ = json.Unmarshal(body, &payload)
			nextID++
			switch r.URL.Path {
			case string(constants.VMInterfacesAPIPath):
				name, _ := payload["name"].(string)
				writeProxmoxTestJSON(t, w, http.StatusCreated, &objects.VMInterface{
					NetboxObject: objects.NetboxObject{ID: nextID, Tags: ssotTags},
					Name:         name,
					VM:           &objects.VM{NetboxObject: objects.NetboxObject{ID: 1}},
				})
			case string(constants.IPAddressesAPIPath):
				addr, _ := payload["address"].(string)
				statusVal, _ := payload["status"].(string)
				ipStatuses[addr] = statusVal
				ipIDs[addr] = nextID
				writeProxmoxTestJSON(t, w, http.StatusCreated, &objects.IPAddress{
					NetboxObject: objects.NetboxObject{ID: nextID, Tags: ssotTags},
					Address:      addr,
					Status:       &objects.IPAddressStatus{Choice: objects.Choice{Value: statusVal}},
				})
			case string(constants.VirtualMachinesAPIPath):
				name, _ := payload["name"].(string)
				writeProxmoxTestJSON(t, w, http.StatusCreated, &objects.VM{
					NetboxObject: objects.NetboxObject{ID: 1, Tags: ssotTags},
					Name:         name,
					Cluster:      &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 1}},
				})
			default:
				delete(payload, "tags")
				payload["id"] = nextID
				writeProxmoxTestJSON(t, w, http.StatusCreated, payload)
			}
		case http.MethodPatch:
			body, _ := io.ReadAll(r.Body)
			var payload map[string]interface{}
			_ = json.Unmarshal(body, &payload)
			if r.URL.Path == string(constants.VirtualMachinesAPIPath)+"1/" {
				for k, v := range payload {
					vmPatch[k] = v
				}
				writeProxmoxTestJSON(t, w, http.StatusOK, &objects.VM{
					NetboxObject: objects.NetboxObject{ID: 1},
					Name:         "test-vm",
					Cluster:      &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 1}},
				})
				return
			}
			writeProxmoxTestJSON(t, w, http.StatusOK, &objects.VMInterface{
				NetboxObject: objects.NetboxObject{ID: nextID},
				VM:           &objects.VM{NetboxObject: objects.NetboxObject{ID: 1}},
			})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)

	parsedURL, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse mock URL: %v", err)
	}
	port, err := strconv.Atoi(parsedURL.Port())
	if err != nil {
		t.Fatalf("parse mock port: %v", err)
	}

	nbi := inventory.NewNetboxInventory(ctx, l, &parser.NetboxConfig{
		HTTPScheme: "http",
		Hostname:   parsedURL.Hostname(),
		Port:       port,
		APIToken:   "test",
		Timeout:    constants.DefaultAPITimeout,
	}, true)
	if err := nbi.Init(); err != nil {
		t.Fatalf("nbi.Init() error = %v", err)
	}
	nbi.DryRun = false
	nbi.NetboxAPI.DryRun = false
	return nbi, ipStatuses, ipIDs, &vmPatch
}

func patchNestedID(patch map[string]interface{}, field string) int {
	if nested, ok := patch[field].(map[string]interface{}); ok {
		if id, ok := nested["id"].(float64); ok {
			return int(id)
		}
	}
	if id, ok := patch[field].(float64); ok {
		return int(id)
	}
	return 0
}

func TestSyncVMNetworksPrimaryIPAndStatus(t *testing.T) {
	testLogger, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "test")
	nbi, ipStatuses, ipIDs, vmPatch := newProxmoxTestInventory(ctx, t, testLogger)

	vm := &proxmox.VirtualMachine{
		Name: "test-vm",
		VirtualMachineConfig: &proxmox.VirtualMachineConfig{
			Nets: map[string]string{
				"net0": "virtio=bc:24:11:aa:bb:cc,bridge=vmbr0",
			},
			IPConfigs: map[string]string{
				"ipconfig0": "ip=dhcp,ip6=auto",
			},
		},
	}
	ps := &ProxmoxSource{
		Config: common.Config{
			Logger:        testLogger,
			Ctx:           ctx,
			SourceConfig:  &parser.SourceConfig{Name: "test"},
			SourceNameTag: &objects.Tag{Name: "test", Slug: "test"},
			SourceTypeTag: &objects.Tag{Name: "proxmox", Slug: "proxmox"},
		},
		VMIfaces: map[string][]*proxmox.AgentNetworkIface{
			"test-vm": {
				{
					Name:            "docker0",
					HardwareAddress: "02:42:ac:11:00:01",
					IPAddresses: []*proxmox.AgentNetworkIPAddress{
						{IPAddressType: "ipv4", IPAddress: "172.17.0.1", Prefix: 16},
						{IPAddressType: "ipv6", IPAddress: "fe80::1", Prefix: 64},
					},
				},
				{
					Name:            "eth0",
					HardwareAddress: "bc:24:11:aa:bb:cc",
					IPAddresses: []*proxmox.AgentNetworkIPAddress{
						{IPAddressType: "ipv4", IPAddress: "10.0.0.50", Prefix: 24},
						{IPAddressType: "ipv6", IPAddress: "2001:db8::50", Prefix: 64},
					},
				},
			},
		},
	}

	nbVM, err := nbi.AddVM(ctx, &objects.VM{
		Name:    "test-vm",
		Cluster: &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 1}},
	})
	if err != nil {
		t.Fatalf("AddVM() error = %v", err)
	}

	if err := ps.syncVMNetworks(nbi, vm, nbVM); err != nil {
		t.Fatalf("syncVMNetworks() error = %v", err)
	}

	if got := ipStatuses["10.0.0.50/24"]; got != objects.IPAddressStatusDHCP.Value {
		t.Errorf("10.0.0.50/24 status = %q, want %q", got, objects.IPAddressStatusDHCP.Value)
	}
	if got := ipStatuses["2001:db8::50/64"]; got != objects.IPAddressStatusSLAAC.Value {
		t.Errorf("2001:db8::50/64 status = %q, want %q", got, objects.IPAddressStatusSLAAC.Value)
	}
	if got := ipStatuses["172.17.0.1/16"]; got != objects.IPAddressStatusActive.Value {
		t.Errorf("172.17.0.1/16 status = %q, want %q", got, objects.IPAddressStatusActive.Value)
	}

	wantV4ID := ipIDs["10.0.0.50/24"]
	wantV6ID := ipIDs["2001:db8::50/64"]
	if got := patchNestedID(*vmPatch, "primary_ip4"); got != wantV4ID {
		t.Errorf("primary_ip4 = %d, want %d (eth0, not docker0)", got, wantV4ID)
	}
	if got := patchNestedID(*vmPatch, "primary_ip6"); got != wantV6ID {
		t.Errorf("primary_ip6 = %d, want %d (eth0 global, not link-local)", got, wantV6ID)
	}
}

func TestSyncContainerNetworksPrimaryIPAndStatus(t *testing.T) {
	testLogger, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "test")
	nbi, ipStatuses, ipIDs, vmPatch := newProxmoxTestInventory(ctx, t, testLogger)

	ct := &proxmox.Container{
		Name: "test-vm",
		ContainerConfig: &proxmox.ContainerConfig{
			Nets: map[string]string{
				"net0": "name=eth0,bridge=vmbr0,hwaddr=bc:24:11:01:02:03,ip=dhcp",
				"net1": "name=eth1,bridge=vmbr1,hwaddr=bc:24:11:04:05:06,ip=10.10.0.20/24,gw=10.10.0.1,ip6=auto",
			},
		},
	}
	ps := &ProxmoxSource{
		Config: common.Config{
			Logger:        testLogger,
			Ctx:           ctx,
			SourceConfig:  &parser.SourceConfig{Name: "test"},
			SourceNameTag: &objects.Tag{Name: "test", Slug: "test"},
			SourceTypeTag: &objects.Tag{Name: "proxmox", Slug: "proxmox"},
		},
		ContainerIfaces: map[string][]*proxmox.ContainerInterface{
			"test-vm": {
				{
					Name:   "eth0",
					HWAddr: "bc:24:11:01:02:03",
					Inet:   "192.168.50.10/24",
					Inet6:  "fe80::1/64",
				},
				{
					Name:   "eth1",
					HWAddr: "bc:24:11:04:05:06",
					Inet:   "10.10.0.20/24",
					Inet6:  "2001:db8::20/64",
				},
			},
		},
	}

	nbCT, err := nbi.AddVM(ctx, &objects.VM{
		Name:    "test-vm",
		Cluster: &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 1}},
	})
	if err != nil {
		t.Fatalf("AddVM() error = %v", err)
	}

	if err := ps.syncContainerNetworks(nbi, ct, nbCT); err != nil {
		t.Fatalf("syncContainerNetworks() error = %v", err)
	}

	if got := ipStatuses["192.168.50.10/24"]; got != objects.IPAddressStatusDHCP.Value {
		t.Errorf("192.168.50.10/24 status = %q, want %q", got, objects.IPAddressStatusDHCP.Value)
	}
	if got := ipStatuses["10.10.0.20/24"]; got != objects.IPAddressStatusActive.Value {
		t.Errorf("10.10.0.20/24 status = %q, want %q", got, objects.IPAddressStatusActive.Value)
	}
	if got := ipStatuses["2001:db8::20/64"]; got != objects.IPAddressStatusSLAAC.Value {
		t.Errorf("2001:db8::20/64 status = %q, want %q", got, objects.IPAddressStatusSLAAC.Value)
	}

	wantV4ID := ipIDs["10.10.0.20/24"]
	wantV6ID := ipIDs["2001:db8::20/64"]
	if got := patchNestedID(*vmPatch, "primary_ip4"); got != wantV4ID {
		t.Errorf("primary_ip4 = %d, want %d (default gateway subnet)", got, wantV4ID)
	}
	if got := patchNestedID(*vmPatch, "primary_ip6"); got != wantV6ID {
		t.Errorf("primary_ip6 = %d, want %d (global IPv6, not fe80::)", got, wantV6ID)
	}
}

func TestClampUint64ToInt(t *testing.T) {
	tests := []struct {
		name  string
		input uint64
		want  int
	}{
		{"zero", 0, 0},
		{"normal value", 4096, 4096},
		{"max int", uint64(math.MaxInt), math.MaxInt},
		{"overflow clamped", math.MaxUint64, math.MaxInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := clampUint64ToInt(tt.input); got != tt.want {
				t.Errorf("clampUint64ToInt(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestSyncNodeNetworksInterfaceAttributes(t *testing.T) {
	const nodeName = "pve1"
	mockServer := service.CreateMockServer()
	t.Cleanup(mockServer.Close)
	service.MockNetboxClient.BaseURL = mockServer.URL
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	nbi := inventory.MockInventory
	nbHost := &objects.Device{NetboxObject: objects.NetboxObject{ID: 901}, Name: nodeName}
	ps := &ProxmoxSource{
		Config: common.Config{
			Logger:        l,
			Ctx:           context.WithValue(context.Background(), constants.CtxSourceKey, "proxmox-test"),
			SourceConfig:  &parser.SourceConfig{Name: "proxmox-test"},
			SourceNameTag: &objects.Tag{Name: "proxmox-test"},
			SourceTypeTag: &objects.Tag{Name: "proxmox"},
		},
		NetboxNodes: map[string]*objects.Device{nodeName: nbHost},
		NodeIfaces: map[string][]*proxmox.NodeNetwork{nodeName: {
			{Iface: "eno1", Type: "eth"},
			{Iface: "bond0", Type: "bond"},
			{Iface: "vmbr0", Type: "bridge"},
			{Iface: "vmbr1", Type: "bridge", BridgeVLANAware: 1},
			{Iface: "vmbr0.100", Type: "vlan", VLANID: "100"},
			{Iface: "vmbr0.999", Type: "vlan", VLANID: "999"},
		}},
	}
	if err := ps.syncNodeNetworks(nbi, &proxmox.Node{Name: nodeName}); err != nil {
		t.Fatalf("syncNodeNetworks() error = %v", err)
	}

	tests := []struct {
		name      string
		wantType  objects.InterfaceType
		wantMode  string
		wantVlans int
	}{
		{name: "eno1", wantType: objects.OtherInterfaceType},
		{name: "bond0", wantType: objects.LAGInterfaceType},
		{name: "vmbr0", wantType: objects.BridgeInterfaceType},
		{name: "vmbr1", wantType: objects.BridgeInterfaceType, wantMode: "tagged-all"},
		{name: "vmbr0.100", wantType: objects.VirtualInterfaceType, wantMode: "tagged", wantVlans: 1},
		{name: "vmbr0.999", wantType: objects.VirtualInterfaceType, wantMode: "tagged"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface, ok := nbi.GetInterface(tt.name, nbHost.ID)
			if !ok {
				t.Fatal("interface was not synced")
			}
			if iface.Type.Value != tt.wantType.Value {
				t.Errorf("type = %s, want %s", iface.Type.Value, tt.wantType.Value)
			}
			mode := ""
			if iface.Mode != nil {
				mode = iface.Mode.Value
			}
			if mode != tt.wantMode || len(iface.TaggedVlans) != tt.wantVlans {
				t.Errorf("mode, vlans = %q, %d, want %q, %d", mode, len(iface.TaggedVlans), tt.wantMode, tt.wantVlans)
			}
		})
	}
}

func TestProxmoxInitAuthentication(t *testing.T) {
	t.Run("api token authentication", func(t *testing.T) {
		pveID := strings.Join([]string{"svc@pve", "netbox-ssot"}, "!")
		pveVal := strings.Join([]string{"example", "test", "value"}, "-")
		wantAuth := "PVEAPIToken=" + pveID + "=" + pveVal
		var ticketCalled atomic.Bool
		var authChecks atomic.Int32

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api2/json/access/ticket" {
				ticketCalled.Store(true)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if got := r.Header.Get("Authorization"); got != wantAuth {
				t.Errorf("%s Authorization = %q, want %q", r.URL.Path, got, wantAuth)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			authChecks.Add(1)
			switch r.URL.Path {
			case "/api2/json/cluster/status":
				writeProxmoxTestJSON(t, w, http.StatusOK, map[string]any{
					"data": []map[string]any{
						{"id": "cluster", "name": "pve-cluster", "type": "cluster"},
					},
				})
			case "/api2/json/nodes":
				writeProxmoxTestJSON(t, w, http.StatusOK, map[string]any{"data": []any{}})
			default:
				t.Errorf("unexpected request path: %s", r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("parse server url: %v", err)
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil {
			t.Fatalf("parse server port: %v", err)
		}
		l, err := logger.New("", logger.ERROR)
		if err != nil {
			t.Fatalf("logger: %v", err)
		}

		ps := &ProxmoxSource{
			Config: common.Config{
				Logger: l,
				Ctx:    context.WithValue(context.Background(), constants.CtxSourceKey, "pve-token"),
				SourceConfig: &parser.SourceConfig{
					Name:           "pve-token",
					HTTPScheme:     parser.HTTP,
					Hostname:       u.Hostname(),
					Port:           port,
					APITokenID:     pveID,
					APITokenSecret: pveVal,
					ValidateCert:   false,
				},
			},
		}

		if err := ps.Init(); err != nil {
			t.Fatalf("Init() error = %v", err)
		}
		if ticketCalled.Load() {
			t.Fatal("expected /access/ticket not to be called when using API token")
		}
		if authChecks.Load() < 2 {
			t.Fatalf("expected at least 2 authenticated requests, got %d", authChecks.Load())
		}
		if ps.Cluster == nil || ps.Cluster.Name != "pve-cluster" {
			t.Fatalf("Cluster = %+v, want cluster named pve-cluster", ps.Cluster)
		}
	})

	t.Run("username and password authentication", func(t *testing.T) {
		var ticketCalled atomic.Bool

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.Header.Get("Authorization"), "PVEAPIToken=") {
				t.Errorf("unexpected PVEAPIToken header on credential auth: %q", r.Header.Get("Authorization"))
			}
			if r.URL.Path == "/api2/json/access/ticket" {
				ticketCalled.Store(true)
				writeProxmoxTestJSON(t, w, http.StatusOK, map[string]any{
					"data": map[string]any{
						"ticket":              "PVE:test-ticket",
						"CSRFPreventionToken": "test-csrf",
						"username":            "svc@pve",
					},
				})
				return
			}
			if !strings.Contains(r.Header.Get("Cookie"), "PVEAuthCookie=PVE:test-ticket") {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			switch r.URL.Path {
			case "/api2/json/cluster/status":
				writeProxmoxTestJSON(t, w, http.StatusOK, map[string]any{
					"data": []map[string]any{
						{"id": "cluster", "name": "pve-cluster", "type": "cluster"},
					},
				})
			case "/api2/json/nodes":
				writeProxmoxTestJSON(t, w, http.StatusOK, map[string]any{"data": []any{}})
			default:
				t.Errorf("unexpected request path: %s", r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatalf("parse server url: %v", err)
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil {
			t.Fatalf("parse server port: %v", err)
		}
		l, err := logger.New("", logger.ERROR)
		if err != nil {
			t.Fatalf("logger: %v", err)
		}

		ps := &ProxmoxSource{
			Config: common.Config{
				Logger: l,
				Ctx:    context.WithValue(context.Background(), constants.CtxSourceKey, "pve-creds"),
				SourceConfig: &parser.SourceConfig{
					Name:         "pve-creds",
					HTTPScheme:   parser.HTTP,
					Hostname:     u.Hostname(),
					Port:         port,
					Username:     "svc@pve",
					Password:     "secret",
					ValidateCert: false,
				},
			},
		}

		if err := ps.Init(); err != nil {
			t.Fatalf("Init() error = %v", err)
		}
		if !ticketCalled.Load() {
			t.Fatal("expected /access/ticket to be called for username/password auth")
		}
		if ps.Cluster == nil || ps.Cluster.Name != "pve-cluster" {
			t.Fatalf("Cluster = %+v, want cluster named pve-cluster", ps.Cluster)
		}
	})
}
