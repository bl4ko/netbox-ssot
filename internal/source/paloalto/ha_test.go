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
	mu      sync.Mutex
	nextID  int
	store   map[string]map[int]map[string]any
	creates map[string]int
	patches map[string][]map[string]any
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
			fb.patches[r.URL.Path] = append(fb.patches[r.URL.Path], body)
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
	if statusStr, ok := body["status"].(string); ok {
		body["status"] = map[string]any{"value": statusStr, "label": statusStr}
	}
	if typeStr, ok := body["type"].(string); ok && collection == string(constants.InterfacesAPIPath) {
		body["type"] = map[string]any{"value": typeStr, "label": typeStr}
	}
	if tagIDs, ok := body["tags"].([]any); ok {
		tags := make([]any, 0, len(tagIDs))
		for _, raw := range tagIDs {
			if id, okNum := raw.(float64); okNum {
				tags = append(tags, fb.lookupNested(string(constants.TagsAPIPath), int(id)))
			} else if obj, okMap := raw.(map[string]any); okMap {
				if id, okNum := obj["id"].(float64); okNum {
					tags = append(tags, fb.lookupNested(string(constants.TagsAPIPath), int(id)))
				}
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
		if id, ok := body[field].(float64); ok {
			body[field] = fb.lookupNested(refCol, int(id))
		} else if obj, ok := body[field].(map[string]any); ok {
			if id, okNum := obj["id"].(float64); okNum {
				body[field] = fb.lookupNested(refCol, int(id))
			}
		}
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
	if pas.HAInfo != nil {
		t.Fatalf("expected nil HAInfo for standalone firewall, got %+v", pas.HAInfo)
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

	vc, ok := nbi.GetVirtualChassis("dc1-fw-ha")
	if !ok {
		t.Fatal("expected VirtualChassis dc1-fw-ha to be created")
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
	if err := pas2.Sync(nbi2); err != nil {
		t.Fatalf("Sync(solo) error = %v", err)
	}
	patchPath := fmt.Sprintf("%s%d/", constants.DevicesAPIPath, devID)
	if len(fb.patches[patchPath]) != 1 {
		t.Fatalf("expected 1 device patch clearing VC on %s, got %v", patchPath, fb.patches[patchPath])
	}
	if fb.patches[patchPath][0]["virtual_chassis"] != nil {
		t.Errorf("expected virtual_chassis=null, got %v", fb.patches[patchPath][0]["virtual_chassis"])
	}
	if pas2.NBFirewall.VirtualChassis != nil {
		t.Errorf("expected cleared VirtualChassis on local device, got %+v", pas2.NBFirewall.VirtualChassis)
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
