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

func parseTestHostPort(t *testing.T, rawURL string) (string, int) {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return u.Hostname(), port
}

func newFakePaloAltoFirewall(
	t *testing.T,
	sysInfoXML string,
	haOpXML string,
	haConfigXML string,
) *pango.Firewall {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		switch r.FormValue("type") {
		case "op":
			cmd := r.FormValue("cmd")
			switch {
			case strings.Contains(cmd, "<system><info"):
				_, _ = fmt.Fprintf(w, `<response status="success"><result><system>%s</system></result></response>`, sysInfoXML)
			case strings.Contains(cmd, "<high-availability>"):
				if haOpXML == "error" {
					_, _ = io.WriteString(w, `<response status="error" code="15"><msg><line>Operation denied</line></msg></response>`)
					return
				}
				_, _ = fmt.Fprintf(w, `<response status="success"><result>%s</result></response>`, haOpXML)
			default:
				_, _ = io.WriteString(w, `<response status="success"><result/></response>`)
			}
		case "config":
			if strings.Contains(r.FormValue("xpath"), "high-availability") {
				if haConfigXML == "not-found" {
					_, _ = io.WriteString(w, `<response status="success" code="7"><result/></response>`)
					return
				}
				if haConfigXML == "error" {
					_, _ = io.WriteString(w, `<response status="error" code="15"><msg><line>Operation denied</line></msg></response>`)
					return
				}
				_, _ = fmt.Fprintf(
					w,
					`<response status="success"><result><high-availability>%s</high-availability></result></response>`,
					haConfigXML,
				)
				return
			}
			_, _ = io.WriteString(w, `<response status="success"><result/></response>`)
		default:
			t.Errorf("unexpected PAN-OS request type %q", r.FormValue("type"))
		}
	}))
	t.Cleanup(srv.Close)
	host, port := parseTestHostPort(t, srv.URL)
	fw := &pango.Firewall{Client: pango.Client{
		Hostname: host,
		Port:     uint(port),
		ApiKey:   "test-key",
		Protocol: "https",
	}}
	if err := fw.Initialize(); err != nil {
		t.Fatalf("fw.Initialize() failed: %v", err)
	}
	return fw
}

type fakeNetboxForHA struct {
	mu         sync.Mutex
	nextID     int
	store      map[string]map[int]map[string]any
	creates    map[string]int
	patches    map[string][]map[string]any
	patchOrder []string
}

func newFakeNetboxForHA(t *testing.T) (*fakeNetboxForHA, *httptest.Server) {
	t.Helper()
	fb := &fakeNetboxForHA{
		nextID:  100,
		store:   make(map[string]map[int]map[string]any),
		creates: make(map[string]int),
		patches: make(map[string][]map[string]any),
	}
	fb.store[string(constants.TagsAPIPath)] = map[int]map[string]any{
		1: {"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"},
		2: {"id": 2, "name": "pa-src", "slug": "pa-src"},
		3: {"id": 3, "name": "paloalto", "slug": "paloalto"},
	}
	fb.store[string(constants.SitesAPIPath)] = map[int]map[string]any{
		10: {
			"id":   10,
			"name": constants.DefaultSite,
			"slug": "defaultsite",
			"tags": []any{map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fb.mu.Lock()
		defer fb.mu.Unlock()
		switch {
		case strings.TrimSuffix(r.URL.Path, "/") == "/api/status":
			_, _ = io.WriteString(w, `{"netbox-version":"4.2.10"}`)
		case r.Method == http.MethodGet:
			items := fb.store[r.URL.Path]
			results := make([]map[string]any, 0, len(items))
			for _, item := range items {
				results = append(results, item)
			}
			if err := json.NewEncoder(w).Encode(map[string]any{"count": len(results), "results": results}); err != nil {
				t.Errorf("encode GET %s: %v", r.URL.Path, err)
			}
		case r.Method == http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode POST %s: %v", r.URL.Path, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if errPayload := fb.validateDeviceVCPosition(r.URL.Path, 0, body); errPayload != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(errPayload); err != nil {
					t.Errorf("encode POST error %s: %v", r.URL.Path, err)
				}
				return
			}
			fb.nextID++
			body["id"] = fb.nextID
			fb.hydrateObject(r.URL.Path, body)
			if fb.store[r.URL.Path] == nil {
				fb.store[r.URL.Path] = make(map[int]map[string]any)
			}
			fb.store[r.URL.Path][fb.nextID] = body
			fb.creates[r.URL.Path]++
			w.WriteHeader(http.StatusCreated)
			if err := json.NewEncoder(w).Encode(body); err != nil {
				t.Errorf("encode POST %s: %v", r.URL.Path, err)
			}
		case r.Method == http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode PATCH %s: %v", r.URL.Path, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if errPayload := fb.validateDevicePatch(r.URL.Path, body); errPayload != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(errPayload); err != nil {
					t.Errorf("encode PATCH error %s: %v", r.URL.Path, err)
				}
				return
			}
			fb.patches[r.URL.Path] = append(fb.patches[r.URL.Path], body)
			fb.patchOrder = append(fb.patchOrder, r.URL.Path)
			stored := fb.applyPatch(r.URL.Path, body)
			if err := json.NewEncoder(w).Encode(stored); err != nil {
				t.Errorf("encode PATCH %s: %v", r.URL.Path, err)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return fb, srv
}

func (fb *fakeNetboxForHA) lookupNested(collection string, id int) map[string]any {
	if col := fb.store[collection]; col != nil {
		if item := col[id]; item != nil {
			res := map[string]any{"id": id}
			if name, ok := item["name"]; ok {
				res["name"] = name
			}
			if slug, ok := item["slug"]; ok {
				res["slug"] = slug
			}
			if model, ok := item["model"]; ok {
				res["model"] = model
			}
			return res
		}
	}
	return map[string]any{"id": id}
}

func (fb *fakeNetboxForHA) hydrateObject(collection string, body map[string]any) {
	if collection == string(constants.CustomFieldsAPIPath) {
		for _, choiceField := range []string{"type", "filter_logic", "ui_visible", "ui_editable"} {
			if val, ok := body[choiceField].(string); ok {
				body[choiceField] = map[string]any{"value": val, "label": val}
			}
		}
	}
	if statusStr, ok := body["status"].(string); ok && len(statusStr) > 0 {
		label := strings.ToUpper(statusStr[:1]) + statusStr[1:]
		body["status"] = map[string]any{"value": statusStr, "label": label}
	}
	if typeStr, ok := body["type"].(string); ok && collection == string(constants.InterfacesAPIPath) {
		body["type"] = map[string]any{"value": typeStr, "label": typeStr}
	}
	if tagIDs, ok := body["tags"].([]any); ok {
		tags := make([]any, 0, len(tagIDs))
		for _, raw := range tagIDs {
			if id := extractFakeRefID(raw); id != 0 {
				tags = append(tags, fb.lookupNested(string(constants.TagsAPIPath), id))
			}
		}
		body["tags"] = tags
	}
	refFields := map[string]string{
		"site":            string(constants.SitesAPIPath),
		"role":            string(constants.DeviceRolesAPIPath),
		"device_type":     string(constants.DeviceTypesAPIPath),
		"manufacturer":    string(constants.ManufacturersAPIPath),
		"platform":        string(constants.PlatformsAPIPath),
		"device":          string(constants.DevicesAPIPath),
		"virtual_chassis": string(constants.VirtualChassisAPIPath),
		"master":          string(constants.DevicesAPIPath),
	}
	for field, refCol := range refFields {
		if id := extractFakeRefID(body[field]); id != 0 {
			body[field] = fb.lookupNested(refCol, id)
		}
	}
}

func (fb *fakeNetboxForHA) validateDevicePatch(path string, body map[string]any) map[string][]string {
	if !strings.HasPrefix(path, string(constants.DevicesAPIPath)) {
		return nil
	}
	idStr := strings.Trim(strings.TrimPrefix(path, string(constants.DevicesAPIPath)), "/")
	devID, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}
	if vcVal, hasVC := body["virtual_chassis"]; hasVC {
		newVCID := extractFakeRefID(vcVal)
		for vcID, vc := range fb.store[string(constants.VirtualChassisAPIPath)] {
			if extractFakeRefID(vc["master"]) == devID && newVCID != vcID {
				return map[string][]string{
					"virtual_chassis": {
						"Device cannot be removed from virtual chassis because it is currently designated as its master.",
					},
				}
			}
		}
	}
	return fb.validateDeviceVCPosition(string(constants.DevicesAPIPath), devID, body)
}

