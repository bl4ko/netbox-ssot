package inventory

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/parser"
)

type fakeHANetbox struct {
	mu         sync.Mutex
	nextID     int
	devices    map[int]map[string]any
	vcs        map[int]map[string]any
	cables     map[int]map[string]any
	patches    map[string][]map[string]any
	patchOrder []string
	creates    map[string][]map[string]any
}

func newFakeHANetbox(t *testing.T) (*fakeHANetbox, *httptest.Server) {
	t.Helper()
	f := &fakeHANetbox{
		nextID:  100,
		devices: make(map[int]map[string]any),
		vcs:     make(map[int]map[string]any),
		cables:  make(map[int]map[string]any),
		patches: make(map[string][]map[string]any),
		creates: make(map[string][]map[string]any),
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case strings.TrimSuffix(r.URL.Path, "/") == "/api/status":
			_, _ = io.WriteString(w, `{"netbox-version":"4.2.10"}`)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.TagsAPIPath):
			_, _ = io.WriteString(w, `{"count":1,"results":[{"id":1,"name":"netbox-ssot","slug":"netbox-ssot"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.DevicesAPIPath):
			encodeMapResults(t, w, f.devices)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.VirtualChassisAPIPath):
			encodeMapResults(t, w, f.vcs)
		case r.Method == http.MethodGet && r.URL.Path == string(constants.CablesAPIPath):
			encodeMapResults(t, w, f.cables)
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"count":0,"results":[]}`)
		case r.Method == http.MethodPost:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode POST %s: %v", r.URL.Path, err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			f.nextID++
			body["id"] = f.nextID
			normalizeResponseBody(r.URL.Path, body)
			f.creates[r.URL.Path] = append(f.creates[r.URL.Path], body)
			switch r.URL.Path {
			case string(constants.DevicesAPIPath):
				f.devices[f.nextID] = body
			case string(constants.VirtualChassisAPIPath):
				f.vcs[f.nextID] = body
			case string(constants.CablesAPIPath):
				f.cables[f.nextID] = body
			}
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
			if errPayload := f.validateDevicePatch(r.URL.Path, body); errPayload != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				if err := json.NewEncoder(w).Encode(errPayload); err != nil {
					t.Errorf("encode PATCH error %s: %v", r.URL.Path, err)
				}
				return
			}
			f.patches[r.URL.Path] = append(f.patches[r.URL.Path], body)
			f.patchOrder = append(f.patchOrder, r.URL.Path)
			stored := f.applyPatch(r.URL.Path, body)
			if err := json.NewEncoder(w).Encode(stored); err != nil {
				t.Errorf("encode PATCH %s: %v", r.URL.Path, err)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

func encodeMapResults(t *testing.T, w http.ResponseWriter, items map[int]map[string]any) {
	t.Helper()
	results := make([]map[string]any, 0, len(items))
	for _, item := range items {
		results = append(results, item)
	}
	if err := json.NewEncoder(w).Encode(map[string]any{"count": len(results), "results": results}); err != nil {
		t.Errorf("encode results: %v", err)
	}
}

func normalizeResponseBody(path string, body map[string]any) {
	if path == string(constants.CustomFieldsAPIPath) {
		for _, choiceField := range []string{"type", "filter_logic", "ui_visible", "ui_editable"} {
			if val, ok := body[choiceField].(string); ok {
				body[choiceField] = map[string]any{"value": val, "label": val}
			}
		}
	}
	if statusStr, ok := body["status"].(string); ok {
		label := strings.ToUpper(statusStr[:1]) + statusStr[1:]
		body["status"] = map[string]any{"value": statusStr, "label": label}
	}
	if tagIDs, ok := body["tags"].([]any); ok {
		tags := make([]any, 0, len(tagIDs))
		for _, raw := range tagIDs {
			if extractRefID(raw) == 1 {
				tags = append(tags, map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"})
			}
		}
		body["tags"] = tags
	}
	if path == string(constants.VirtualChassisAPIPath) {
		if masterID := extractRefID(body["master"]); masterID != 0 {
			body["master"] = map[string]any{"id": masterID}
		}
	}
	if path == string(constants.DevicesAPIPath) {
		if siteID := extractRefID(body["site"]); siteID != 0 {
			body["site"] = map[string]any{"id": siteID}
		}
		if vcID := extractRefID(body["virtual_chassis"]); vcID != 0 {
			body["virtual_chassis"] = map[string]any{"id": vcID}
		}
	}
}

func (f *fakeHANetbox) validateDevicePatch(path string, body map[string]any) map[string][]string {
	if !strings.HasPrefix(path, string(constants.DevicesAPIPath)) {
		return nil
	}
	vcVal, hasVC := body["virtual_chassis"]
	if !hasVC {
		return nil
	}
	idStr := strings.Trim(strings.TrimPrefix(path, string(constants.DevicesAPIPath)), "/")
	devID, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}
	newVCID := extractRefID(vcVal)
	for vcID, vc := range f.vcs {
		if extractRefID(vc["master"]) == devID && newVCID != vcID {
			return map[string][]string{
				"virtual_chassis": {
					"Device cannot be removed from virtual chassis because it is currently designated as its master.",
				},
			}
		}
	}
	return nil
}

func extractRefID(raw any) int {
	switch v := raw.(type) {
	case int:
		return v
	case float64:
		return int(v)
	case map[string]any:
		return extractRefID(v["id"])
	default:
		return 0
	}
}

func (f *fakeHANetbox) applyPatch(path string, body map[string]any) map[string]any {
	var store map[int]map[string]any
	var prefix string
	switch {
	case strings.HasPrefix(path, string(constants.DevicesAPIPath)):
		store = f.devices
		prefix = string(constants.DevicesAPIPath)
	case strings.HasPrefix(path, string(constants.VirtualChassisAPIPath)):
		store = f.vcs
		prefix = string(constants.VirtualChassisAPIPath)
	case strings.HasPrefix(path, string(constants.CablesAPIPath)):
		store = f.cables
		prefix = string(constants.CablesAPIPath)
	default:
		return map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	}
	idStr := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	id, _ := strconv.Atoi(idStr)
	stored := store[id]
	if stored == nil {
		stored = map[string]any{"id": id}
		store[id] = stored
	}
	for k, v := range body {
		stored[k] = v
	}
	normalizeResponseBody(prefix, stored)
	return stored
}

func newTestHAInventory(t *testing.T, srvURL string, sourcePriority []string) *NetboxInventory {
	t.Helper()
	u, err := url.Parse(srvURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "pa-src")
	nbi := NewNetboxInventory(ctx, l, &parser.NetboxConfig{
		HTTPScheme:     "http",
		Hostname:       u.Hostname(),
		Port:           port,
		APIToken:       "token",
		Timeout:        constants.DefaultAPITimeout,
		SourcePriority: sourcePriority,
	}, false)
	if err := nbi.Init(); err != nil {
		t.Fatalf("nbi.Init() failed: %v", err)
	}
	return nbi
}

func TestVirtualChassisAndClearMembership(t *testing.T) {
	f, srv := newFakeHANetbox(t)
	ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	f.vcs[50] = map[string]any{
		"id":            50,
		"name":          "ha-group-1",
		"domain":        "ha-group-1",
		"tags":          []any{ssotTag},
		"custom_fields": map[string]any{"source": "pa-src", "ha_mode": "active-passive"},
	}
	f.devices[60] = map[string]any{
		"id":              60,
		"name":            "fw-1",
		"site":            map[string]any{"id": 10, "name": "dc1"},
		"serial":          "SER-001",
		"virtual_chassis": map[string]any{"id": 50, "name": "ha-group-1"},
		"vc_position":     1,
		"vc_priority":     100,
		"tags":            []any{ssotTag},
		"custom_fields":   map[string]any{"source": "pa-src", "ha_state": "active", "orphan_last_seen": nil},
	}

	nbi := newTestHAInventory(t, srv.URL, []string{"pa-src"})
	ctx := nbi.Ctx

	if dev, ok := nbi.GetDeviceBySerial("ser-001"); !ok || dev.ID != 60 {
		t.Fatalf("GetDeviceBySerial() = (%+v, %v), want device 60", dev, ok)
	}

	vc, ok := nbi.GetVirtualChassis("ha-group-1")
	if !ok || vc.ID != 50 {
		t.Fatalf("GetVirtualChassis() = (%+v, %v), want VC 50", vc, ok)
	}

	_, err := nbi.AddVirtualChassis(ctx, &objects.VirtualChassis{
		NetboxObject: objects.NetboxObject{
			CustomFields: map[string]interface{}{constants.CustomFieldHAModeName: "active-passive"},
		},
		Name:   "ha-group-1",
		Domain: "ha-group-1",
		Master: &objects.Device{NetboxObject: objects.NetboxObject{ID: 60}},
	})
	if err != nil {
		t.Fatalf("AddVirtualChassis() error = %v", err)
	}
	if len(f.patches["/api/dcim/virtual-chassis/50/"]) != 1 {
		t.Fatalf("expected 1 VC patch for master, got %v", f.patches["/api/dcim/virtual-chassis/50/"])
	}

	_, err = nbi.AddDevice(ctx, &objects.Device{
		Name:         "fw-1",
		Site:         &objects.Site{NetboxObject: objects.NetboxObject{ID: 10}},
		SerialNumber: "SER-001",
	}, DeviceSyncOptions{ClearVirtualChassis: true})
	if err != nil {
		t.Fatalf("AddDevice(ClearVirtualChassis) error = %v", err)
	}
	vcPatches := f.patches["/api/dcim/virtual-chassis/50/"]
	if len(vcPatches) != 2 {
		t.Fatalf("expected 2 VC patches (set master then clear master), got %v", vcPatches)
	}
	if masterVal, hasMaster := vcPatches[1]["master"]; !hasMaster || masterVal != nil {
		t.Errorf("expected second VC patch to clear master=null, got %#v", vcPatches[1])
	}
	devPatches := f.patches["/api/dcim/devices/60/"]
	if len(devPatches) != 1 {
		t.Fatalf("expected 1 device patch clearing VC, got %v", devPatches)
	}
	for _, field := range []string{"virtual_chassis", "vc_position", "vc_priority"} {
		val, exists := devPatches[0][field]
		if !exists || val != nil {
			t.Errorf("expected %s=null in patch, got %#v", field, devPatches[0])
		}
	}
	cf, ok := devPatches[0]["custom_fields"].(map[string]any)
	if !ok || cf[constants.CustomFieldHAStateName] != nil {
		t.Errorf("expected ha_state=null in custom_fields patch, got %#v", devPatches[0]["custom_fields"])
	}
}

func TestClearMembershipSkipsManualVirtualChassis(t *testing.T) {
	f, srv := newFakeHANetbox(t)
	ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	f.vcs[55] = map[string]any{
		"id":     55,
		"name":   "manual-vc",
		"master": map[string]any{"id": 65, "name": "fw-manual"},
		"tags":   []any{},
	}
	f.devices[65] = map[string]any{
		"id":              65,
		"name":            "fw-manual",
		"site":            map[string]any{"id": 10, "name": "dc1"},
		"serial":          "SER-MAN",
		"virtual_chassis": map[string]any{"id": 55, "name": "manual-vc"},
		"vc_position":     1,
		"vc_priority":     100,
		"tags":            []any{ssotTag},
		"custom_fields":   map[string]any{"source": "pa-src", "orphan_last_seen": nil},
	}

	nbi := newTestHAInventory(t, srv.URL, []string{"pa-src"})
	dev, err := nbi.AddDevice(nbi.Ctx, &objects.Device{
		Name:         "fw-manual",
		Site:         &objects.Site{NetboxObject: objects.NetboxObject{ID: 10}},
		SerialNumber: "SER-MAN",
	}, DeviceSyncOptions{ClearVirtualChassis: true})
	if err != nil {
		t.Fatalf("AddDevice() error = %v", err)
	}
	if len(f.patches["/api/dcim/virtual-chassis/55/"]) != 0 {
		t.Errorf("manual VC should not be patched, got %v", f.patches["/api/dcim/virtual-chassis/55/"])
	}
	if len(f.patches["/api/dcim/devices/65/"]) != 0 {
		t.Errorf("device in manual VC should not be detached, got %v", f.patches["/api/dcim/devices/65/"])
	}
	if dev.VirtualChassis == nil || dev.VirtualChassis.ID != 55 {
		t.Errorf("expected device to stay in manual VC 55, got %+v", dev.VirtualChassis)
	}
}

func TestGetUniqueDeviceBySerialAmbiguous(t *testing.T) {
	f, srv := newFakeHANetbox(t)
	ssotTag := map[string]any{"id": 1, "name": constants.SsotTagName, "slug": "netbox-ssot"}
	f.devices[71] = map[string]any{
		"id":     71,
		"name":   "fw-dup-1",
		"site":   map[string]any{"id": 10, "name": "dc1"},
		"serial": "DUP-SER",
		"tags":   []any{ssotTag},
	}
	f.devices[72] = map[string]any{
		"id":     72,
		"name":   "fw-dup-2",
		"site":   map[string]any{"id": 10, "name": "dc1"},
		"serial": "DUP-SER",
		"tags":   []any{ssotTag},
	}
	nbi := newTestHAInventory(t, srv.URL, []string{"pa-src"})
	if dev, ok, ambiguous := nbi.GetUniqueDeviceBySerial("DUP-SER"); dev != nil || ok || !ambiguous {
		t.Fatalf("GetUniqueDeviceBySerial(DUP-SER) = (%v, %v, %v), want (nil, false, true)", dev, ok, ambiguous)
	}
}

func TestCableSymmetricMatchingAndManualProtection(t *testing.T) {
	f, srv := newFakeHANetbox(t)
	f.cables[70] = map[string]any{
		"id":     70,
		"label":  "manual-link",
		"status": map[string]any{"value": "connected", "label": "Connected"},
		"a_terminations": []any{
			map[string]any{"object_type": "dcim.interface", "object_id": 501},
		},
		"b_terminations": []any{
			map[string]any{"object_type": "dcim.interface", "object_id": 502},
		},
		"tags": []any{},
	}

	nbi := newTestHAInventory(t, srv.URL, []string{"pa-src"})
	ctx := nbi.Ctx

	termA := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 201}}
	termB := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 202}}

	created, err := nbi.AddCable(ctx, &objects.Cable{
		Status:        &objects.CableStatusConnected,
		Label:         "HA1",
		ATerminations: termA,
		BTerminations: termB,
	})
	if err != nil {
		t.Fatalf("AddCable() create error = %v", err)
	}
	if _, ok := nbi.GetCableByTerminations(termB, termA); !ok {
		t.Fatal("GetCableByTerminations(B, A) did not find symmetric cable")
	}

	reused, err := nbi.AddCable(ctx, &objects.Cable{
		Status:        &objects.CableStatusConnected,
		Label:         "HA1",
		ATerminations: termB,
		BTerminations: termA,
	})
	if err != nil {
		t.Fatalf("AddCable() reversed error = %v", err)
	}
	if reused.ID != created.ID {
		t.Errorf("expected reversed cable to reuse ID %d, got %d", created.ID, reused.ID)
	}
	if len(f.creates[string(constants.CablesAPIPath)]) != 1 {
		t.Errorf("expected exactly 1 cable POST, got %d", len(f.creates[string(constants.CablesAPIPath)]))
	}
	cablePatchPath := "/api/dcim/cables/" + strconv.Itoa(created.ID) + "/"
	if len(f.patches[cablePatchPath]) != 0 {
		t.Errorf("expected 0 cable patches for reversed identical cable, got %v", f.patches[cablePatchPath])
	}

	manualTerm := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 501}}
	otherTerm := []objects.CableTermination{{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 999}}
	kept, err := nbi.AddCable(ctx, &objects.Cable{
		Status:        &objects.CableStatusConnected,
		Label:         "HA2",
		ATerminations: manualTerm,
		BTerminations: otherTerm,
	})
	if err != nil {
		t.Fatalf("AddCable() on manually cabled interface error = %v", err)
	}
	if kept.ID != 70 {
		t.Errorf("expected manual cable ID 70 to be preserved, got %d", kept.ID)
	}
}

func TestOrphanPriorityOrderForHAObjects(t *testing.T) {
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatal(err)
	}
	om := NewOrphanManager(l)
	pos := make(map[constants.APIPath]int, len(om.OrphanObjectPriority))
	for i := 0; i < len(om.OrphanObjectPriority); i++ {
		path, ok := om.OrphanObjectPriority[i]
		if !ok {
			t.Fatalf("gap in OrphanObjectPriority at index %d", i)
		}
		pos[path] = i
	}
	if pos[constants.CablesAPIPath] >= pos[constants.InterfacesAPIPath] {
		t.Errorf("expected cables (%d) before interfaces (%d)",
			pos[constants.CablesAPIPath], pos[constants.InterfacesAPIPath])
	}
	if pos[constants.DevicesAPIPath] >= pos[constants.VirtualChassisAPIPath] {
		t.Errorf("expected devices (%d) before virtual chassis (%d)",
			pos[constants.DevicesAPIPath], pos[constants.VirtualChassisAPIPath])
	}
}
