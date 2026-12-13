package ovirt

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	ovirtsdk4 "github.com/ovirt/go-ovirt"
)

func newTestOVirtSource(t *testing.T, interfaceFilter string) *OVirtSource {
	t.Helper()
	testLogger, err := logger.New("", 1)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	return &OVirtSource{
		Config: common.Config{
			Logger: testLogger,
			Ctx:    context.WithValue(context.Background(), constants.CtxSourceKey, "test"),
			SourceConfig: &parser.SourceConfig{
				Name:            "test",
				InterfaceFilter: interfaceFilter,
			},
		},
	}
}

func newTestNic(name, id, mac string) *ovirtsdk4.Nic {
	return ovirtsdk4.NewNicBuilder().
		Name(name).
		Id(id).
		Mac(ovirtsdk4.NewMacBuilder().Address(mac).MustBuild()).
		MustBuild()
}

func TestCollectVMNicData(t *testing.T) {
	o := newTestOVirtSource(t, "docker.*")
	vm := ovirtsdk4.NewVmBuilder().
		Name("test-vm").
		NicsOfAny(
			newTestNic("nic1", "nic-id-1", "56:6f:be:6a:03:21"),
			newTestNic("eth1", "nic-id-2", "56:6f:be:6a:03:26"),
			newTestNic("docker0", "nic-id-3", "56:6f:be:6a:03:27"),
		).
		MustBuild()

	nicsData, err := o.collectVMNicData(nil, vm)
	if err != nil {
		t.Fatalf("collectVMNicData() error = %v", err)
	}
	if len(nicsData) != 2 {
		t.Fatalf("collectVMNicData() returned %d nics, want 2 (docker0 filtered out)", len(nicsData))
	}
	want := []struct {
		name string
		id   string
		mac  string
	}{
		{"nic1", "nic-id-1", "56:6F:BE:6A:03:21"},
		{"eth1", "nic-id-2", "56:6F:BE:6A:03:26"},
	}
	for i, w := range want {
		if nicsData[i].name != w.name {
			t.Errorf("nicsData[%d].name = %q, want %q", i, nicsData[i].name, w.name)
		}
		if nicsData[i].id != w.id {
			t.Errorf("nicsData[%d].id = %q, want %q", i, nicsData[i].id, w.id)
		}
		if nicsData[i].mac != w.mac {
			t.Errorf("nicsData[%d].mac = %q, want %q (uppercase)", i, nicsData[i].mac, w.mac)
		}
	}
}

func TestCollectVMNicDataNoNics(t *testing.T) {
	o := newTestOVirtSource(t, "")
	vm := ovirtsdk4.NewVmBuilder().Name("test-vm").MustBuild()

	nicsData, err := o.collectVMNicData(nil, vm)
	if err != nil {
		t.Fatalf("collectVMNicData() error = %v", err)
	}
	if len(nicsData) != 0 {
		t.Fatalf("collectVMNicData() returned %d nics, want 0", len(nicsData))
	}
}