func (fb *fakeNetboxForHA) validateDeviceVCPosition(
	path string,
	selfID int,
	body map[string]any,
) map[string][]string {
	if path != string(constants.DevicesAPIPath) {
		return nil
	}
	var vcID, vcPos int
	if selfID != 0 {
		if existing := fb.store[string(constants.DevicesAPIPath)][selfID]; existing != nil {
			vcID = extractFakeRefID(existing["virtual_chassis"])
			vcPos = extractFakeInt(existing["vc_position"])
		}
	}
	if vcVal, hasVC := body["virtual_chassis"]; hasVC {
		vcID = extractFakeRefID(vcVal)
	}
	if posVal, hasPos := body["vc_position"]; hasPos {
		vcPos = extractFakeInt(posVal)
	}
	if vcID == 0 || vcPos == 0 {
		return nil
	}
	for otherID, other := range fb.store[string(constants.DevicesAPIPath)] {
		if otherID == selfID {
			continue
		}
		if extractFakeRefID(other["virtual_chassis"]) == vcID && extractFakeInt(other["vc_position"]) == vcPos {
			return map[string][]string{
				"non_field_errors": {
					"Device with this Virtual chassis and VC position already exists.",
				},
			}
		}
	}
	return nil
}

func extractFakeInt(raw any) int {
	switch v := raw.(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

func extractFakeRefID(raw any) int {
	switch v := raw.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case map[string]any:
		return extractFakeRefID(v["id"])
	default:
		return 0
	}
}

func (fb *fakeNetboxForHA) applyPatch(path string, body map[string]any) map[string]any {
	for col, items := range fb.store {
		if strings.HasPrefix(path, col) {
			idStr := strings.Trim(strings.TrimPrefix(path, col), "/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				break
			}
			stored := items[id]
			if stored == nil {
				stored = map[string]any{"id": id}
				items[id] = stored
			}
			for k, v := range body {
				stored[k] = v
			}
			fb.hydrateObject(col, stored)
			return stored
		}
	}
	return map[string]any{"id": 1}
}

func newTestPaloAltoAndInventory(
	t *testing.T,
	srvURL string,
	sourceName string,
) (*PaloAltoSource, *inventory.NetboxInventory) {
	t.Helper()
	host, port := parseTestHostPort(t, srvURL)
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), constants.CtxSourceKey, sourceName)
	nbi := inventory.NewNetboxInventory(ctx, l, &parser.NetboxConfig{
		HTTPScheme: "http",
		Hostname:   host,
		Port:       port,
		APIToken:   "token",
		Timeout:    constants.DefaultAPITimeout,
	}, false)
	if err := nbi.Init(); err != nil {
		t.Fatalf("nbi.Init() error: %v", err)
	}
	pas := &PaloAltoSource{}
	pas.Logger = l
	pas.Ctx = ctx
	pas.SourceConfig = &parser.SourceConfig{
		Name:              sourceName,
		HostSiteRelations: utils.RegexRelations{},
	}
	pas.SourceNameTag = &objects.Tag{ID: 2, Name: "pa-src", Slug: "pa-src"}
	pas.SourceTypeTag = &objects.Tag{ID: 3, Name: "paloalto", Slug: "paloalto"}
	return pas, nbi
}

func TestPaloAltoStandaloneIsTransparent(t *testing.T) {
	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>pa-standalone</devicename><serial>SER-SOLO</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		`<enabled>no</enabled>`,
		`not-found`,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	if pas.isHAEnabled() || !pas.isHAExplicitlyDisabled() {
		t.Fatalf("expected explicitly disabled HAInfo for standalone firewall, got %+v", pas.HAInfo)
	}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/1": {Name: "ethernet1/1", StaticIps: []string{"192.0.2.1/24"}},
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if fb.creates[string(constants.VirtualChassisAPIPath)] != 0 {
		t.Errorf("standalone firewall should not create VirtualChassis")
	}
	if fb.creates[string(constants.CablesAPIPath)] != 0 {
		t.Errorf("standalone firewall should not create Cables")
	}
	if pas.NBFirewall == nil || pas.NBFirewall.VirtualChassis != nil {
		t.Errorf("standalone firewall should not have VirtualChassis: %+v", pas.NBFirewall)
	}
	if ip := nbi.GetIPAddressByAddress("192.0.2.1"); ip == nil {
		t.Error("expected standalone dataplane IP 192.0.2.1 to be synced")
	}
}

func TestPaloAltoActivePassiveHAEndToEndAndIdempotent(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <running-sync>synchronized</running-sync>
  <local-info>
    <state>active</state>
    <priority>100</priority>
    <group>1</group>
    <mgmt-ip>10.0.0.1/24</mgmt-ip>
    <ha1-ipaddr>192.168.100.1</ha1-ipaddr>
    <ha2-ipaddr>192.168.101.1</ha2-ipaddr>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status>
    <state>passive</state>
    <priority>200</priority>
    <mgmt-ip>10.0.0.2/24</mgmt-ip>
    <platform-model>PA-3220</platform-model>
    <serial-num>SER-002</serial-num>
    <build-rel>11.1.0</build-rel>
    <ha1-ipaddr>192.168.100.2</ha1-ipaddr>
    <ha2-ipaddr>192.168.101.2</ha2-ipaddr>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group>
  <group-id>1</group-id>
  <description>dc1-fw-ha</description>
  <mode><active-passive/></mode>
  <peer-ip>192.168.100.2</peer-ip>
</group>
<interface>
  <ha1><port>ha1-a</port><ip-address>192.168.100.1</ip-address><netmask>255.255.255.252</netmask></ha1>
  <ha2><port>ha2</port><ip-address>192.168.101.1</ip-address><netmask>255.255.255.252</netmask></ha2>
</interface>`

	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-dc1-01</devicename><serial>SER-001</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		haCfgXML,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SourceConfig.SyncHACables = true
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/1": {Name: "ethernet1/1", StaticIps: []string{"198.51.100.1/24"}},
	}

	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() pass 1 error = %v", err)
	}

	vc, ok := nbi.GetVirtualChassis("ha-group-1-SER-001-SER-002")
	if !ok {
		t.Fatal("expected VirtualChassis ha-group-1-SER-001-SER-002 to be created")
	}
	if vc.Description != "dc1-fw-ha" {
		t.Errorf("VC description = %q, want %q", vc.Description, "dc1-fw-ha")
	}
	if vc.Master == nil || vc.Master.ID != pas.NBFirewall.ID {
		t.Fatalf("expected VC master to be local active firewall %d, got %+v", pas.NBFirewall.ID, vc.Master)
	}
	if vc.GetCustomField(constants.CustomFieldHAModeName) != haModeActivePassive {
		t.Errorf("VC ha_mode = %v, want %s", vc.GetCustomField(constants.CustomFieldHAModeName), haModeActivePassive)
	}
	if pas.NBPeerFirewall == nil || pas.NBPeerFirewall.SerialNumber != "SER-002" {
		t.Fatalf("expected peer firewall SER-002, got %+v", pas.NBPeerFirewall)
	}
	if pas.NBFirewall.VCPosition == nil || *pas.NBFirewall.VCPosition != 1 {
		t.Errorf("local VCPosition = %v, want 1", pas.NBFirewall.VCPosition)
	}
	if pas.NBPeerFirewall.VCPosition == nil || *pas.NBPeerFirewall.VCPosition != 2 {
		t.Errorf("peer VCPosition = %v, want 2", pas.NBPeerFirewall.VCPosition)
	}
	if fb.creates[string(constants.CablesAPIPath)] != 2 {
		t.Errorf("expected 2 HA cables (HA1 + HA2), got %d", fb.creates[string(constants.CablesAPIPath)])
	}
	if ip := nbi.GetIPAddressByAddress("198.51.100.1"); ip == nil {
		t.Error("expected active firewall dataplane IP 198.51.100.1 to be synced")
	}
	if ip := nbi.GetIPAddressByAddress("192.168.100.1"); ip == nil {
		t.Error("expected HA1 local IP 192.168.100.1 to be synced")
	}
	if ip := nbi.GetIPAddressByAddress("192.168.100.2"); ip == nil {
		t.Error("expected HA1 peer IP 192.168.100.2 to be synced")
	}
	if ip := nbi.GetIPAddressByAddress("10.0.0.2"); ip == nil {
		t.Error("expected peer management IP 10.0.0.2 to be synced")
	}

	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SourceConfig.SyncHACables = true
	pas2.SystemInfo = fw.SystemInfo
	pas2.HAInfo = pas.HAInfo
	pas2.Ifaces = pas.Ifaces
	fb.patches = make(map[string][]map[string]any)
	prevCreates := map[string]int{
		string(constants.DevicesAPIPath):        fb.creates[string(constants.DevicesAPIPath)],
		string(constants.VirtualChassisAPIPath): fb.creates[string(constants.VirtualChassisAPIPath)],
		string(constants.CablesAPIPath):         fb.creates[string(constants.CablesAPIPath)],
	}
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync() pass 2 error = %v", err)
	}
	for path, prev := range prevCreates {
		if fb.creates[path] != prev {
			t.Errorf("pass 2 created duplicate %s: before=%d after=%d", path, prev, fb.creates[path])
		}
	}
	if len(nbi2.OrphanManager.Items[constants.CablesAPIPath]) != 0 {
		t.Errorf("expected 0 orphan cables after pass 2, got %v", nbi2.OrphanManager.Items[constants.CablesAPIPath])
	}
	if len(nbi2.OrphanManager.Items[constants.VirtualChassisAPIPath]) != 0 {
		t.Errorf("expected 0 orphan VCs after pass 2, got %v", nbi2.OrphanManager.Items[constants.VirtualChassisAPIPath])
	}
	if len(nbi2.OrphanManager.Items[constants.InterfacesAPIPath]) != 0 {
		t.Errorf("expected 0 orphan interfaces after pass 2, got %v", nbi2.OrphanManager.Items[constants.InterfacesAPIPath])
	}
}

func TestPaloAltoPassiveNodeSkipsSharedDataplaneIPs(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info>
    <state>passive</state>
    <priority>200</priority>
    <group>1</group>
    <mgmt-ip>10.0.0.2/24</mgmt-ip>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status>
    <state>active</state>
    <priority>100</priority>
    <mgmt-ip>10.0.0.1/24</mgmt-ip>
    <platform-model>PA-3220</platform-model>
    <serial-num>SER-001</serial-num>
    <build-rel>11.1.0</build-rel>
  </peer-info>
</group>`
	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-dc1-02</devicename><serial>SER-002</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		`not-found`,
	)
	_, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src-passive")
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	pas.AggregateIfaces = []aggregate.Entry{
		{Name: "ae1", Mode: aggregate.ModeLayer3, StaticIps: []string{"198.51.100.2/24"}},
	}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/1": {Name: "ethernet1/1", StaticIps: []string{"198.51.100.1/24"}},
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if ip := nbi.GetIPAddressByAddress("198.51.100.1"); ip != nil {
		t.Errorf("passive firewall should not sync shared dataplane IP, got %+v", ip)
	}
	if ip := nbi.GetIPAddressByAddress("198.51.100.2"); ip != nil {
		t.Errorf("passive firewall should not sync shared aggregate dataplane IP, got %+v", ip)
	}
	vcName := "ha-group-1-SER-001-SER-002"
	vc, ok := nbi.GetVirtualChassis(vcName)
	if !ok {
		t.Fatalf("expected deterministic VirtualChassis %q", vcName)
	}
	if vc.Master == nil || pas.NBPeerFirewall == nil || vc.Master.ID != pas.NBPeerFirewall.ID {
		t.Errorf("expected VC master to be active peer %+v, got %+v", pas.NBPeerFirewall, vc.Master)
	}
}

