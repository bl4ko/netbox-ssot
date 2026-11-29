package inventory

import (
	"context"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

type OrphanManager struct {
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
		5:  constants.InterfacesAPIPath,
		6:  constants.VMInterfacesAPIPath,
		7:  constants.VirtualDisksAPIPath,
		8:  constants.VirtualMachinesAPIPath,
		9:  constants.DevicesAPIPath,
		10: constants.PlatformsAPIPath,
		11: constants.DeviceTypesAPIPath,
		12: constants.ManufacturersAPIPath,
		13: constants.DeviceRolesAPIPath,
		14: constants.ClustersAPIPath,
		15: constants.ClusterTypesAPIPath,
		16: constants.ClusterGroupsAPIPath,
		17: constants.ContactAssignmentsAPIPath,
		18: constants.ContactsAPIPath,
		19: constants.WirelessLANsAPIPath,
		20: constants.WirelessLANGroupsAPIPath,
		21: constants.MACAddressesAPIPath,
		22: constants.VRFsAPIPath,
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
		if orphanManager.Items[orphanItem.GetAPIPath()] == nil {
			orphanManager.Items[orphanItem.GetAPIPath()] = map[int]objects.OrphanItem{}
		}
		orphanManager.Items[orphanItem.GetAPIPath()][netboxObject.ID] = orphanItem
	}
}

func (orphanManager *OrphanManager) RemoveItem(obj objects.OrphanItem) {
	delete(orphanManager.Items[obj.GetAPIPath()], obj.GetID())
}