func TestOVirtVMNicEnabled(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		nic  *ovirtsdk4.Nic
		want bool
	}{
		{
			name: "plugged and linked",
			nic:  ovirtsdk4.NewNicBuilder().Plugged(true).Linked(true).MustBuild(),
			want: true,
		},
		{
			name: "unplugged and linked",
			nic:  ovirtsdk4.NewNicBuilder().Plugged(false).Linked(true).MustBuild(),
			want: false,
		},
		{
			name: "plugged and unlinked",
			nic:  ovirtsdk4.NewNicBuilder().Plugged(true).Linked(false).MustBuild(),
			want: false,
		},
		{
			name: "unplugged and unlinked",
			nic:  ovirtsdk4.NewNicBuilder().Plugged(false).Linked(false).MustBuild(),
			want: false,
		},
		{
			name: "unset defaults to enabled",
			nic:  ovirtsdk4.NewNicBuilder().MustBuild(),
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ovirtVMNicEnabled(tt.nic); got != tt.want {
				t.Errorf("ovirtVMNicEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func writeTestJSON(t *testing.T, w http.ResponseWriter, status int, v interface{}) {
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

func TestSyncVMInterfacesEnabledState(t *testing.T) {
	recorded := map[string]bool{}
	nextID := 10
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			if r.URL.Path == string(constants.VMInterfacesAPIPath) {
				name, _ := payload["name"].(string)
				enabled, _ := payload["enabled"].(bool)
				recorded[name] = enabled
				writeTestJSON(t, w, http.StatusCreated, &objects.VMInterface{
					NetboxObject: objects.NetboxObject{ID: nextID},
					Name:         name,
					Enabled:      enabled,
					VM:           &objects.VM{NetboxObject: objects.NetboxObject{ID: 1}},
				})
				return
			}
			delete(payload, "tags")
			payload["id"] = nextID
			writeTestJSON(t, w, http.StatusCreated, payload)
		case http.MethodPatch:
			writeTestJSON(t, w, http.StatusOK, &objects.VMInterface{
				NetboxObject: objects.NetboxObject{ID: nextID},
				VM:           &objects.VM{NetboxObject: objects.NetboxObject{ID: 1}},
			})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer mockServer.Close()

	parsedURL, err := url.Parse(mockServer.URL)
	if err != nil {
		t.Fatalf("parse mock URL: %v", err)
	}
	port, err := strconv.Atoi(parsedURL.Port())
	if err != nil {
		t.Fatalf("parse mock port: %v", err)
	}

	o := newTestOVirtSource(t, "")
	o.SourceNameTag = &objects.Tag{Name: "test", Slug: "test"}
	o.SourceTypeTag = &objects.Tag{Name: "ovirt", Slug: "ovirt"}
	nbi := inventory.NewNetboxInventory(o.Ctx, o.Logger, &parser.NetboxConfig{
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

	nicDisabled := ovirtsdk4.NewNicBuilder().
		Name("nic1").
		Id("nic-1").
		Plugged(true).
		Linked(false).
		Mac(ovirtsdk4.NewMacBuilder().Address("56:6f:be:6a:03:21").MustBuild()).
		MustBuild()
	nicUnreportedDisabled := ovirtsdk4.NewNicBuilder().
		Name("nic2").
		Id("nic-2").
		Plugged(false).
		Linked(true).
		MustBuild()
	reportedMatched := ovirtsdk4.NewReportedDeviceBuilder().
		Type("network").
		Name("eth0").
		Description("").
		Mac(ovirtsdk4.NewMacBuilder().Address("56:6f:be:6a:03:21").MustBuild()).
		MustBuild()
	reportedUnmatched := ovirtsdk4.NewReportedDeviceBuilder().
		Type("network").
		Name("eth1").
		Description("").
		Mac(ovirtsdk4.NewMacBuilder().Address("56:6f:be:6a:99:99").MustBuild()).
		MustBuild()

	vm := ovirtsdk4.NewVmBuilder().
		Name("test-vm").
		NicsOfAny(nicDisabled, nicUnreportedDisabled).
		ReportedDevicesOfAny(reportedMatched, reportedUnmatched).
		MustBuild()
	nbVM := &objects.VM{NetboxObject: objects.NetboxObject{ID: 1}, Name: "test-vm"}

	if err := o.syncVMInterfaces(nbi, vm, nbVM); err != nil {
		t.Fatalf("syncVMInterfaces() error = %v", err)
	}

	want := map[string]bool{
		"eth0": false,
		"eth1": true,
		"nic2": false,
	}
	for name, wantEnabled := range want {
		got, ok := recorded[name]
		if !ok {
			t.Errorf("interface %q was not created", name)
			continue
		}
		if got != wantEnabled {
			t.Errorf("interface %q enabled = %v, want %v", name, got, wantEnabled)
		}
	}
}

func TestOVirtBootProtocolToIPStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		bp     ovirtsdk4.BootProtocol
		exists bool
		want   objects.IPAddressStatus
	}{
		{name: "dhcp", bp: ovirtsdk4.BOOTPROTOCOL_DHCP, exists: true, want: objects.IPAddressStatusDHCP},
		{
			name:   "poly dhcp autoconf",
			bp:     ovirtsdk4.BOOTPROTOCOL_POLY_DHCP_AUTOCONF,
			exists: true,
			want:   objects.IPAddressStatusDHCP,
		},
		{name: "autoconf", bp: ovirtsdk4.BOOTPROTOCOL_AUTOCONF, exists: true, want: objects.IPAddressStatusSLAAC},
		{name: "static", bp: ovirtsdk4.BOOTPROTOCOL_STATIC, exists: true, want: objects.IPAddressStatusActive},
		{name: "none", bp: ovirtsdk4.BOOTPROTOCOL_NONE, exists: true, want: objects.IPAddressStatusActive},
		{name: "unset", exists: false, want: objects.IPAddressStatusActive},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ovirtBootProtocolToIPStatus(tt.bp, tt.exists)
			if *got != tt.want {
				t.Errorf("ovirtBootProtocolToIPStatus(%q, %v) = %v, want %v", tt.bp, tt.exists, *got, tt.want)
			}
		})
	}
}

func TestCollectHostNicsDataIPStatuses(t *testing.T) {
	o := newTestOVirtSource(t, "")
	hostNic := ovirtsdk4.NewHostNicBuilder().
		Id("nic-1").
		Name("eth0").
		BootProtocol(ovirtsdk4.BOOTPROTOCOL_DHCP).
		Ipv6BootProtocol(ovirtsdk4.BOOTPROTOCOL_AUTOCONF).
		Ip(ovirtsdk4.NewIpBuilder().Address("10.0.0.10").Netmask("255.255.255.0").MustBuild()).
		Ipv6(ovirtsdk4.NewIpBuilder().Address("2001:db8::10").MustBuild()).
		MustBuild()
	nics := &ovirtsdk4.HostNicSlice{}
	nics.SetSlice([]*ovirtsdk4.HostNic{hostNic})

	nicID2IPv4 := map[string]hostIPData{}
	nicID2IPv6 := map[string]hostIPData{}
	err := o.collectHostNicsData(
		&objects.Device{Name: "host1"},
		nil,
		nics,
		nil,
		"",
		map[string][]string{},
		map[string][]string{},
		map[string]string{},
		map[string]*objects.Interface{},
		map[string]bool{},
		nicID2IPv4,
		nicID2IPv6,
		map[string]string{},
	)
	if err != nil {
		t.Fatalf("collectHostNicsData() error = %v", err)
	}
	if got := nicID2IPv4["nic-1"]; got.address != "10.0.0.10/24" || *got.status != objects.IPAddressStatusDHCP {
		t.Errorf("nicID2IPv4[nic-1] = %+v, want address 10.0.0.10/24 status DHCP", got)
	}
	if got := nicID2IPv6["nic-1"]; got.address != "2001:db8::10/128" || *got.status != objects.IPAddressStatusSLAAC {
		t.Errorf("nicID2IPv6[nic-1] = %+v, want address 2001:db8::10/128 status SLAAC", got)
	}
}