func TestPaloAltoActiveActiveHAWithHA3Link(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Active</mode>
  <local-info>
    <state>active-primary</state>
    <priority>100</priority>
    <group>5</group>
    <active-active><device-id>0</device-id></active-active>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status>
    <state>active-secondary</state>
    <priority>100</priority>
    <platform-model>PA-5220</platform-model>
    <serial-num>SER-AA-2</serial-num>
    <build-rel>11.1.0</build-rel>
    <active-active><device-id>1</device-id></active-active>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group>
  <group-id>5</group-id>
  <mode><active-active><device-id>0</device-id></active-active></mode>
</group>
<interface>
  <ha1><port>ha1-a</port><ip-address>10.255.0.1</ip-address><netmask>255.255.255.252</netmask></ha1>
  <ha2><port>ha2</port></ha2>
  <ha3><port>ethernet1/8</port></ha3>
</interface>`

	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-aa-01</devicename><serial>SER-AA-1</serial><model>PA-5220</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		haCfgXML,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SourceConfig.SyncHACables = true
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	vc, ok := nbi.GetVirtualChassis("ha-group-5-SER-AA-1-SER-AA-2")
	if !ok {
		t.Fatal("expected active-active VirtualChassis to be created")
	}
	if vc.GetCustomField(constants.CustomFieldHAModeName) != haModeActiveActive {
		t.Errorf("ha_mode = %v, want %s", vc.GetCustomField(constants.CustomFieldHAModeName), haModeActiveActive)
	}
	if vc.Master == nil || vc.Master.ID != pas.NBFirewall.ID {
		t.Errorf("expected active-primary to be VC master, got %+v", vc.Master)
	}
	if *pas.NBFirewall.VCPosition != 1 || *pas.NBPeerFirewall.VCPosition != 2 {
		t.Errorf("unexpected active-active VC positions: local=%d peer=%d",
			*pas.NBFirewall.VCPosition, *pas.NBPeerFirewall.VCPosition)
	}
	if fb.creates[string(constants.CablesAPIPath)] != 3 {
		t.Errorf("expected 3 HA cables (HA1 + HA2 + HA3), got %d", fb.creates[string(constants.CablesAPIPath)])
	}
}

func TestPaloAltoTransitionFromHAToStandaloneClearsVC(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>2</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-B</serial-num>
  </peer-info>
</group>`
	fwHA := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-trans</devicename><serial>SER-A</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		`not-found`,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwHA.SystemInfo
	if err := pas.initHAInfo(fwHA); err != nil {
		t.Fatalf("initHAInfo(HA) error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(HA) error = %v", err)
	}
	devID := pas.NBFirewall.ID
	vcID := pas.NBVirtualChassis.ID

	fwSolo := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-trans</devicename><serial>SER-A</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		`<enabled>no</enabled>`,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fwSolo.SystemInfo
	if err := pas2.initHAInfo(fwSolo); err != nil {
		t.Fatalf("initHAInfo(solo) error = %v", err)
	}
	fb.patches = make(map[string][]map[string]any)
	fb.patchOrder = nil
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(solo) error = %v", err)
	}

	vcPatchPath := fmt.Sprintf("%s%d/", constants.VirtualChassisAPIPath, vcID)
	devPatchPath := fmt.Sprintf("%s%d/", constants.DevicesAPIPath, devID)
	if len(fb.patches[vcPatchPath]) != 1 {
		t.Fatalf("expected 1 VC patch clearing master on %s, got %v", vcPatchPath, fb.patches[vcPatchPath])
	}
	if masterVal, hasMaster := fb.patches[vcPatchPath][0]["master"]; !hasMaster || masterVal != nil {
		t.Errorf("expected VC master=null patch, got %v", fb.patches[vcPatchPath][0])
	}
	if len(fb.patches[devPatchPath]) != 1 {
		t.Fatalf("expected 1 device patch clearing VC on %s, got %v", devPatchPath, fb.patches[devPatchPath])
	}
	for _, field := range []string{"virtual_chassis", "vc_position", "vc_priority"} {
		if val, exists := fb.patches[devPatchPath][0][field]; !exists || val != nil {
			t.Errorf("expected %s=null in device patch, got %v", field, fb.patches[devPatchPath][0])
		}
	}
	if cf, ok := fb.patches[devPatchPath][0]["custom_fields"].(map[string]any); !ok ||
		cf[constants.CustomFieldHAStateName] != nil {
		t.Errorf("expected ha_state=null in device custom_fields, got %v", fb.patches[devPatchPath][0]["custom_fields"])
	}
	vcOrder, devOrder := -1, -1
	for i, p := range fb.patchOrder {
		if p == vcPatchPath && vcOrder == -1 {
			vcOrder = i
		}
		if p == devPatchPath && devOrder == -1 {
			devOrder = i
		}
	}
	if vcOrder == -1 || devOrder == -1 || vcOrder >= devOrder {
		t.Errorf("expected VC master patch before device detach patch, order=%v", fb.patchOrder)
	}
	if pas2.NBFirewall.VirtualChassis != nil {
		t.Errorf("expected cleared VirtualChassis on local device, got %+v", pas2.NBFirewall.VirtualChassis)
	}
	if _, stillOrphan := nbi2.OrphanManager.Items[constants.VirtualChassisAPIPath][vcID]; !stillOrphan {
		t.Errorf("expected unused VC %d to remain tracked by OrphanManager", vcID)
	}
	fb.patches = make(map[string][]map[string]any)
	if err := nbi2.DeleteOrphans(false); err != nil {
		t.Fatalf("DeleteOrphans(false) error = %v", err)
	}
	if len(fb.patches[vcPatchPath]) != 1 {
		t.Errorf("expected DeleteOrphans(false) to soft-delete unused VC %d, got %v", vcID, fb.patches[vcPatchPath])
	}
}

