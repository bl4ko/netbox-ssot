package fmc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/source/fmc/client"
)

func TestGetIPAddressForIface(t *testing.T) {
	tests := []struct {
		name string
		ipv4 *client.InterfaceIPv4
		want string
	}{
		{
			name: "nil ipv4",
			ipv4: nil,
			want: "",
		},
		{
			name: "static address",
			ipv4: &client.InterfaceIPv4{
				Static: &struct {
					Address string `json:"address"`
					Netmask string `json:"netmask"`
				}{
					Address: "10.0.0.1",
					Netmask: "255.255.255.0",
				},
			},
			want: "10.0.0.1/24",
		},
		{
			name: "dhcp address",
			ipv4: &client.InterfaceIPv4{
				Dhcp: &struct {
					Address string `json:"address"`
					Netmask string `json:"netmask"`
				}{
					Address: "192.168.1.100",
					Netmask: "255.255.255.0",
				},
			},
			want: "192.168.1.100/24",
		},
		{
			name: "empty static address",
			ipv4: &client.InterfaceIPv4{
				Static: &struct {
					Address string `json:"address"`
					Netmask string `json:"netmask"`
				}{
					Address: "",
					Netmask: "255.255.255.0",
				},
			},
			want: "",
		},
		{
			name: "static takes priority over dhcp",
			ipv4: &client.InterfaceIPv4{
				Static: &struct {
					Address string `json:"address"`
					Netmask string `json:"netmask"`
				}{
					Address: "10.0.0.1",
					Netmask: "255.255.0.0",
				},
				Dhcp: &struct {
					Address string `json:"address"`
					Netmask string `json:"netmask"`
				}{
					Address: "192.168.1.100",
					Netmask: "255.255.255.0",
				},
			},
			want: "10.0.0.1/16",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getIPAddressForIface(tt.ipv4)
			if got != tt.want {
				t.Errorf("getIPAddressForIface() = %q, want %q", got, tt.want)
			}
		})
	}
}

func writeFMCJSON(t *testing.T, w http.ResponseWriter, v interface{}) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("encode json: %v", err)
	}
}

func TestInitObjectsPreservesMultipleDomainsAndDevices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/fmc_platform/v1/info/domain":
			writeFMCJSON(t, w, map[string]interface{}{
				"items": []map[string]string{
					{"uuid": "dom-1", "name": "Domain1"},
					{"uuid": "dom-2", "name": "Domain2"},
				},
			})
		case "/api/fmc_config/v1/domain/dom-1/devices/devicerecords":
			writeFMCJSON(t, w, map[string]interface{}{
				"items": []map[string]string{{"id": "dev-1", "name": "fw-1"}},
			})
		case "/api/fmc_config/v1/domain/dom-2/devices/devicerecords":
			writeFMCJSON(t, w, map[string]interface{}{
				"items": []map[string]string{{"id": "dev-2", "name": "fw-2"}},
			})
		case "/api/fmc_config/v1/domain/dom-1/devices/devicerecords/dev-1":
			writeFMCJSON(t, w, map[string]string{"id": "dev-1", "name": "fw-1"})
		case "/api/fmc_config/v1/domain/dom-2/devices/devicerecords/dev-2":
			writeFMCJSON(t, w, map[string]string{"id": "dev-2", "name": "fw-2"})
		case "/api/fmc_config/v1/domain/dom-1/devices/devicerecords/dev-1/physicalinterfaces":
			writeFMCJSON(t, w, map[string]interface{}{
				"items": []map[string]string{{"id": "p1", "name": "Gig0/0"}},
			})
		case "/api/fmc_config/v1/domain/dom-2/devices/devicerecords/dev-2/physicalinterfaces":
			writeFMCJSON(t, w, map[string]interface{}{
				"items": []map[string]string{{"id": "p2", "name": "Gig0/1"}},
			})
		case "/api/fmc_config/v1/domain/dom-1/devices/devicerecords/dev-1/physicalinterfaces/p1":
			writeFMCJSON(t, w, map[string]string{"id": "p1", "name": "Gig0/0"})
		case "/api/fmc_config/v1/domain/dom-2/devices/devicerecords/dev-2/physicalinterfaces/p2":
			writeFMCJSON(t, w, map[string]string{"id": "p2", "name": "Gig0/1"})
		default:
			writeFMCJSON(t, w, map[string]interface{}{"items": []interface{}{}})
		}
	}))
	defer srv.Close()

	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	const (
		testTimeout = 5 * time.Second
		wantDevices = 2
	)
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "fmc-test")
	fmcs := &FMCSource{
		Config: common.Config{Logger: l, Ctx: ctx},
	}
	c := &client.FMCClient{
		HTTPClient:     srv.Client(),
		BaseURL:        srv.URL + "/api",
		DefaultTimeout: testTimeout,
		Logger:         l,
		Ctx:            ctx,
	}

	if err := fmcs.initObjects(c); err != nil {
		t.Fatalf("initObjects() error = %v", err)
	}
	if len(fmcs.Devices) != wantDevices || fmcs.Devices["dev-1"] == nil || fmcs.Devices["dev-2"] == nil {
		t.Errorf("Devices = %+v, want both dev-1 and dev-2", fmcs.Devices)
	}
	if len(fmcs.DevicePhysicalIfaces["dev-1"]) != 1 || len(fmcs.DevicePhysicalIfaces["dev-2"]) != 1 {
		t.Errorf("DevicePhysicalIfaces = %+v, want interfaces for both devices", fmcs.DevicePhysicalIfaces)
	}
}

