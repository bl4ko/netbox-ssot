package paloalto

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/PaloAltoNetworks/pango"
	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func testEndpoint(t *testing.T, address string) (string, int) {
	t.Helper()
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return u.Hostname(), port
}

func testFirewall(t *testing.T, responses map[string]string) *pango.Firewall {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		var result string
		switch r.FormValue("type") {
		case "op":
			result = "<system><sw-version>11.1.0</sw-version></system>"
		case "config":
			const prefix = "/config/devices/entry[@name='localhost.localdomain']/network/interface/"
			path := strings.TrimPrefix(r.FormValue("xpath"), prefix)
			var ok bool
			result, ok = responses[path]
			if !ok || r.FormValue("action") != "get" {
				t.Errorf("unexpected config request: %s %s", r.FormValue("action"), path)
			}
			if result == "error" {
				_, _ = io.WriteString(w, `<response status="error" code="13"><msg><line>Invalid request</line></msg></response>`)
				return
			}
			if result != "" {
				tag := "units"
				switch path {
				case "ethernet":
					tag = "ethernet"
				case "aggregate-ethernet":
					tag = "aggregate-ethernet"
				}
				result = fmt.Sprintf("<%s>%s</%s>", tag, result, tag)
			}
		default:
			t.Errorf("unexpected request type %q", r.FormValue("type"))
		}
		_, _ = fmt.Fprintf(w, `<response status="success"><result>%s</result></response>`, result)
	}))
	t.Cleanup(srv.Close)
	host, port := testEndpoint(t, srv.URL)
	fw := &pango.Firewall{Client: pango.Client{Hostname: host, Port: uint(port), ApiKey: "test", Protocol: "https"}}
	if err := fw.Initialize(); err != nil {
		t.Fatal(err)
	}
	return fw
}

func TestInitAggregateInterfaces(t *testing.T) {
	for _, tt := range []struct {
		name      string
		aggregate string
		units     string
		wantErr   bool
	}{
		{"no aggregates", "", "", false},
		{"layer two", `<entry name="ae7"><layer2/></entry>`, "", false},
		{"aggregate error", "error", "", true},
		{"units error", `<entry name="ae7"><layer3/></entry>`, "error", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			responses := map[string]string{"ethernet": "", "aggregate-ethernet": tt.aggregate}
			if tt.units != "" {
				responses["aggregate-ethernet/entry[@name='ae7']/layer3/units"] = tt.units
			}
			var pas PaloAltoSource
			if err := pas.initInterfaces(testFirewall(t, responses)); (err != nil) != tt.wantErr {
				t.Fatalf("initInterfaces() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func testInventory(t *testing.T, pas *PaloAltoSource) *inventory.NetboxInventory {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected NetBox write %s", r.Method)
		}
		if r.URL.Path == string(constants.VRFsAPIPath) {
			_, _ = io.WriteString(w, `{"count":1,"results":[{"id":64,"name":"Jasper"}]}`)
			return
		}
		if r.URL.Path == string(constants.InterfacesAPIPath) {
			_, _ = io.WriteString(
				w,
				`{"count":1,"results":[{"id":99,"name":"ae5","device":{"id":37,"name":"test"},`+
					`"type":{"value":"other","label":"Other"},"tags":[]}]}`,
			)
			return
		}
		if strings.TrimSuffix(r.URL.Path, "/") == "/api/status" {
			_, _ = io.WriteString(w, `{"netbox-version":"4.2.10"}`)
			return
		}
		_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
	}))
	t.Cleanup(srv.Close)
	host, port := testEndpoint(t, srv.URL)
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	pas.Logger = l
	pas.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, "test")
	pas.SourceConfig = &parser.SourceConfig{InterfaceFilter: `^ae8$|^ae7\.99$`}
	pas.SourceNameTag = &objects.Tag{Name: "test", Slug: "test"}
	pas.SourceTypeTag = &objects.Tag{Name: "paloalto", Slug: "paloalto"}
	pas.NBFirewall = &objects.Device{NetboxObject: objects.NetboxObject{ID: 37}, Name: "test"}
	nbi := inventory.NewNetboxInventory(pas.Ctx, l, &parser.NetboxConfig{
		HTTPScheme: "http", Hostname: host, Port: port, APIToken: "test", Timeout: constants.DefaultAPITimeout,
	}, true)
	if err := nbi.Init(); err != nil {
		t.Fatal(err)
	}
	return nbi
}