func TestPaloAltoTransitionFromHASecondaryToStandalone(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>passive</state><priority>200</priority><group>2</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>active</state><priority>100</priority><serial-num>SER-MASTER</serial-num>
  </peer-info>
</group>`
	fwHA := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-sec</devicename><serial>SER-SEC</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		`not-found`,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwHA.SystemInfo
	if err := pas.initHAInfo(fwHA); err != nil {
		t.Fatalf("initHAInfo(HA) error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(HA) error = %v", err)
	}
	secDevID := pas.NBFirewall.ID
	vcID := pas.NBVirtualChassis.ID
	masterID := pas.NBPeerFirewall.ID

	fwSolo := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-sec</devicename><serial>SER-SEC</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		`<enabled>no</enabled>`,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fwSolo.SystemInfo
	if err := pas2.initHAInfo(fwSolo); err != nil {
		t.Fatalf("initHAInfo(solo) error = %v", err)
	}
	fb.patches = make(map[string][]map[string]any)
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(solo) error = %v", err)
	}

	vcPatchPath := fmt.Sprintf("%s%d/", constants.VirtualChassisAPIPath, vcID)
	if len(fb.patches[vcPatchPath]) != 0 {
		t.Errorf("secondary leaving HA must not patch VC master, got %v", fb.patches[vcPatchPath])
	}
	devPatchPath := fmt.Sprintf("%s%d/", constants.DevicesAPIPath, secDevID)
	if len(fb.patches[devPatchPath]) != 1 {
		t.Fatalf("expected 1 device patch detaching secondary, got %v", fb.patches[devPatchPath])
	}
	if pas2.NBFirewall.VirtualChassis != nil {
		t.Errorf("expected secondary VirtualChassis cleared, got %+v", pas2.NBFirewall.VirtualChassis)
	}
	if vc, ok := nbi2.GetVirtualChassisByID(vcID); !ok || vc.Master == nil || vc.Master.ID != masterID {
		t.Errorf("expected VC master %d to remain unchanged, got %+v", masterID, vc)
	}
}

func TestPaloAltoPeerUnreachableKeepsVirtualChassis(t *testing.T) {
	haUpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>3</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-P2</serial-num>
  </peer-info>
</group>`
	fwUp := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-p1</devicename><serial>SER-P1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haUpXML,
		`not-found`,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwUp.SystemInfo
	if err := pas.initHAInfo(fwUp); err != nil {
		t.Fatalf("initHAInfo(up) error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(up) error = %v", err)
	}
	origVCID := pas.NBVirtualChassis.ID
	origVCName := pas.NBVirtualChassis.Name

	haPeerDownXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>3</group></local-info>
  <peer-info><conn-status>down</conn-status></peer-info>
</group>`
	fwDown := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-p1</devicename><serial>SER-P1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haPeerDownXML,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fwDown.SystemInfo
	if err := pas2.initHAInfo(fwDown); err != nil {
		t.Fatalf("initHAInfo(down) error = %v", err)
	}
	vcCreatesBefore := fb.creates[string(constants.VirtualChassisAPIPath)]
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(down) error = %v", err)
	}
	if fb.creates[string(constants.VirtualChassisAPIPath)] != vcCreatesBefore {
		t.Errorf("peer unreachable should reuse existing VC, not create a new one")
	}
	if pas2.NBFirewall.VirtualChassis == nil || pas2.NBFirewall.VirtualChassis.ID != origVCID {
		t.Errorf("expected device to stay in VC %d (%s), got %+v",
			origVCID, origVCName, pas2.NBFirewall.VirtualChassis)
	}
	if pas2.NBVirtualChassis == nil || pas2.NBVirtualChassis.Name != origVCName {
		t.Errorf("expected preserved VC name %q, got %+v", origVCName, pas2.NBVirtualChassis)
	}
}

func TestPaloAltoAmbiguousOrAbsentHAResponsePreservesVC(t *testing.T) {
	for _, tt := range []struct {
		name    string
		haOpXML string
		skipOp  bool
	}{
		{name: "absent enabled tag", haOpXML: ``},
		{name: "ambiguous enabled value", haOpXML: `<enabled>unknown</enabled>`},
		{name: "nil HAInfo", skipOp: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>4</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-AMB-2</serial-num>
  </peer-info>
</group>`
			fwHA := newFakePaloAltoFirewall(
				t,
				`<devicename>fw-amb</devicename><serial>SER-AMB-1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
				haOpXML,
				`not-found`,
			)
			fb, srv := newFakeNetboxForHA(t)
			pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
			pas.SystemInfo = fwHA.SystemInfo
			if err := pas.initHAInfo(fwHA); err != nil {
				t.Fatalf("initHAInfo(HA) error = %v", err)
			}
			if err := pas.Sync(nbi); err != nil {
				t.Fatalf("Sync(HA) error = %v", err)
			}
			devID := pas.NBFirewall.ID
			vcID := pas.NBVirtualChassis.ID

			pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
			pas2.SystemInfo = fwHA.SystemInfo
			if !tt.skipOp {
				fwAmbig := newFakePaloAltoFirewall(
					t,
					`<devicename>fw-amb</devicename><serial>SER-AMB-1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
					tt.haOpXML,
					`not-found`,
				)
				if err := pas2.initHAInfo(fwAmbig); err != nil {
					t.Fatalf("initHAInfo(%s) error = %v", tt.name, err)
				}
			}
			fb.patches = make(map[string][]map[string]any)
			if err := pas2.Sync(nbi2); err != nil {
				t.Fatalf("Sync(%s) error = %v", tt.name, err)
			}

			vcPatchPath := fmt.Sprintf("%s%d/", constants.VirtualChassisAPIPath, vcID)
			devPatchPath := fmt.Sprintf("%s%d/", constants.DevicesAPIPath, devID)
			if len(fb.patches[vcPatchPath]) != 0 {
				t.Errorf("VC should not be modified on %s, got %v", tt.name, fb.patches[vcPatchPath])
			}
			if len(fb.patches[devPatchPath]) != 0 {
				t.Errorf("device should not be detached on %s, got %v", tt.name, fb.patches[devPatchPath])
			}
			if pas2.NBFirewall.VirtualChassis == nil || pas2.NBFirewall.VirtualChassis.ID != vcID {
				t.Errorf("expected preserved VC %d, got %+v", vcID, pas2.NBFirewall.VirtualChassis)
			}
		})
	}
}

func TestPaloAltoManualVirtualChassisNotModifiedOnStandalone(t *testing.T) {
	fb, srv := newFakeNetboxForHA(t)
	ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	srcTag := map[string]any{"id": 2, "name": "pa-src", "slug": "pa-src"}
	typeTag := map[string]any{"id": 3, "name": "paloalto", "slug": "paloalto"}
	fb.store[string(constants.VirtualChassisAPIPath)] = map[int]map[string]any{
		80: {
			"id":     80,
			"name":   "manual-ha-vc",
			"master": map[string]any{"id": 90, "name": "fw-manual"},
			"tags":   []any{},
		},
	}
	fb.store[string(constants.DevicesAPIPath)] = map[int]map[string]any{
		90: {
			"id":              90,
			"name":            "fw-manual",
			"site":            map[string]any{"id": 10, "name": constants.DefaultSite},
			"serial":          "SER-MAN-1",
			"virtual_chassis": map[string]any{"id": 80, "name": "manual-ha-vc"},
			"vc_position":     1,
			"vc_priority":     100,
			"tags":            []any{ssotTag, srcTag, typeTag},
			"custom_fields":   map[string]any{"source": "pa-src", "orphan_last_seen": nil},
		},
	}

	fwSolo := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-manual</devicename><serial>SER-MAN-1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		`<enabled>no</enabled>`,
		`not-found`,
	)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwSolo.SystemInfo
	if err := pas.initHAInfo(fwSolo); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	fb.patches = make(map[string][]map[string]any)
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if len(fb.patches["/api/dcim/virtual-chassis/80/"]) != 0 {
		t.Errorf("manual VC 80 should not be modified, got %v", fb.patches["/api/dcim/virtual-chassis/80/"])
	}
	for _, patch := range fb.patches["/api/dcim/devices/90/"] {
		if _, hasVC := patch["virtual_chassis"]; hasVC {
			t.Errorf("device in manual VC should not be detached, got patch %v", patch)
		}
	}
	if pas.NBFirewall.VirtualChassis == nil || pas.NBFirewall.VirtualChassis.ID != 80 {
		t.Errorf("expected device to stay in manual VC 80, got %+v", pas.NBFirewall.VirtualChassis)
	}
}

