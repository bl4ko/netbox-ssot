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
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
)

func newSecurityTestInventory(
	t *testing.T,
	handler http.HandlerFunc,
) (*NetboxInventory, context.Context) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	parsed, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatalf("parse port: %v", err)
	}
	l, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("logger: %v", err)
	}
	ctx := context.WithValue(context.Background(), constants.CtxSourceKey, "test-source")
	nbi := NewNetboxInventory(ctx, l, &parser.NetboxConfig{
		HTTPScheme: "http",
		Hostname:   parsed.Hostname(),
		Port:       port,
		APIToken:   "test-token",
		Timeout:    constants.DefaultAPITimeout,
		Tag:        "custom-ssot-tag",
	}, false)
	api, err := service.NewNetboxClient(
		l,
		srv.URL,
		"test-token",
		false,
		constants.DefaultAPITimeout,
		"",
		false,
	)
	if err != nil {
		t.Fatalf("NewNetboxClient: %v", err)
	}
	nbi.NetboxAPI = api
	nbi.SsotTag = &objects.Tag{ID: 1, Name: constants.SsotTagName, Slug: constants.SsotTagName}
	nbi.tagsIndexByName = map[string]*objects.Tag{}
	nbi.contactsIndexByName = map[string]*objects.Contact{}
	nbi.vmsIndexByNameAndClusterID = map[string]map[int]*objects.VM{}
	nbi.vmInterfacesIndexByID = map[int]*objects.VMInterface{
		501: {
			NetboxObject: objects.NetboxObject{ID: 501},
			Name:         "eth0",
			VM:           &objects.VM{NetboxObject: objects.NetboxObject{ID: 7}, Name: "vm-1"},
		},
	}
	nbi.ipAddressesIndex = map[constants.ContentType]map[string]map[string]map[string]*objects.IPAddress{}
	return nbi, ctx
}

func TestManualNonSSOTObjectsStayReadOnly(t *testing.T) {
	patchCount := 0
	nbi, ctx := newSecurityTestInventory(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			patchCount++
		}
		w.WriteHeader(http.StatusInternalServerError)
	})

	manualContact := &objects.Contact{
		NetboxObject: objects.NetboxObject{ID: 42, Description: "owner-maintained"},
		Name:         "alice",
		Email:        "alice@example.com",
	}
	nbi.contactsIndexByName[manualContact.Name] = manualContact

	gotContact, err := nbi.AddContact(ctx, &objects.Contact{
		Name:  "alice",
		Email: "spoofed@example.com",
	})
	if err != nil {
		t.Fatalf("AddContact() error = %v", err)
	}
	if gotContact != manualContact || gotContact.Email != "alice@example.com" {
		t.Errorf("manual contact modified: got %+v", gotContact)
	}
	if gotContact.HasTagByName(constants.SsotTagName) {
		t.Errorf("manual contact unexpectedly tagged with %s", constants.SsotTagName)
	}

	manualVM := &objects.VM{
		NetboxObject: objects.NetboxObject{ID: 77, Description: "hand-crafted"},
		Name:         "db-primary",
		Cluster:      &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 5}},
	}
	nbi.vmsIndexByNameAndClusterID["db-primary"] = map[int]*objects.VM{5: manualVM}

	gotVM, err := nbi.AddVM(ctx, &objects.VM{
		NetboxObject: objects.NetboxObject{Description: "overwritten"},
		Name:         "db-primary",
		Cluster:      &objects.Cluster{NetboxObject: objects.NetboxObject{ID: 5}},
	})
	if err != nil {
		t.Fatalf("AddVM() error = %v", err)
	}
	if gotVM != manualVM || gotVM.Description != "hand-crafted" {
		t.Errorf("manual VM modified: got %+v", gotVM)
	}
	if patchCount != 0 {
		t.Errorf("patchCount = %d, want 0 for non-SSOT objects", patchCount)
	}
}

func writeSecTestJSON(t *testing.T, w http.ResponseWriter, v interface{}) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("encode json: %v", err)
	}
}