func TestSyncAggregateInterfaces(t *testing.T) {
	fw := testFirewall(t, map[string]string{
		"ethernet": `<entry name="ethernet1/5"><aggregate-group>ae7</aggregate-group></entry>
<entry name="ethernet1/6"><aggregate-group>ae7</aggregate-group></entry>
<entry name="ethernet1/7"><aggregate-group>ae5</aggregate-group></entry>
<entry name="ethernet1/9"><layer3/></entry>`,
		"ethernet/entry[@name='ethernet1/5']/layer3/units": "",
		"ethernet/entry[@name='ethernet1/6']/layer3/units": "",
		"ethernet/entry[@name='ethernet1/7']/layer3/units": "",
		"ethernet/entry[@name='ethernet1/9']/layer3/units": `<entry name="ethernet1/9.81"><tag>81</tag></entry>`,
		"aggregate-ethernet": `<entry name="ae7"><comment>Quartz</comment><layer3><mtu>1488</mtu>
<ip><entry name="192.0.2.73/27"/></ip></layer3></entry>
<entry name="ae8"><layer3/></entry><entry name="ae4"><layer3/></entry><entry name="ae5"><layer3/></entry>`,
		"aggregate-ethernet/entry[@name='ae7']/layer3/units": `<entry name="ae7.53"><tag>726</tag>
<ip><entry name="198.51.100.87/28"/><entry name="203.0.113.42/29"/></ip></entry>
<entry name="ae7.92"><tag>92</tag></entry><entry name="ae7.99"><tag>99</tag></entry>`,
		"aggregate-ethernet/entry[@name='ae8']/layer3/units": `<entry name="ae8.17"><tag>17</tag></entry>`,
		"aggregate-ethernet/entry[@name='ae4']/layer3/units": "",
		"aggregate-ethernet/entry[@name='ae5']/layer3/units": "",
	})
	var pas PaloAltoSource
	if err := pas.initInterfaces(fw); err != nil {
		t.Fatal(err)
	}
	nbi := testInventory(t, &pas)
	pas.SourceConfig.IPVrfRelations = utils.RegexRelations{{Regex: `^198[.]51[.]100[.]`, Value: "Jasper"}}
	pas.Iface2SecurityZone = map[string]string{"ae7.53": "Cedar"}
	vdc := &objects.VirtualDeviceContext{Name: "Cedar", Device: pas.NBFirewall}
	if _, err := nbi.AddVirtualDeviceContext(pas.Ctx, vdc); err != nil {
		t.Fatal(err)
	}
	get := func(name string) *objects.Interface {
		t.Helper()
		iface, ok := nbi.GetInterface(name, pas.NBFirewall.ID)
		if !ok {
			t.Fatalf("missing interface %s", name)
		}
		return iface
	}
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	lag := get("ae7")
	if lag.Type != &objects.LAGInterfaceType || lag.MTU != 1488 || lag.Description != "Quartz" ||
		get("ae4").Type != &objects.LAGInterfaceType {
		t.Fatal("incorrect aggregate attributes")
	}
	for _, name := range []string{"ethernet1/5", "ethernet1/6"} {
		if get(name).LAG != lag {
			t.Errorf("%s missing LAG", name)
		}
	}
	if get("ethernet1/7").LAG != nil {
		t.Error("ethernet1/7 assigned to non-LAG interface")
	}
	for _, name := range []string{"ae8", "ae8.17", "ae7.99"} {
		if _, ok := nbi.GetInterface(name, pas.NBFirewall.ID); ok {
			t.Errorf("filtered interface %s created", name)
		}
	}
	for name, vid := range map[string]int{"ae7.53": 726, "ae7.92": 92, "ethernet1/9.81": 81} {
		iface := get(name)
		parent, _, _ := strings.Cut(name, ".")
		if iface.Type != &objects.VirtualInterfaceType || iface.ParentInterface != get(parent) ||
			len(iface.TaggedVlans) != 1 || iface.TaggedVlans[0].Vid != vid {
			t.Errorf("incorrect mapping for %s", name)
		}
	}
	if vdcs := get("ae7.53").Vdcs; len(vdcs) != 1 || vdcs[0].Name != "Cedar" {
		t.Error("missing zone")
	}
	for ip, name := range map[string]string{"192.0.2.73": "ae7", "198.51.100.87": "ae7.53", "203.0.113.42": "ae7.53"} {
		addr := nbi.GetIPAddressByAddress(ip)
		if addr == nil || addr.AssignedObjectID != get(name).ID {
			t.Errorf("incorrect assignment for %s", ip)
		} else if ip == "198.51.100.87" && (addr.VRF == nil || addr.VRF.Name != "Jasper") {
			t.Error("missing VRF")
		}
	}
	child := get("ae7.53")
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	if get("ae7") != lag || get("ae7.53") != child {
		t.Error("unchanged aggregate or subinterface replaced")
	}
}