func TestPaloAltoTwoSourcesNoDuplicateAndRenamesSyntheticPeer(t *testing.T) {
	haXMLA := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>1</group><mgmt-ip>10.0.0.1/24</mgmt-ip></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority>
    <mgmt-ip>10.0.0.2/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-B</serial-num><build-rel>11.1.0</build-rel>
  </peer-info>
</group>`
	haXMLB := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>passive</state><priority>200</priority><group>1</group><mgmt-ip>10.0.0.2/24</mgmt-ip></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>active</state><priority>100</priority>
    <mgmt-ip>10.0.0.1/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-A</serial-num><build-rel>11.1.0</build-rel>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group><group-id>1</group-id><mode><active-passive/></mode></group>
<interface><ha1><port>ha1-a</port></ha1></interface>`

	fwA := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-a</devicename><serial>SER-A</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haXMLA,
		haCfgXML,
	)
	fwB := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-b</devicename><serial>SER-B</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haXMLB,
		haCfgXML,
	)
	fb, srv := newFakeNetboxForHA(t)

	host, port := parseTestHostPort(t, srv.URL)
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	nbi := inventory.NewNetboxInventory(
		context.WithValue(t.Context(), constants.CtxSourceKey, "init"),
		l,
		&parser.NetboxConfig{
			HTTPScheme:     "http",
			Hostname:       host,
			Port:           port,
			APIToken:       "token",
			Timeout:        constants.DefaultAPITimeout,
			SourcePriority: []string{"src-a", "src-b"},
		},
		false,
	)
	if err := nbi.Init(); err != nil {
		t.Fatalf("nbi.Init() error = %v", err)
	}

	makeSource := func(name string, fw *pango.Firewall) *PaloAltoSource {
		s := &PaloAltoSource{}
		s.Logger = l
		s.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, name)
		s.SourceConfig = &parser.SourceConfig{
			Name:              name,
			HostSiteRelations: utils.RegexRelations{},
			SyncHACables:      true,
		}
		s.SourceNameTag = &objects.Tag{ID: 2, Name: "pa-src", Slug: "pa-src"}
		s.SourceTypeTag = &objects.Tag{ID: 3, Name: "paloalto", Slug: "paloalto"}
		s.SystemInfo = fw.SystemInfo
		if err := s.initHAInfo(fw); err != nil {
			t.Fatalf("initHAInfo(%s) error = %v", name, err)
		}
		return s
	}

	srcA := makeSource("src-a", fwA)
	if err := srcA.Sync(nbi); err != nil {
		t.Fatalf("srcA.Sync() error = %v", err)
	}
	syntheticPeerID := srcA.NBPeerFirewall.ID

	srcB := makeSource("src-b", fwB)
	if err := srcB.Sync(nbi); err != nil {
		t.Fatalf("srcB.Sync() error = %v", err)
	}

	if len(fb.store[string(constants.DevicesAPIPath)]) != 2 {
		t.Fatalf("expected exactly 2 devices, got %d: %v",
			len(fb.store[string(constants.DevicesAPIPath)]), fb.store[string(constants.DevicesAPIPath)])
	}
	if srcB.NBFirewall.ID != syntheticPeerID {
		t.Errorf("expected fw-b to reuse synthetic peer ID %d, got %d", syntheticPeerID, srcB.NBFirewall.ID)
	}
	if srcB.NBFirewall.Name != "fw-b" {
		t.Errorf("expected synthetic peer to be renamed to fw-b, got %q", srcB.NBFirewall.Name)
	}
	if _, ok := nbi.GetInterface("ha1-a", srcB.NBFirewall.ID); !ok {
		t.Error("expected ha1-a interface preserved on renamed fw-b")
	}
	if ip := nbi.GetIPAddressByAddress("10.0.0.2"); ip == nil {
		t.Error("expected management IP 10.0.0.2 preserved on renamed fw-b")
	}
	if len(fb.store[string(constants.CablesAPIPath)]) != 1 {
		t.Errorf("expected 1 HA1 cable preserved without duplicates, got %d", len(fb.store[string(constants.CablesAPIPath)]))
	}
}

func TestPaloAltoPriorityInversionPreservesVCPositions(t *testing.T) {
	haInitial := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-B</serial-num>
  </peer-info>
</group>`
	fw1 := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-a</devicename><serial>SER-A</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haInitial,
		`not-found`,
	)
	_, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fw1.SystemInfo
	if err := pas.initHAInfo(fw1); err != nil {
		t.Fatalf("initHAInfo(initial) error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(initial) error = %v", err)
	}
	origLocalPos := *pas.NBFirewall.VCPosition
	origPeerPos := *pas.NBPeerFirewall.VCPosition

	haInverted := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>passive</state><priority>200</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>active</state><priority>100</priority><serial-num>SER-B</serial-num>
  </peer-info>
</group>`
	fw2 := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-a</devicename><serial>SER-A</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haInverted,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fw2.SystemInfo
	if err := pas2.initHAInfo(fw2); err != nil {
		t.Fatalf("initHAInfo(inverted) error = %v", err)
	}
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(inverted) failed (possible vc_position collision): %v", err)
	}
	if *pas2.NBFirewall.VCPosition != origLocalPos || *pas2.NBPeerFirewall.VCPosition != origPeerPos {
		t.Errorf("vc_positions changed on priority inversion: got (%d,%d), want (%d,%d)",
			*pas2.NBFirewall.VCPosition, *pas2.NBPeerFirewall.VCPosition, origLocalPos, origPeerPos)
	}
	if *pas2.NBFirewall.VCPriority != 200 || *pas2.NBPeerFirewall.VCPriority != 100 {
		t.Errorf("vc_priorities not updated: got (%d,%d), want (200,100)",
			*pas2.NBFirewall.VCPriority, *pas2.NBPeerFirewall.VCPriority)
	}
	if pas2.NBVirtualChassis.Master == nil || pas2.NBVirtualChassis.Master.ID != pas2.NBPeerFirewall.ID {
		t.Errorf("expected VC master to follow active peer %d, got %+v",
			pas2.NBPeerFirewall.ID, pas2.NBVirtualChassis.Master)
	}
}

func TestPaloAltoSyncHACablesOptInByDefault(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-C2</serial-num>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group><group-id>1</group-id><mode><active-passive/></mode></group>
<interface><ha1><port>ha1-a</port></ha1></interface>`

	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-c1</devicename><serial>SER-C1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		haCfgXML,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if fb.creates[string(constants.VirtualChassisAPIPath)] != 1 {
		t.Fatalf("expected 1 VirtualChassis even with SyncHACables=false")
	}
	if fb.creates[string(constants.CablesAPIPath)] != 0 {
		t.Errorf("expected 0 cables when SyncHACables is false (default), got %d",
			fb.creates[string(constants.CablesAPIPath)])
	}
}

func TestPaloAltoSameDescriptionCreatesDistinctVirtualChassis(t *testing.T) {
	haCfg := `<enabled>yes</enabled><group><group-id>1</group-id><description>Production</description>` +
		`<mode><active-passive/></mode></group>`
	haParis := `<enabled>yes</enabled><group><mode>Active-Passive</mode>` +
		`<local-info><state>active</state><group>1</group></local-info>` +
		`<peer-info><conn-status>up</conn-status><state>passive</state><serial-num>PAR-2</serial-num></peer-info></group>`
	haLyon := `<enabled>yes</enabled><group><mode>Active-Passive</mode>` +
		`<local-info><state>active</state><group>1</group></local-info>` +
		`<peer-info><conn-status>up</conn-status><state>passive</state><serial-num>LYO-2</serial-num></peer-info></group>`

	fwParis := newFakePaloAltoFirewall(
		t, `<devicename>fw-paris</devicename><serial>PAR-1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haParis, haCfg,
	)
	fwLyon := newFakePaloAltoFirewall(
		t, `<devicename>fw-lyon</devicename><serial>LYO-1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haLyon, haCfg,
	)
	fb, srv := newFakeNetboxForHA(t)
	pasParis, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-paris")
	pasParis.SystemInfo = fwParis.SystemInfo
	if err := pasParis.initHAInfo(fwParis); err != nil {
		t.Fatal(err)
	}
	if err := pasParis.Sync(nbi); err != nil {
		t.Fatal(err)
	}

	pasLyon := &PaloAltoSource{}
	pasLyon.Logger = pasParis.Logger
	pasLyon.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, "pa-lyon")
	pasLyon.SourceConfig = &parser.SourceConfig{Name: "pa-lyon", HostSiteRelations: utils.RegexRelations{}}
	pasLyon.SourceNameTag = pasParis.SourceNameTag
	pasLyon.SourceTypeTag = pasParis.SourceTypeTag
	pasLyon.SystemInfo = fwLyon.SystemInfo
	if err := pasLyon.initHAInfo(fwLyon); err != nil {
		t.Fatal(err)
	}
	if err := pasLyon.Sync(nbi); err != nil {
		t.Fatal(err)
	}

	if len(fb.store[string(constants.VirtualChassisAPIPath)]) != 2 {
		t.Fatalf("expected 2 distinct VCs for same description 'Production', got %d",
			len(fb.store[string(constants.VirtualChassisAPIPath)]))
	}
	if pasParis.NBVirtualChassis.ID == pasLyon.NBVirtualChassis.ID {
		t.Error("Paris and Lyon HA pairs collided into the same VirtualChassis")
	}
}

func TestPaloAltoHAOpErrorDoesNotBlockSyncAndPreservesVC(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-E2</serial-num>
  </peer-info>
</group>`
	fwOK := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-err</devicename><serial>SER-E1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		`not-found`,
	)
	fb, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwOK.SystemInfo
	if err := pas.initHAInfo(fwOK); err != nil {
		t.Fatal(err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatal(err)
	}
	vcID := pas.NBVirtualChassis.ID

	fwDenied := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-err</devicename><serial>SER-E1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		`error`,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fwDenied.SystemInfo
	if err := pas2.initHAInfo(fwDenied); err != nil {
		t.Fatalf("initHAInfo() must not fail source on HA op error, got %v", err)
	}
	fb.patches = make(map[string][]map[string]any)
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync() after HA op error failed: %v", err)
	}
	if pas2.NBFirewall.VirtualChassis == nil || pas2.NBFirewall.VirtualChassis.ID != vcID {
		t.Errorf("expected VC %d preserved after HA op error, got %+v", vcID, pas2.NBFirewall.VirtualChassis)
	}
}

