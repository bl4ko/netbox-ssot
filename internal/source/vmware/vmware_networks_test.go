package vmware

import (
	"context"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
)

const testVlanGroupID = 1

func newTestNetworkSource(t *testing.T, vlanFilter string) (*VmwareSource, *inventory.NetboxInventory) {
	t.Helper()
	mockServer := service.CreateMockServer()
	t.Cleanup(mockServer.Close)
	service.MockNetboxClient.BaseURL = mockServer.URL
	testLogger, err := logger.New("", logger.ERROR)
	if err != nil {
		t.Fatalf("create logger: %v", err)
	}
	return &VmwareSource{
		Config: common.Config{
			Logger:        testLogger,
			Ctx:           context.WithValue(context.Background(), constants.CtxSourceKey, "test"),
			SourceConfig:  &parser.SourceConfig{Name: "test", VlanFilter: vlanFilter},
			SourceNameTag: &objects.Tag{Name: "test"},
			SourceTypeTag: &objects.Tag{Name: "vmware"},
		},
	}, inventory.MockInventory
}

func TestSyncNetworksVlanFilter(t *testing.T) {
	const keptVID, filteredVID = 3501, 3502
	vc, nbi := newTestNetworkSource(t, `^dvs\.VCDVS`)
	vc.Networks.DistributedVirtualPortgroups = map[string]*DistributedPortgroupData{
		"dvportgroup-1": {Name: "Blue Team", VlanIDs: []int{keptVID}},
		"dvportgroup-2": {Name: "dvs.VCDVS[CSP] Blue Team Core Vlan-6126dd84", VlanIDs: []int{filteredVID}},
	}

	if err := vc.syncNetworks(nbi); err != nil {
		t.Fatalf("syncNetworks() error = %v", err)
	}
	if _, ok := nbi.GetVlan(testVlanGroupID, keptVID); !ok {
		t.Errorf("vlan %d was not synced", keptVID)
	}
	if _, ok := nbi.GetVlan(testVlanGroupID, filteredVID); ok {
		t.Errorf("vlan %d was synced despite vlanFilter", filteredVID)
	}
}

func TestCollectHostPhysicalNicVlansVlanFilter(t *testing.T) {
	const keptVID, filteredVID = 3503, 3504
	vc, nbi := newTestNetworkSource(t, `^dvs\.VCDVS`)
	vc.Networks.HostPortgroups = map[string]map[string]*HostPortgroupData{
		"host1": {
			"Blue Team":           {vlanID: keptVID, nics: []string{"vmnic0"}},
			"dvs.VCDVS Core Vlan": {vlanID: filteredVID, nics: []string{"vmnic0"}},
		},
	}

	vlans, err := vc.collectHostPhysicalNicVlans(nbi, "host1", "vmnic0")
	if err != nil {
		t.Fatalf("collectHostPhysicalNicVlans() error = %v", err)
	}
	if vlans[keptVID] == nil || vlans[filteredVID] != nil {
		t.Errorf("vlans = %v, want only vlan %d", vlans, keptVID)
	}
}
