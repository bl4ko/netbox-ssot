package paloalto

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/PaloAltoNetworks/pango"
	"github.com/PaloAltoNetworks/pango/netw/interface/aggregate"
	"github.com/PaloAltoNetworks/pango/netw/interface/eth"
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

func TestSyncAggregateDryRunPatchPreservesLAG(t *testing.T) {
	var pas PaloAltoSource
	nbi := testInventory(t, &pas)
	pas.AggregateIfaces = []aggregate.Entry{{Name: "ae7", Mode: aggregate.ModeLayer3, Mtu: 1488}}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/5": {Name: "ethernet1/5", Mode: eth.ModeAggregateGroup, AggregateGroup: "ae7"},
	}
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	origLAG, ok := nbi.GetInterface("ae7", pas.NBFirewall.ID)
	if !ok {
		t.Fatal("missing initial ae7")
	}
	pas.AggregateIfaces[0].Mtu = 1500
	pas.Ifaces["ethernet1/8"] = eth.Entry{
		Name: "ethernet1/8", Mode: eth.ModeAggregateGroup, AggregateGroup: "ae7",
	}
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	newMember, ok := nbi.GetInterface("ethernet1/8", pas.NBFirewall.ID)
	if !ok || newMember.LAG == nil || newMember.LAG.ID != origLAG.ID {
		t.Fatalf("new member missing LAG after MTU change in dry-run: %+v", newMember)
	}
}

type fakeNetboxServer struct {
	mu      sync.Mutex
	ifaces  map[int]map[string]any
	patches map[int][]map[string]any
	nextID  int
}