func TestPaloAltoFailoverToPassiveSingleSourceDoesNotOrphanIPs(t *testing.T) {
	haActive := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>active</state><priority>100</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority><serial-num>SER-F2</serial-num>
  </peer-info>
</group>`
	fwActive := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-f1</devicename><serial>SER-F1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haActive,
		`not-found`,
	)
	_, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fwActive.SystemInfo
	if err := pas.initHAInfo(fwActive); err != nil {
		t.Fatal(err)
	}
	pas.AggregateIfaces = []aggregate.Entry{
		{Name: "ae1", Mode: aggregate.ModeLayer3, StaticIps: []string{"198.51.100.2/24"}},
	}
	pas.Ifaces = map[string]eth.Entry{
		"ethernet1/1": {Name: "ethernet1/1", StaticIps: []string{"198.51.100.1/24"}},
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(active) error = %v", err)
	}

	haStandbyXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>passive</state><priority>100</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>active</state><priority>200</priority><serial-num>SER-F2</serial-num>
  </peer-info>
</group>`
	fwPassive := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-f1</devicename><serial>SER-F1</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
		haStandbyXML,
		`not-found`,
	)
	pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas2.SystemInfo = fwPassive.SystemInfo
	if err := pas2.initHAInfo(fwPassive); err != nil {
		t.Fatal(err)
	}
	pas2.AggregateIfaces = pas.AggregateIfaces
	pas2.Ifaces = pas.Ifaces
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(passive) error = %v", err)
	}
	if len(nbi2.OrphanManager.Items[constants.IPAddressesAPIPath]) != 0 {
		t.Errorf("failover to passive must not orphan existing dataplane IPs, got %v",
			nbi2.OrphanManager.Items[constants.IPAddressesAPIPath])
	}
	if len(nbi2.OrphanManager.Items[constants.PrefixesAPIPath]) != 0 {
		t.Errorf("failover to passive must not orphan existing prefixes, got %v",
			nbi2.OrphanManager.Items[constants.PrefixesAPIPath])
	}
}

func TestPaloAltoHAUnavailabilityDoesNotOrphanHAObjects(t *testing.T) {
	initialHAXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info>
    <state>active</state><priority>100</priority><group>1</group>
    <mgmt-ip>10.0.0.1/24</mgmt-ip><ha1-ipaddr>192.168.100.1</ha1-ipaddr>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority>
    <mgmt-ip>10.0.0.2/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-O2</serial-num><build-rel>11.1.0</build-rel>
    <ha1-ipaddr>192.168.100.2</ha1-ipaddr>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group><group-id>1</group-id><mode><active-passive/></mode></group>
<interface>
  <ha1><port>ha1-a</port><ip-address>192.168.100.1</ip-address><netmask>255.255.255.252</netmask></ha1>
</interface>`

	scenarios := []struct {
		name        string
		haOpXML     string
		haConfigXML string
		skipOp      bool
	}{
		{
			name: "peer unreachable without identity",
			haOpXML: `<enabled>yes</enabled><group><mode>Active-Passive</mode>` +
				`<local-info><state>active</state><priority>100</priority><group>1</group></local-info>` +
				`<peer-info><conn-status>down</conn-status></peer-info></group>`,
			haConfigXML: haCfgXML,
		},
		{
			name: "peer unreachable with serial still known",
			haOpXML: `<enabled>yes</enabled><group><mode>Active-Passive</mode>` +
				`<local-info><state>active</state><priority>100</priority><group>1</group>` +
				`<mgmt-ip>10.0.0.1/24</mgmt-ip><ha1-ipaddr>192.168.100.1</ha1-ipaddr></local-info>` +
				`<peer-info><conn-status>down</conn-status><serial-num>SER-O2</serial-num></peer-info></group>`,
			haConfigXML: haCfgXML,
		},
		{
			name:        "HA op available but HA config fetch error",
			haOpXML:     initialHAXML,
			haConfigXML: `error`,
		},
		{name: "HA op command error", haOpXML: `error`, haConfigXML: haCfgXML},
		{name: "absent enabled field", haOpXML: ``, haConfigXML: haCfgXML},
		{name: "ambiguous enabled value", haOpXML: `<enabled>unknown</enabled>`, haConfigXML: haCfgXML},
		{name: "HAInfo nil", skipOp: true},
	}

	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			fwInit := newFakePaloAltoFirewall(
				t,
				`<devicename>fw-o1</devicename><serial>SER-O1</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
				initialHAXML,
				haCfgXML,
			)
			fb, srv := newFakeNetboxForHA(t)
			pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
			pas.SourceConfig.SyncHACables = true
			pas.SystemInfo = fwInit.SystemInfo
			if err := pas.initHAInfo(fwInit); err != nil {
				t.Fatalf("initHAInfo(init) error = %v", err)
			}
			if err := pas.Sync(nbi); err != nil {
				t.Fatalf("Sync(init) error = %v", err)
			}

			pas2, nbi2 := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
			pas2.SourceConfig.SyncHACables = true
			pas2.SystemInfo = fwInit.SystemInfo
			if !sc.skipOp {
				fwNext := newFakePaloAltoFirewall(
					t,
					`<devicename>fw-o1</devicename><serial>SER-O1</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
					sc.haOpXML,
					sc.haConfigXML,
				)
				if err := pas2.initHAInfo(fwNext); err != nil {
					t.Fatalf("initHAInfo(%s) error = %v", sc.name, err)
				}
			}
			if err := pas2.Sync(nbi2); err != nil {
				t.Fatalf("Sync(%s) error = %v", sc.name, err)
			}

			fb.patches = make(map[string][]map[string]any)
			if err := nbi2.DeleteOrphans(false); err != nil {
				t.Fatalf("DeleteOrphans(false) error = %v", err)
			}
			for _, apiPath := range []constants.APIPath{
				constants.VirtualChassisAPIPath,
				constants.DevicesAPIPath,
				constants.InterfacesAPIPath,
				constants.CablesAPIPath,
				constants.IPAddressesAPIPath,
				constants.PrefixesAPIPath,
			} {
				if len(nbi2.OrphanManager.Items[apiPath]) != 0 {
					t.Errorf("%s: HA objects still queued as orphan for %s: %v",
						sc.name, apiPath, nbi2.OrphanManager.Items[apiPath])
				}
			}
			if len(fb.patches) != 0 {
				t.Errorf("%s: DeleteOrphans(false) unexpectedly patched objects: %v", sc.name, fb.patches)
			}
			if nbi2.IsIncomplete() {
				t.Errorf("%s: inventory should not be marked globally incomplete", sc.name)
			}
		})
	}
}

func TestPaloAltoActiveActiveDirectDeviceIDTag(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Active</mode>
  <local-info>
    <state>active-secondary</state>
    <priority>100</priority>
    <group>7</group>
    <device-id>1</device-id>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status>
    <state>active-primary</state>
    <priority>100</priority>
    <platform-model>PA-5220</platform-model>
    <serial-num>SER-DIR-0</serial-num>
    <build-rel>11.1.0</build-rel>
    <device-id>0</device-id>
  </peer-info>
</group>`
	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-dir-1</devicename><serial>SER-DIR-1</serial><model>PA-5220</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		`not-found`,
	)
	_, srv := newFakeNetboxForHA(t)
	pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if pas.NBFirewall.VCPosition == nil || *pas.NBFirewall.VCPosition != 2 {
		t.Errorf("local device-id 1 expected VCPosition 2, got %v", pas.NBFirewall.VCPosition)
	}
	if pas.NBPeerFirewall == nil || pas.NBPeerFirewall.VCPosition == nil || *pas.NBPeerFirewall.VCPosition != 1 {
		t.Errorf("peer device-id 0 expected VCPosition 1, got %+v", pas.NBPeerFirewall)
	}
	if pas.NBVirtualChassis.Master == nil || pas.NBVirtualChassis.Master.ID != pas.NBPeerFirewall.ID {
		t.Errorf("expected active-primary peer to be VC master, got %+v", pas.NBVirtualChassis.Master)
	}
}