func TestAddExternalTagReservedAndReadOnly(t *testing.T) {
	const createdTagID = 99
	patchCount := 0
	postCount := 0
	nbi, ctx := newSecurityTestInventory(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			patchCount++
			w.WriteHeader(http.StatusInternalServerError)
		case http.MethodPost:
			postCount++
			body, _ := io.ReadAll(r.Body)
			var req objects.Tag
			_ = json.Unmarshal(body, &req)
			req.ID = createdTagID
			w.WriteHeader(http.StatusCreated)
			writeSecTestJSON(t, w, &req)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	reserved := []string{
		"",
		"   ",
		constants.SsotTagName,
		"NETBOX-SSOT",
		constants.OrphanTagName,
		constants.IgnoreDeviceTypeTagName,
		"Source: proxmox",
		"source:vmware",
		"custom-ssot-tag",
	}
	for _, name := range reserved {
		if _, err := nbi.AddExternalTag(ctx, &objects.Tag{Name: name, Slug: "x"}); err == nil {
			t.Errorf("AddExternalTag(%q) succeeded, want error", name)
		}
	}

	existing := &objects.Tag{ID: 12, Name: "prod", Slug: "prod", Color: "ff0000"}
	nbi.tagsIndexByName["prod"] = existing
	gotExisting, err := nbi.AddExternalTag(ctx, &objects.Tag{Name: "prod", Slug: "prod", Color: "00ff00"})
	if err != nil {
		t.Fatalf("AddExternalTag(existing) error = %v", err)
	}
	if gotExisting != existing || gotExisting.Color != "ff0000" {
		t.Errorf("existing external tag mutated: %+v", gotExisting)
	}
	if patchCount != 0 {
		t.Errorf("patchCount = %d, want 0", patchCount)
	}

	created, err := nbi.AddExternalTag(ctx, &objects.Tag{Name: "team-a", Slug: "team-a", Color: "00ff00"})
	if err != nil {
		t.Fatalf("AddExternalTag(new) error = %v", err)
	}
	if created.ID != createdTagID || postCount != 1 {
		t.Errorf("created = %+v, postCount = %d, want ID %d and 1 POST", created, postCount, createdTagID)
	}
}

func TestAddIPAddressDuplicateFallbackBoundaries(t *testing.T) {
	ssotTags := []*objects.Tag{{ID: 1, Name: constants.SsotTagName, Slug: constants.SsotTagName}}
	vrfA := &objects.VRF{NetboxObject: objects.NetboxObject{ID: 10}, Name: "vrf-a"}
	vrfB := &objects.VRF{NetboxObject: objects.NetboxObject{ID: 20}, Name: "vrf-b"}
	tenantA := &objects.Tenant{NetboxObject: objects.NetboxObject{ID: 30}, Name: "tenant-a"}
	tenantB := &objects.Tenant{NetboxObject: objects.NetboxObject{ID: 40}, Name: "tenant-b"}

	tests := []struct {
		name       string
		candidates []objects.IPAddress
		incoming   *objects.IPAddress
		wantAdopt  bool
		wantVRFArg string
	}{
		{
			name: "refuses already assigned IP",
			candidates: []objects.IPAddress{{
				NetboxObject:       objects.NetboxObject{ID: 201, Tags: ssotTags},
				Address:            "10.0.0.10/24",
				AssignedObjectID:   500,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			}},
			incoming: &objects.IPAddress{
				Address:            "10.0.0.10/24",
				AssignedObjectID:   501,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			},
			wantAdopt:  false,
			wantVRFArg: "vrf_id=null",
		},
		{
			name: "refuses manual non-SSOT IP",
			candidates: []objects.IPAddress{{
				NetboxObject: objects.NetboxObject{ID: 202},
				Address:      "10.0.0.11/24",
			}},
			incoming: &objects.IPAddress{
				Address:            "10.0.0.11/24",
				AssignedObjectID:   501,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			},
			wantAdopt:  false,
			wantVRFArg: "vrf_id=null",
		},
		{
			name: "refuses mismatched VRF",
			candidates: []objects.IPAddress{{
				NetboxObject: objects.NetboxObject{ID: 203, Tags: ssotTags},
				Address:      "10.0.0.12/24",
				VRF:          vrfB,
			}},
			incoming: &objects.IPAddress{
				Address:            "10.0.0.12/24",
				VRF:                vrfA,
				AssignedObjectID:   501,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			},
			wantAdopt:  false,
			wantVRFArg: "vrf_id=10",
		},
		{
			name: "refuses cross-tenant IP",
			candidates: []objects.IPAddress{{
				NetboxObject: objects.NetboxObject{ID: 204, Tags: ssotTags},
				Address:      "10.0.0.13/24",
				VRF:          vrfA,
				Tenant:       tenantB,
			}},
			incoming: &objects.IPAddress{
				Address:            "10.0.0.13/24",
				VRF:                vrfA,
				Tenant:             tenantA,
				AssignedObjectID:   501,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			},
			wantAdopt:  false,
			wantVRFArg: "vrf_id=10",
		},
		{
			name: "adopts unassigned SSOT IP in matching VRF and tenant",
			candidates: []objects.IPAddress{{
				NetboxObject: objects.NetboxObject{ID: 205, Tags: ssotTags},
				Address:      "10.0.0.14/24",
				VRF:          vrfA,
				Tenant:       tenantA,
			}},
			incoming: &objects.IPAddress{
				Address:            "10.0.0.14/24",
				VRF:                vrfA,
				Tenant:             tenantA,
				AssignedObjectID:   501,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
			},
			wantAdopt:  true,
			wantVRFArg: "vrf_id=10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lastQuery string
			patchCount := 0
			nbi, ctx := newSecurityTestInventory(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodPost:
					w.WriteHeader(http.StatusBadRequest)
					_, _ = io.WriteString(w, `{"address":["Duplicate IP address found"]}`)
				case http.MethodGet:
					lastQuery = r.URL.RawQuery
					w.WriteHeader(http.StatusOK)
					writeSecTestJSON(t, w, map[string]interface{}{
						"count":   len(tt.candidates),
						"results": tt.candidates,
					})
				case http.MethodPatch:
					patchCount++
					patched := tt.candidates[0]
					patched.AssignedObjectID = tt.incoming.AssignedObjectID
					patched.AssignedObjectType = tt.incoming.AssignedObjectType
					w.WriteHeader(http.StatusOK)
					writeSecTestJSON(t, w, &patched)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			})

			for i := range tt.candidates {
				nbi.OrphanManager.AddItem(&tt.candidates[i])
			}

			got, err := nbi.AddIPAddress(ctx, tt.incoming)
			if !strings.Contains(lastQuery, tt.wantVRFArg) {
				t.Errorf("lookup query %q missing %q", lastQuery, tt.wantVRFArg)
			}
			if tt.wantAdopt {
				if err != nil {
					t.Fatalf("AddIPAddress() unexpected error = %v", err)
				}
				if got == nil || got.ID != tt.candidates[0].ID || patchCount != 1 {
					t.Errorf("got=%+v patchCount=%d, want adopted ID %d with 1 PATCH",
						got, patchCount, tt.candidates[0].ID)
				}
				if _, stillOrphan := nbi.OrphanManager.Items[constants.IPAddressesAPIPath][tt.candidates[0].ID]; stillOrphan {
					t.Errorf("adopted IP %d was not removed from OrphanManager", tt.candidates[0].ID)
				}
				if nbi.IsIncomplete() {
					t.Errorf("inventory unexpectedly marked incomplete on successful adoption")
				}
				return
			}
			if err == nil {
				t.Fatalf("AddIPAddress() succeeded, want error")
			}
			if patchCount != 0 {
				t.Errorf("patchCount = %d, want 0 when refusing adoption", patchCount)
			}
			if !nbi.IsIncomplete() {
				t.Errorf("inventory should be marked incomplete on AddIPAddress write failure")
			}
		})
	}
}

func TestDeleteOrphansRefusedWhenIncomplete(t *testing.T) {
	mutatingCalls := 0
	nbi, ctx := newSecurityTestInventory(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete || r.Method == http.MethodPatch {
			mutatingCalls++
		}
		w.WriteHeader(http.StatusInternalServerError)
	})
	nbi.NetboxConfig.RemoveOrphans = true
	nbi.OrphanManager.AddItem(&objects.VM{
		NetboxObject: objects.NetboxObject{
			ID:   88,
			Tags: []*objects.Tag{{ID: 1, Name: constants.SsotTagName, Slug: constants.SsotTagName}},
		},
		Name: "orphan-vm",
	})
	nbi.MarkIncomplete(ctx, "source sync failed")

	if err := nbi.DeleteOrphans(true); err == nil {
		t.Fatalf("DeleteOrphans() = nil, want error when inventory is incomplete")
	}
	if mutatingCalls != 0 {
		t.Errorf("mutatingCalls = %d, want 0 when inventory is incomplete", mutatingCalls)
	}
}