func newFakeNetboxServer(t *testing.T, initial []map[string]any) (*fakeNetboxServer, *httptest.Server) {
	t.Helper()
	fs := &fakeNetboxServer{
		ifaces:  make(map[int]map[string]any, len(initial)),
		patches: make(map[int][]map[string]any),
		nextID:  1000,
	}
	for _, iface := range initial {
		id, ok := iface["id"].(int)
		if !ok {
			t.Fatalf("invalid interface id: %#v", iface["id"])
		}
		fs.ifaces[id] = iface
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fs.mu.Lock()
		defer fs.mu.Unlock()
		switch {
		case strings.TrimSuffix(r.URL.Path, "/") == "/api/status":
			_, _ = io.WriteString(w, `{"netbox-version":"4.2.10"}`)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.TagsAPIPath):
			_, _ = io.WriteString(
				w,
				`{"count":3,"results":[`+
					`{"id":1,"name":"`+constants.SsotTagName+`","slug":"netbox-ssot"},`+
					`{"id":2,"name":"test","slug":"test"},`+
					`{"id":3,"name":"paloalto","slug":"paloalto"}]}`,
			)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.InterfacesAPIPath):
			results := make([]map[string]any, 0, len(fs.ifaces))
			for _, iface := range fs.ifaces {
				results = append(results, iface)
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"count": len(results), "results": results}); err != nil {
				t.Errorf("encode interfaces: %v", err)
			}
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		case r.Method == http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode POST %s: %v", r.URL.Path, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			fs.nextID++
			resp := map[string]any{"id": fs.nextID, "name": body["name"], "slug": body["slug"]}
			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(resp); err != nil {
				t.Errorf("encode POST %s: %v", r.URL.Path, err)
			}
		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, string(constants.TagsAPIPath)):
			if err := json.NewEncoder(w).Encode(map[string]any{
				"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot",
			}); err != nil {
				t.Errorf("encode tag patch: %v", err)
			}
		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, string(constants.InterfacesAPIPath)):
			idStr := strings.Trim(strings.TrimPrefix(r.URL.Path, string(constants.InterfacesAPIPath)), "/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				t.Errorf("invalid interface patch path %s", r.URL.Path)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode PATCH %s: %v", r.URL.Path, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			fs.patches[id] = append(fs.patches[id], body)
			stored := fs.ifaces[id]
			for k, v := range body {
				stored[k] = v
			}
			if err := json.NewEncoder(w).Encode(stored); err != nil {
				t.Errorf("encode interface patch: %v", err)
			}
		default:
			t.Errorf("unexpected NetBox request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return fs, srv
}

func TestSyncAggregateLAGMembershipChanges(t *testing.T) {
	dev := map[string]any{"id": 37, "name": "test"}
	ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	lagType := map[string]any{"value": "lag", "label": "Link Aggregation Group (LAG)"}
	otherType := map[string]any{"value": "other", "label": "Other"}
	managedTags := []any{
		ssotTag,
		map[string]any{"id": 2, "name": "test", "slug": "test"},
		map[string]any{"id": 3, "name": "paloalto", "slug": "paloalto"},
	}
	managedCF := map[string]any{"source": "test", constants.CustomFieldOrphanLastSeenName: nil}

	fs, srv := newFakeNetboxServer(t, []map[string]any{
		{"id": 10, "name": "ae7", "device": dev, "type": lagType, "tags": managedTags, "custom_fields": managedCF},
		{"id": 11, "name": "ae4", "device": dev, "type": lagType, "tags": managedTags, "custom_fields": managedCF},
		{"id": 12, "name": "ae8", "device": dev, "type": lagType, "tags": managedTags, "custom_fields": managedCF},
		{"id": 13, "name": "ae5", "device": dev, "type": otherType, "tags": []any{}},
		{
			"id": 21, "name": "ethernet1/5", "device": dev, "type": otherType,
			"lag": map[string]any{"id": 10}, "tags": managedTags, "custom_fields": managedCF,
		},
		{
			"id": 22, "name": "ethernet1/6", "device": dev, "type": otherType,
			"lag": map[string]any{"id": 12}, "tags": managedTags, "custom_fields": managedCF,
		},
		{
			"id": 23, "name": "ethernet1/7", "device": dev, "type": otherType,
			"lag": map[string]any{"id": 11}, "tags": managedTags, "custom_fields": managedCF,
		},
		{
			"id": 24, "name": "ethernet1/10", "device": dev, "type": otherType,
			"lag": map[string]any{"id": 11}, "tags": []any{},
		},
		{
			"id": 25, "name": "ethernet1/11", "device": dev, "type": otherType,
			"lag": map[string]any{"id": 11}, "tags": []any{ssotTag},
			"custom_fields": map[string]any{"source": "higher"},
		},
	})

	host, port := testEndpoint(t, srv.URL)
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	var pas PaloAltoSource
	pas.Logger = l
	pas.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, "test")
	pas.SourceConfig = &parser.SourceConfig{InterfaceFilter: "^ae8$"}
	pas.SourceNameTag = &objects.Tag{ID: 2, Name: "test", Slug: "test"}
	pas.SourceTypeTag = &objects.Tag{ID: 3, Name: "paloalto", Slug: "paloalto"}
	pas.NBFirewall = &objects.Device{NetboxObject: objects.NetboxObject{ID: 37}, Name: "test"}

	nbi := inventory.NewNetboxInventory(pas.Ctx, l, &parser.NetboxConfig{
		HTTPScheme:     "http",
		Hostname:       host,
		Port:           port,
		APIToken:       "test",
		Timeout:        constants.DefaultAPITimeout,
		SourcePriority: []string{"higher", "test"},
	}, false)
	if err := nbi.Init(); err != nil {
		t.Fatal(err)
	}

	pas.AggregateIfaces = []aggregate.Entry{
		{Name: "ae7", Mode: aggregate.ModeLayer3},
		{Name: "ae4", Mode: aggregate.ModeLayer3},
		{Name: "ae8", Mode: aggregate.ModeLayer3},
		{Name: "ae5", Mode: aggregate.ModeLayer3},
	}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/5":  {Name: "ethernet1/5", Mode: eth.ModeAggregateGroup, AggregateGroup: "ae4"},
		"ethernet1/6":  {Name: "ethernet1/6", Mode: eth.ModeAggregateGroup, AggregateGroup: "ae8"},
		"ethernet1/7":  {Name: "ethernet1/7", Mode: eth.ModeAggregateGroup, AggregateGroup: "ae5"},
		"ethernet1/10": {Name: "ethernet1/10", Mode: eth.ModeLayer3},
		"ethernet1/11": {Name: "ethernet1/11", Mode: eth.ModeLayer3},
	}

	// Pass 1: move ethernet1/5 from ae7 -> ae4; keep LAG on filtered/non-LAG/unmanaged/higher-priority interfaces.
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	eth5, ok := nbi.GetInterface("ethernet1/5", pas.NBFirewall.ID)
	if !ok || eth5.LAG == nil || eth5.LAG.ID != 11 {
		t.Fatalf("ethernet1/5 not moved to ae4: %+v", eth5)
	}
	for id, name := range map[int]string{
		22: "ethernet1/6", 23: "ethernet1/7", 24: "ethernet1/10", 25: "ethernet1/11",
	} {
		for _, patch := range fs.patches[id] {
			if _, hasLag := patch["lag"]; hasLag {
				t.Errorf("unexpected lag patch for %s (id=%d): %v", name, id, patch)
			}
		}
		if iface, found := nbi.GetInterface(name, pas.NBFirewall.ID); !found || iface.LAG == nil {
			t.Errorf("%s lost LAG unexpectedly: %+v", name, iface)
		}
	}

	// Pass 2: remove ethernet1/5 from ae4 -> must explicitly PATCH {"lag": null}.
	fs.patches[21] = nil
	pas.Ifaces["ethernet1/5"] = eth.Entry{Name: "ethernet1/5", Mode: eth.ModeLayer3}
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	if len(fs.patches[21]) != 1 {
		t.Fatalf("expected 1 patch for ethernet1/5 LAG removal, got %d: %v", len(fs.patches[21]), fs.patches[21])
	}
	lagVal, hasLagKey := fs.patches[21][0]["lag"]
	if !hasLagKey || lagVal != nil {
		t.Fatalf("expected explicit lag=null patch, got %v", fs.patches[21][0])
	}
	eth5, ok = nbi.GetInterface("ethernet1/5", pas.NBFirewall.ID)
	if !ok || eth5.LAG != nil {
		t.Fatalf("ethernet1/5 LAG not cleared in inventory: %+v", eth5)
	}

	// Pass 3: unchanged -> must not emit another PATCH for ethernet1/5.
	fs.patches[21] = nil
	if err := pas.syncInterfaces(nbi); err != nil {
		t.Fatal(err)
	}
	if len(fs.patches[21]) != 0 {
		t.Fatalf("unexpected patch on unchanged interface after LAG removal: %v", fs.patches[21])
	}
}