func TestPaloAltoHADryRunEndToEnd(t *testing.T) {
	haOpXML := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info>
    <state>active</state><priority>100</priority><group>1</group>
    <mgmt-ip>10.0.0.1/24</mgmt-ip><ha1-ipaddr>192.168.100.1</ha1-ipaddr>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority>
    <mgmt-ip>10.0.0.2/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-DRY-2</serial-num><build-rel>11.1.0</build-rel>
    <ha1-ipaddr>192.168.100.2</ha1-ipaddr>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group><group-id>1</group-id><mode><active-passive/></mode></group>
<interface>
  <ha1><port>ha1-a</port><ip-address>192.168.100.1</ip-address><netmask>255.255.255.252</netmask></ha1>
</interface>`

	fw := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-dry-1</devicename><serial>SER-DRY-1</serial><model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haOpXML,
		haCfgXML,
	)
	fb, srv := newFakeNetboxForHA(t)
	host, port := parseTestHostPort(t, srv.URL)
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), constants.CtxSourceKey, "pa-dry")
	nbi := inventory.NewNetboxInventory(ctx, l, &parser.NetboxConfig{
		HTTPScheme: "http",
		Hostname:   host,
		Port:       port,
		APIToken:   "token",
		Timeout:    constants.DefaultAPITimeout,
	}, true)
	if err := nbi.Init(); err != nil {
		t.Fatalf("nbi.Init(dryRun=true) error = %v", err)
	}

	pas := &PaloAltoSource{}
	pas.Logger = l
	pas.Ctx = ctx
	pas.SourceConfig = &parser.SourceConfig{
		Name:              "pa-dry",
		HostSiteRelations: utils.RegexRelations{},
		SyncHACables:      true,
	}
	pas.SourceNameTag = &objects.Tag{ID: 2, Name: "pa-src", Slug: "pa-src"}
	pas.SourceTypeTag = &objects.Tag{ID: 3, Name: "paloalto", Slug: "paloalto"}
	pas.SystemInfo = fw.SystemInfo
	if err := pas.initHAInfo(fw); err != nil {
		t.Fatalf("initHAInfo() error = %v", err)
	}
	if err := pas.Sync(nbi); err != nil {
		t.Fatalf("Sync(dryRun=true) error = %v", err)
	}

	if len(fb.creates) != 0 || len(fb.patches) != 0 {
		t.Errorf("dry-run must perform 0 NetBox writes, got creates=%v patches=%v", fb.creates, fb.patches)
	}
	vc, ok := nbi.GetVirtualChassis("ha-group-1-SER-DRY-1-SER-DRY-2")
	if !ok || vc.Master == nil || vc.Master.ID != pas.NBFirewall.ID {
		t.Fatalf("expected dry-run VC with master=%d, got %+v", pas.NBFirewall.ID, vc)
	}
	if pas.NBPeerFirewall == nil {
		t.Fatal("expected dry-run peer firewall in inventory")
	}
	localHA1, ok1 := nbi.GetInterface("ha1-a", pas.NBFirewall.ID)
	peerHA1, ok2 := nbi.GetInterface("ha1-a", pas.NBPeerFirewall.ID)
	if !ok1 || !ok2 {
		t.Fatalf("expected ha1-a on both devices in dry-run (local=%v, peer=%v)", ok1, ok2)
	}
	termA := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: localHA1.ID}}
	termB := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: peerHA1.ID}}
	if _, ok := nbi.GetCableByTerminations(termA, termB); !ok {
		t.Error("expected HA1 cable in dry-run inventory")
	}
}

func TestPaloAltoHAConfigAbsentVsUnavailable(t *testing.T) {
	haOpXML := `<enabled>yes</enabled><group><mode>Active-Passive</mode>` +
		`<local-info><state>active</state><group>1</group></local-info></group>`
	sysXML := `<devicename>fw-cfg</devicename><serial>SER-CFG-1</serial>` +
		`<model>PA-440</model><sw-version>11.1.0</sw-version>`

	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name            string
		haCfgXML        string
		wantUnavailable bool
	}{
		{name: "config not found is absent not unavailable", haCfgXML: "not-found", wantUnavailable: false},
		{name: "config error sets ConfigUnavailable", haCfgXML: "error", wantUnavailable: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fw := newFakePaloAltoFirewall(t, sysXML, haOpXML, tt.haCfgXML)
			pas := &PaloAltoSource{}
			pas.Logger = l
			pas.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, "pa-cfg")
			pas.SystemInfo = fw.SystemInfo
			if err := pas.initHAInfo(fw); err != nil {
				t.Fatalf("initHAInfo() error = %v", err)
			}
			if pas.HAInfo == nil || pas.HAInfo.ConfigUnavailable != tt.wantUnavailable {
				t.Fatalf("ConfigUnavailable = %v, want %v", pas.HAInfo.ConfigUnavailable, tt.wantUnavailable)
			}
		})
	}
}

func TestPaloAltoTwoSourcesConcurrent(t *testing.T) {
	haXMLA := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info>
    <state>active</state><priority>100</priority><group>1</group>
    <mgmt-ip>10.0.0.1/24</mgmt-ip><ha1-ipaddr>192.168.100.1</ha1-ipaddr>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status><state>passive</state><priority>200</priority>
    <mgmt-ip>10.0.0.2/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-CONC-B</serial-num><build-rel>11.1.0</build-rel>
    <ha1-ipaddr>192.168.100.2</ha1-ipaddr>
  </peer-info>
</group>`
	haXMLB := `<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info>
    <state>passive</state><priority>200</priority><group>1</group>
    <mgmt-ip>10.0.0.2/24</mgmt-ip><ha1-ipaddr>192.168.100.2</ha1-ipaddr>
  </local-info>
  <peer-info>
    <conn-status>up</conn-status><state>active</state><priority>100</priority>
    <mgmt-ip>10.0.0.1/24</mgmt-ip><platform-model>PA-3220</platform-model>
    <serial-num>SER-CONC-A</serial-num><build-rel>11.1.0</build-rel>
    <ha1-ipaddr>192.168.100.1</ha1-ipaddr>
  </peer-info>
</group>`
	haCfgXML := `<enabled>yes</enabled>
<group><group-id>1</group-id><mode><active-passive/></mode></group>
<interface>
  <ha1><port>ha1-a</port><ip-address>192.168.100.1</ip-address><netmask>255.255.255.252</netmask></ha1>
</interface>`

	fwA := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-conc-a</devicename><serial>SER-CONC-A</serial>`+
			`<model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haXMLA,
		haCfgXML,
	)
	fwB := newFakePaloAltoFirewall(
		t,
		`<devicename>fw-conc-b</devicename><serial>SER-CONC-B</serial>`+
			`<model>PA-3220</model><sw-version>11.1.0</sw-version>`,
		haXMLB,
		haCfgXML,
	)

	const iterations = 15
	for iter := 0; iter < iterations; iter++ {
		fb, srv := newFakeNetboxForHA(t)
		host, port := parseTestHostPort(t, srv.URL)
		l, err := logger.New("", logger.ERROR)
		if err != nil {
			t.Fatal(err)
		}
		nbi := inventory.NewNetboxInventory(
			context.WithValue(t.Context(), constants.CtxSourceKey, "init"),
			l,
			&parser.NetboxConfig{
				HTTPScheme: "http",
				Hostname:   host,
				Port:       port,
				APIToken:   "token",
				Timeout:    constants.DefaultAPITimeout,
			},
			false,
		)
		if err := nbi.Init(); err != nil {
			t.Fatalf("iter %d: nbi.Init() error = %v", iter, err)
		}

		makeSrc := func(name string, fw *pango.Firewall) *PaloAltoSource {
			s := &PaloAltoSource{}
			s.Logger = l
			s.Ctx = context.WithValue(t.Context(), constants.CtxSourceKey, name)
			s.SourceConfig = &parser.SourceConfig{
				Name:              name,
				HostSiteRelations: utils.RegexRelations{},
				SyncHACables:      true,
			}
			s.SourceNameTag = &objects.Tag{ID: 2, Name: "pa-src", Slug: "pa-src"}
			s.SourceTypeTag = &objects.Tag{ID: 3, Name: "paloalto", Slug: "paloalto"}
			s.SystemInfo = fw.SystemInfo
			s.Ifaces = map[string]eth.Entry{
				"ethernet1/1": {Name: "ethernet1/1", StaticIps: []string{"198.51.100.1/24"}},
			}
			if err := s.initHAInfo(fw); err != nil {
				t.Fatalf("iter %d: initHAInfo(%s) error = %v", iter, name, err)
			}
			return s
		}

		srcA := makeSrc("firewall-a", fwA)
		srcB := makeSrc("firewall-b", fwB)

		var wg sync.WaitGroup
		errCh := make(chan error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := srcA.Sync(nbi); err != nil {
				errCh <- fmt.Errorf("srcA: %w", err)
			}
		}()
		go func() {
			defer wg.Done()
			if err := srcB.Sync(nbi); err != nil {
				errCh <- fmt.Errorf("srcB: %w", err)
			}
		}()
		wg.Wait()
		close(errCh)

		for err := range errCh {
			t.Fatalf("iter %d: concurrent sync error: %v", iter, err)
		}
		if len(fb.store[string(constants.DevicesAPIPath)]) != 2 {
			t.Fatalf("iter %d: expected 2 devices, got %d", iter, len(fb.store[string(constants.DevicesAPIPath)]))
		}
		if len(fb.store[string(constants.VirtualChassisAPIPath)]) != 1 {
			t.Fatalf("iter %d: expected 1 VC, got %d", iter, len(fb.store[string(constants.VirtualChassisAPIPath)]))
		}
		if len(fb.store[string(constants.CablesAPIPath)]) != 1 {
			t.Fatalf("iter %d: expected 1 HA1 cable, got %d", iter, len(fb.store[string(constants.CablesAPIPath)]))
		}
	}
}

