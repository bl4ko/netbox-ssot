package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

func TestLoadExtraCertErrorDoesNotLeakFileContents(t *testing.T) {
	dir := t.TempDir()
	secretPath := filepath.Join(dir, "not-a-cert.txt")
	secretBody := "SUPER_SECRET_RAW_FILE_BODY_12345"
	if err := os.WriteFile(secretPath, []byte(secretBody), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	_, err := LoadExtraCert(secretPath)
	if err == nil {
		t.Fatalf("expected error for invalid PEM")
	}
	if strings.Contains(err.Error(), secretBody) {
		t.Fatalf("LoadExtraCert error leaked file contents: %v", err)
	}
	if !strings.Contains(err.Error(), secretPath) {
		t.Fatalf("LoadExtraCert error missing path %q: %v", secretPath, err)
	}
}

func TestJSONDiffMapRespectsPriorityForChoiceForeignKeyAndNilARP(t *testing.T) {
	priority := map[string]int{"high-src": 0, "low-src": 1}

	existing := &objects.IPAddress{
		NetboxObject: objects.NetboxObject{
			ID: 10,
			CustomFields: map[string]interface{}{
				constants.CustomFieldSourceName:   "high-src",
				constants.CustomFieldArpEntryName: nil,
			},
		},
		Address: "10.0.0.5/32",
		Status:  &objects.IPAddressStatusReserved,
		Tenant:  &objects.Tenant{NetboxObject: objects.NetboxObject{ID: 1}},
	}
	incoming := &objects.IPAddress{
		NetboxObject: objects.NetboxObject{
			CustomFields: map[string]interface{}{
				constants.CustomFieldSourceName:   "low-src",
				constants.CustomFieldArpEntryName: false,
			},
		},
		Address: "10.0.0.5/32",
		Status:  &objects.IPAddressStatusActive,
		Tenant:  &objects.Tenant{NetboxObject: objects.NetboxObject{ID: 2}},
	}

	diff, err := JSONDiffMapExceptID(incoming, existing, false, priority, nil)
	if err != nil {
		t.Fatalf("JSONDiffMapExceptID failed: %v", err)
	}
	if _, overwritten := diff["status"]; overwritten {
		t.Fatalf("lower-priority source overwrote choice status: %+v", diff)
	}
	if _, overwritten := diff["tenant"]; overwritten {
		t.Fatalf("lower-priority source overwrote foreign-key tenant: %+v", diff)
	}
}