func TestSyncInterfaceAttributes(t *testing.T) {
	const deviceUUID = "dev-1"
	mockServer := service.CreateMockServer()
	t.Cleanup(mockServer.Close)
	service.MockNetboxClient.BaseURL = mockServer.URL
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	var physical, autoSpeed client.PhysicalInterfaceInfo
	for raw, info := range map[string]*client.PhysicalInterfaceInfo{
		`{"id":"p1","name":"Ethernet1/1","hardware":{"speed":"TEN_THOUSAND"}}`: &physical,
		`{"id":"p2","name":"Ethernet1/2","hardware":{"speed":"AUTO"}}`:         &autoSpeed,
	} {
		if err := json.Unmarshal([]byte(raw), info); err != nil {
			t.Fatalf("unmarshal physical interface: %v", err)
		}
	}
	fmcs := &FMCSource{
		Config: common.Config{
			Logger:        l,
			Ctx:           context.WithValue(context.Background(), constants.CtxSourceKey, "fmc-test"),
			SourceConfig:  &parser.SourceConfig{Name: "fmc-test"},
			SourceNameTag: &objects.Tag{Name: "fmc-test"},
			SourceTypeTag: &objects.Tag{Name: "fmc"},
		},
		DevicePhysicalIfaces: map[string][]*client.PhysicalInterfaceInfo{deviceUUID: {&physical, &autoSpeed}},
		DeviceEtherChannelIfaces: map[string][]*client.EtherChannelInterfaceInfo{
			deviceUUID: {{ID: "e1", Name: "Port-channel1"}},
		},
		DeviceVlanIfaces: map[string][]*client.VLANInterfaceInfo{
			deviceUUID: {{ID: "v1", Name: "Vlan3701", VID: 3701}, {ID: "v2", Name: "Vlan0"}},
		},
		Name2NBInterface: map[string]*objects.Interface{},
	}
	nbDevice := &objects.Device{NetboxObject: objects.NetboxObject{ID: 900}, Name: "fw-1"}
	for _, syncFunc := range []func(*inventory.NetboxInventory, *objects.Device, string) error{
		fmcs.syncPhysicalInterfaces, fmcs.syncEtherChannelInterfaces, fmcs.syncVlanInterfaces,
	} {
		if err := syncFunc(inventory.MockInventory, nbDevice, deviceUUID); err != nil {
			t.Fatalf("sync interfaces: %v", err)
		}
	}

	tests := []struct {
		name      string
		wantType  objects.InterfaceType
		wantSpeed objects.InterfaceSpeed
		wantMode  string
		wantVlans int
	}{
		{name: "Ethernet1/1", wantType: objects.GE10SFPPInterfaceType, wantSpeed: objects.GBPS10},
		{name: "Ethernet1/2", wantType: objects.OtherInterfaceType},
		{name: "Port-channel1", wantType: objects.LAGInterfaceType},
		{name: "Vlan3701", wantType: objects.VirtualInterfaceType, wantMode: "tagged", wantVlans: 1},
		{name: "Vlan0", wantType: objects.VirtualInterfaceType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface := fmcs.Name2NBInterface[tt.name]
			if iface == nil {
				t.Fatal("interface was not synced")
			}
			if iface.Type.Value != tt.wantType.Value || iface.Speed != tt.wantSpeed {
				t.Errorf("type, speed = %s, %d, want %s, %d", iface.Type.Value, iface.Speed, tt.wantType.Value, tt.wantSpeed)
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