func TestPaloAltoHAManualVirtualChassisPreserved(t *testing.T) {
	for _, tc := range []struct {
		name       string
		localName  string
		localSer   string
		localState string
		localPrio  string
		peerSer    string
		peerState  string
		peerPrio   string
		localDevID int
		peerDevID  int
	}{
		{
			name:       "HA master in manual VC",
			localName:  "fw-man-a",
			localSer:   "SER-MAN-1",
			localState: "active",
			localPrio:  "100",
			peerSer:    "SER-MAN-2",
			peerState:  "passive",
			peerPrio:   "200",
			localDevID: 90,
			peerDevID:  91,
		},
		{
			name:       "HA secondary in manual VC",
			localName:  "fw-man-b",
			localSer:   "SER-MAN-2",
			localState: "passive",
			localPrio:  "200",
			peerSer:    "SER-MAN-1",
			peerState:  "active",
			peerPrio:   "100",
			localDevID: 91,
			peerDevID:  90,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fb, srv := newFakeNetboxForHA(t)
			ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
			srcTag := map[string]any{"id": 2, "name": "pa-src", "slug": "pa-src"}
			typeTag := map[string]any{"id": 3, "name": "paloalto", "slug": "paloalto"}
			fb.store[string(constants.VirtualChassisAPIPath)] = map[int]map[string]any{
				80: {
					"id":     80,
					"name":   "PARIS-FIREWALLS",
					"master": map[string]any{"id": 90, "name": "fw-man-a"},
					"tags":   []any{},
				},
			}
			fb.store[string(constants.DevicesAPIPath)] = map[int]map[string]any{
				90: {
					"id":              90,
					"name":            "fw-man-a",
					"site":            map[string]any{"id": 10, "name": constants.DefaultSite},
					"serial":          "SER-MAN-1",
					"virtual_chassis": map[string]any{"id": 80, "name": "PARIS-FIREWALLS"},
					"vc_position":     1,
					"vc_priority":     100,
					"tags":            []any{ssotTag, srcTag, typeTag},
					"custom_fields":   map[string]any{"source": "pa-src", "orphan_last_seen": nil},
				},
				91: {
					"id":              91,
					"name":            "fw-man-b",
					"site":            map[string]any{"id": 10, "name": constants.DefaultSite},
					"serial":          "SER-MAN-2",
					"virtual_chassis": map[string]any{"id": 80, "name": "PARIS-FIREWALLS"},
					"vc_position":     2,
					"vc_priority":     200,
					"tags":            []any{ssotTag, srcTag, typeTag},
					"custom_fields":   map[string]any{"source": "pa-src", "orphan_last_seen": nil},
				},
			}

			haOpXML := fmt.Sprintf(`<enabled>yes</enabled>
<group>
  <mode>Active-Passive</mode>
  <local-info><state>%s</state><priority>%s</priority><group>1</group></local-info>
  <peer-info>
    <conn-status>up</conn-status><state>%s</state><priority>%s</priority>
    <platform-model>PA-440</platform-model><serial-num>%s</serial-num><build-rel>11.1.0</build-rel>
  </peer-info>
</group>`, tc.localState, tc.localPrio, tc.peerState, tc.peerPrio, tc.peerSer)

			sysXML := fmt.Sprintf(
				`<devicename>%s</devicename><serial>%s</serial><model>PA-440</model><sw-version>11.1.0</sw-version>`,
				tc.localName,
				tc.localSer,
			)
			fw := newFakePaloAltoFirewall(t, sysXML, haOpXML, `not-found`)
			pas, nbi := newTestPaloAltoAndInventory(t, srv.URL, "pa-src")
			pas.SystemInfo = fw.SystemInfo
			if err := pas.initHAInfo(fw); err != nil {
				t.Fatalf("initHAInfo() error = %v", err)
			}
			fb.patches = make(map[string][]map[string]any)
			fb.creates = make(map[string]int)
			if err := pas.Sync(nbi); err != nil {
				t.Fatalf("Sync() error = %v", err)
			}

			if fb.creates[string(constants.VirtualChassisAPIPath)] != 0 {
				t.Errorf("must not create unused SSOT VirtualChassis when manual VC exists, got %d",
					fb.creates[string(constants.VirtualChassisAPIPath)])
			}
			if len(fb.patches["/api/dcim/virtual-chassis/80/"]) != 0 {
				t.Errorf("manual VC 80 must not be modified, got patches %v",
					fb.patches["/api/dcim/virtual-chassis/80/"])
			}
			for _, devID := range []int{tc.localDevID, tc.peerDevID} {
				patchPath := fmt.Sprintf("%s%d/", constants.DevicesAPIPath, devID)
				for _, patch := range fb.patches[patchPath] {
					for _, forbidden := range []string{"virtual_chassis", "vc_position", "vc_priority"} {
						if _, has := patch[forbidden]; has {
							t.Errorf("device %d must not change %s in manual VC, got patch %v", devID, forbidden, patch)
						}
					}
				}
			}
			if pas.NBFirewall.VirtualChassis == nil || pas.NBFirewall.VirtualChassis.ID != 80 {
				t.Errorf("expected local firewall to remain in manual VC 80, got %+v", pas.NBFirewall.VirtualChassis)
			}
			if pas.NBPeerFirewall == nil || pas.NBPeerFirewall.VirtualChassis == nil ||
				pas.NBPeerFirewall.VirtualChassis.ID != 80 {
				t.Errorf("expected peer firewall to remain in manual VC 80, got %+v", pas.NBPeerFirewall)
			}
		})
	}
}

func TestFormatIPWithNetmask(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		netmask string
		want    string
	}{
		{name: "already cidr", ip: "10.0.0.1/24", netmask: "", want: "10.0.0.1/24"},
		{name: "ipv4 with mask", ip: "192.168.100.1", netmask: "255.255.255.252", want: "192.168.100.1/30"},
		{name: "ipv4 without mask", ip: "10.0.0.5", netmask: "", want: "10.0.0.5/32"},
		{name: "ipv6 without mask", ip: "2001:db8::1", netmask: "", want: "2001:db8::1/128"},
		{name: "empty", ip: "", netmask: "255.255.255.0", want: ""},
		{name: "invalid", ip: "not-an-ip", netmask: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatIPWithNetmask(tt.ip, tt.netmask); got != tt.want {
				t.Errorf("formatIPWithNetmask(%q, %q) = %q, want %q", tt.ip, tt.netmask, got, tt.want)
			}
		})
	}
}
