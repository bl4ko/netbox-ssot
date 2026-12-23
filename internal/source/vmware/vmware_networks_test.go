package vmware

import (
	"context"
	"reflect"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/simulator"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/types"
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

func addTestPortgroup(
	ctx context.Context,
	t *testing.T,
	dvs *object.DistributedVirtualSwitch,
	name string,
	vlan types.BaseVmwareDistributedVirtualSwitchVlanSpec,
) {
	t.Helper()
	task, err := dvs.AddPortgroup(ctx, []types.DVPortgroupConfigSpec{{
		Name:              name,
		Type:              string(types.DistributedVirtualPortgroupPortgroupTypeEarlyBinding),
		DefaultPortConfig: &types.VMwareDVSPortSetting{Vlan: vlan},
	}})
	if err != nil {
		t.Fatalf("add port group %s: %v", name, err)
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatalf("add port group %s: %v", name, err)
	}
}

func TestInitNetworksTrunkPortgroup(t *testing.T) {
	const accessVID = 150
	simulator.Test(func(ctx context.Context, c *vim25.Client) {
		network, err := find.NewFinder(c).Network(ctx, "DVS0")
		if err != nil {
			t.Fatalf("find dvs: %v", err)
		}
		dvs, ok := network.(*object.DistributedVirtualSwitch)
		if !ok {
			t.Fatalf("network is %T, want a distributed switch", network)
		}
		addTestPortgroup(ctx, t, dvs, "access", &types.VmwareDistributedVirtualSwitchVlanIdSpec{VlanId: accessVID})
		addTestPortgroup(ctx, t, dvs, "trunk", &types.VmwareDistributedVirtualSwitchTrunkVlanSpec{
			VlanId: []types.NumericRange{{Start: 10, End: 10}, {Start: 149, End: 151}},
		})
		containerView, err := view.NewManager(c).CreateContainerView(ctx, c.ServiceContent.RootFolder, nil, true)
		if err != nil {
			t.Fatalf("create container view: %v", err)
		}

		vc := &VmwareSource{}
		if err := vc.initNetworks(ctx, containerView); err != nil {
			t.Fatalf("initNetworks() error = %v", err)
		}

		var trunk *DistributedPortgroupData
		for _, dvpg := range vc.Networks.DistributedVirtualPortgroups {
			if dvpg.Name == "trunk" {
				trunk = dvpg
			}
		}
		if trunk == nil {
			t.Fatal("trunk port group not found")
		}
		if want := []int{10, 149, 150, 151}; !reflect.DeepEqual(trunk.VlanIDs, want) {
			t.Errorf("VlanIDs = %v, want %v", trunk.VlanIDs, want)
		}
		if want := []string{"10", "149-151"}; !reflect.DeepEqual(trunk.VlanIDRanges, want) {
			t.Errorf("VlanIDRanges = %v, want %v", trunk.VlanIDRanges, want)
		}
		if want := map[int]string{accessVID: "access"}; !reflect.DeepEqual(vc.Networks.Vid2Name, want) {
			t.Errorf("Vid2Name = %v, want %v", vc.Networks.Vid2Name, want)
		}
	})
}

func TestCollectVMInterfaceDataTrunkPortgroup(t *testing.T) {
	const globalVID, siteVID, otherSiteVID, unknownVID = 3601, 3602, 3603, 3604
	site := &objects.Site{NetboxObject: objects.NetboxObject{ID: 1}, Name: "site1"}
	otherSite := &objects.Site{NetboxObject: objects.NetboxObject{ID: 2}, Name: "site2"}
	vc, nbi := newTestNetworkSource(t, "")
	vlanGroup, err := vc.matchVlanGroup(nbi, "trunk")
	if err != nil {
		t.Fatalf("matchVlanGroup() error = %v", err)
	}
	for vid, vlanSite := range map[int]*objects.Site{globalVID: nil, siteVID: site, otherSiteVID: otherSite} {
		vlan, err := nbi.AddVlan(vc.Ctx, &objects.Vlan{Name: "vlan", Vid: vid, Group: vlanGroup})
		if err != nil {
			t.Fatalf("add vlan %d: %v", vid, err)
		}
		vlan.Site = vlanSite
	}
	vc.Networks.DistributedVirtualPortgroups = map[string]*DistributedPortgroupData{
		"dvportgroup-1": {
			Name:         "trunk",
			VlanIDs:      []int{globalVID, siteVID, otherSiteVID, unknownVID},
			VlanIDRanges: []string{"3601-3604"},
		},
	}
	card := &types.VirtualEthernetCard{
		VirtualDevice: types.VirtualDevice{
			Backing: &types.VirtualEthernetCardDistributedVirtualPortBackingInfo{
				Port: types.DistributedVirtualSwitchPortConnection{PortgroupKey: "dvportgroup-1"},
			},
			Connectable: &types.VirtualDeviceConnectInfo{},
			DeviceInfo:  &types.Description{Label: "Network adapter 1"},
		},
	}
	netboxVM := &objects.VM{Name: "vm1", Host: &objects.Device{Name: "host1"}, Site: site}

	_, _, iface, _, err := vc.collectVMInterfaceData( //nolint:dogsled
		nbi,
		netboxVM,
		mo.VirtualMachine{Guest: &types.GuestInfo{}},
		card,
	)
	if err != nil {
		t.Fatalf("collectVMInterfaceData() error = %v", err)
	}
	if iface.Mode != &objects.VMInterfaceModeTagged {
		t.Errorf("Mode = %v, want tagged", iface.Mode)
	}
	gotVIDs := make([]int, 0, len(iface.TaggedVlans))
	for _, vlan := range iface.TaggedVlans {
		gotVIDs = append(gotVIDs, vlan.Vid)
	}
	if want := []int{globalVID, siteVID}; !reflect.DeepEqual(gotVIDs, want) {
		t.Errorf("tagged VIDs = %v, want %v", gotVIDs, want)
	}
}
