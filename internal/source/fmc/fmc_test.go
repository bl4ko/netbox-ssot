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
