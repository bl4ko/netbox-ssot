package utils

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

func intPtr(v int) *int {
	return &v
}

func TestNetboxJSONMarshal_PointerZeroAndCable(t *testing.T) {
	t.Run("device with vc_priority zero and nil omitted", func(t *testing.T) {
		dev := &objects.Device{
			Name:           "fw-1",
			VirtualChassis: &objects.VirtualChassis{NetboxObject: objects.NetboxObject{ID: 5}},
			VCPosition:     intPtr(1),
			VCPriority:     intPtr(0),
		}
		raw, err := NetboxJSONMarshal(dev)
		if err != nil {
			t.Fatalf("NetboxJSONMarshal() error = %v", err)
		}
		var got map[string]interface{}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got["vc_priority"] != float64(0) {
			t.Errorf("vc_priority = %#v, want 0", got["vc_priority"])
		}
		if got["vc_position"] != float64(1) {
			t.Errorf("vc_position = %#v, want 1", got["vc_position"])
		}
		if got["virtual_chassis"] != float64(5) {
			t.Errorf("virtual_chassis = %#v, want 5", got["virtual_chassis"])
		}
	})

	t.Run("standalone device omits VC fields", func(t *testing.T) {
		dev := &objects.Device{Name: "fw-standalone"}
		raw, err := NetboxJSONMarshal(dev)
		if err != nil {
			t.Fatalf("NetboxJSONMarshal() error = %v", err)
		}
		var got map[string]interface{}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		for _, field := range []string{"virtual_chassis", "vc_position", "vc_priority"} {
			if _, exists := got[field]; exists {
				t.Errorf("standalone device unexpectedly marshaled %s", field)
			}
		}
	})

	t.Run("cable terminations marshal as object_type and object_id", func(t *testing.T) {
		cable := &objects.Cable{
			Status: &objects.CableStatusConnected,
			Label:  "HA1",
			ATerminations: []objects.CableTermination{
				{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 10},
			},
			BTerminations: []objects.CableTermination{
				{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 20},
			},
		}
		raw, err := NetboxJSONMarshal(cable)
		if err != nil {
			t.Fatalf("NetboxJSONMarshal() error = %v", err)
		}
		var got map[string]interface{}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got["status"] != "connected" || got["label"] != "HA1" {
			t.Errorf("unexpected cable fields: %v", got)
		}
		aTerms, ok := got["a_terminations"].([]interface{})
		if !ok || len(aTerms) != 1 {
			t.Fatalf("unexpected a_terminations: %#v", got["a_terminations"])
		}
	})
}

func TestJSONDiffMapExceptID_VCPriorityZeroAndCableTerminations(t *testing.T) {
	tests := []struct {
		name        string
		newObj      interface{}
		existingObj interface{}
		wantDiff    map[string]interface{}
	}{
		{
			name: "vc_priority nil to zero produces diff",
			newObj: &objects.Device{
				Name:       "fw-1",
				VCPriority: intPtr(0),
			},
			existingObj: &objects.Device{
				Name: "fw-1",
			},
			wantDiff: map[string]interface{}{
				"vc_priority": 0,
			},
		},
		{
			name: "vc_priority non-zero to zero produces diff",
			newObj: &objects.Device{
				Name:       "fw-1",
				VCPriority: intPtr(0),
			},
			existingObj: &objects.Device{
				Name:       "fw-1",
				VCPriority: intPtr(100),
			},
			wantDiff: map[string]interface{}{
				"vc_priority": 0,
			},
		},
		{
			name: "vc_priority zero unchanged produces no diff",
			newObj: &objects.Device{
				Name:       "fw-1",
				VCPriority: intPtr(0),
			},
			existingObj: &objects.Device{
				Name:       "fw-1",
				VCPriority: intPtr(0),
			},
			wantDiff: map[string]interface{}{},
		},
		{
			name: "standalone device nil VC fields leave existing VC untouched",
			newObj: &objects.Device{
				Name: "fw-1",
			},
			existingObj: &objects.Device{
				Name:           "fw-1",
				VirtualChassis: &objects.VirtualChassis{NetboxObject: objects.NetboxObject{ID: 3}},
				VCPosition:     intPtr(1),
				VCPriority:     intPtr(100),
			},
			wantDiff: map[string]interface{}{},
		},
		{
			name: "cable terminations identical produces no diff",
			newObj: &objects.Cable{
				Label:  "HA1",
				Status: &objects.CableStatusConnected,
				ATerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 10},
				},
				BTerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 20},
				},
			},
			existingObj: &objects.Cable{
				Label:  "HA1",
				Status: &objects.CableStatusConnected,
				ATerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 10},
				},
				BTerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 20},
				},
			},
			wantDiff: map[string]interface{}{},
		},
		{
			name: "cable terminations changed produces diff",
			newObj: &objects.Cable{
				Label:  "HA1",
				Status: &objects.CableStatusConnected,
				ATerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 10},
				},
				BTerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 30},
				},
			},
			existingObj: &objects.Cable{
				Label:  "HA1",
				Status: &objects.CableStatusConnected,
				ATerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 10},
				},
				BTerminations: []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 20},
				},
			},
			wantDiff: map[string]interface{}{
				"b_terminations": []objects.CableTermination{
					{ObjectType: constants.ContentTypeDcimInterface, ObjectID: 30},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := JSONDiffMapExceptID(tt.newObj, tt.existingObj, false, nil, nil)
			if err != nil {
				t.Fatalf("JSONDiffMapExceptID() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.wantDiff) {
				t.Errorf("JSONDiffMapExceptID() = %#v, want %#v", got, tt.wantDiff)
			}
		})
	}
}

func TestHasPriorityOver(t *testing.T) {
	prio := map[string]int{"high": 0, "low": 1}
	highDev := &objects.Device{
		NetboxObject: objects.NetboxObject{
			CustomFields: map[string]interface{}{constants.CustomFieldSourceName: "high"},
		},
	}
	lowDev := &objects.Device{
		NetboxObject: objects.NetboxObject{
			CustomFields: map[string]interface{}{constants.CustomFieldSourceName: "low"},
		},
	}
	if !HasPriorityOver(highDev, lowDev, prio) {
		t.Error("expected high source to have priority over low source")
	}
	if HasPriorityOver(lowDev, highDev, prio) {
		t.Error("expected low source not to have priority over high source")
	}
	if !HasPriorityOver(nil, lowDev, prio) {
		t.Error("expected nil to default to true")
	}
}
