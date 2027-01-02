package inventory

import (
	"context"
	"sync"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

type OrphanManager struct {
	mu                   sync.Mutex
	Items                map[constants.APIPath]map[int]objects.OrphanItem
	OrphanObjectPriority map[int]constants.APIPath
	Tag                  *objects.Tag
	Logger               *logger.Logger
	Ctx                  context.Context
}

func NewOrphanManager(logger *logger.Logger) *OrphanManager {
	orphanObjectPriority := map[int]constants.APIPath{
		0:  constants.VlanGroupsAPIPath,
		1:  constants.PrefixesAPIPath,
		2:  constants.VlansAPIPath,
		3:  constants.IPAddressesAPIPath,
		4:  constants.VirtualDeviceContextsAPIPath,
		5:  constants.CablesAPIPath,
		6:  constants.InterfacesAPIPath,
		7:  constants.VMInterfacesAPIPath,
		8:  constants.VirtualDisksAPIPath,
		9:  constants.VirtualMachinesAPIPath,
		10: constants.DevicesAPIPath,
		11: constants.VirtualChassisAPIPath,
		12: constants.PlatformsAPIPath,
		13: constants.DeviceTypesAPIPath,
		14: constants.ManufacturersAPIPath,
		15: constants.DeviceRolesAPIPath,
		16: constants.ClustersAPIPath,
		17: constants.ClusterTypesAPIPath,
		18: constants.ClusterGroupsAPIPath,
		19: constants.ContactAssignmentsAPIPath,
		20: constants.ContactsAPIPath,
		21: constants.WirelessLANsAPIPath,
		22: constants.WirelessLANGroupsAPIPath,
		23: constants.MACAddressesAPIPath,
		24: constants.VRFsAPIPath,
	}
	orphanCtx := context.WithValue(context.Background(), constants.CtxSourceKey, "orphanManager")

	return &OrphanManager{
		Items:                map[constants.APIPath]map[int]objects.OrphanItem{},
		OrphanObjectPriority: orphanObjectPriority,
		Logger:               logger,
		Ctx:                  orphanCtx,
	}
}

func (orphanManager *OrphanManager) AddItem(orphanItem objects.OrphanItem) {
	netboxObject := orphanItem.GetNetboxObject()
	if netboxObject.HasTagByName(constants.SsotTagName) {
		orphanManager.mu.Lock()
		defer orphanManager.mu.Unlock()
		if orphanManager.Items[orphanItem.GetAPIPath()] == nil {
			orphanManager.Items[orphanItem.GetAPIPath()] = map[int]objects.OrphanItem{}
		}
		orphanManager.Items[orphanItem.GetAPIPath()][netboxObject.ID] = orphanItem
	}
}

func (orphanManager *OrphanManager) RemoveItem(obj objects.OrphanItem) {
	orphanManager.mu.Lock()
	defer orphanManager.mu.Unlock()
	delete(orphanManager.Items[obj.GetAPIPath()], obj.GetID())
}
