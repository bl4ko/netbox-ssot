package inventory

import (
	"fmt"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

const hoursPerDay = 24

func (nbi *NetboxInventory) DeleteOrphans(hard bool) error {
	if nbi.IsIncomplete() {
		return fmt.Errorf("refusing to delete orphans: inventory sync was incomplete")
	}
	for i := 0; i < len(nbi.OrphanManager.OrphanObjectPriority); i++ {
		deleteTypeStr := "soft"
		if hard {
			deleteTypeStr = "hard"
		}
		objectAPIPath := nbi.OrphanManager.OrphanObjectPriority[i]
		id2orphanItem := nbi.OrphanManager.Items[objectAPIPath]
		if len(id2orphanItem) == 0 {
			continue
		}

		nbi.OrphanManager.Logger.Infof(
			nbi.Ctx,
			"Performing %s deletion of orphaned objects of type %s",
			deleteTypeStr,
			objectAPIPath,
		)
		nbi.OrphanManager.Logger.Debugf(
			nbi.Ctx,
			"IDs of objects to be %s deleted: %v",
			deleteTypeStr,
			id2orphanItem,
		)

		for _, orphanItem := range id2orphanItem {
			if hard {
				err := nbi.hardDelete(orphanItem)
				if err != nil {
					nbi.OrphanManager.Logger.Errorf(nbi.Ctx, "hard delete object: %s", err)
					continue
				}
			} else {
				err := nbi.softDelete(orphanItem)
				if err != nil {
					nbi.OrphanManager.Logger.Errorf(nbi.Ctx, "soft delete object: %s", err)
				}
			}
		}
	}

	return nil
}

func (nbi *NetboxInventory) hardDelete(orphanItem objects.OrphanItem) error {
	err := nbi.NetboxAPI.DeleteObject(nbi.Ctx, orphanItem)
	if err != nil {
		return fmt.Errorf("failed deleting %s object: %s", orphanItem, err)
	}
	return nil
}

func (nbi *NetboxInventory) softDelete(orphanItem objects.OrphanItem) error {
	todayDate := time.Now().Format(constants.CustomFieldOrphanLastSeenFormat)
	if !orphanItem.GetNetboxObject().HasTag(nbi.OrphanManager.Tag) ||
		orphanItem.GetNetboxObject().
			GetCustomField(constants.CustomFieldOrphanLastSeenName) ==
			nil {
		orphanItem.GetNetboxObject().AddTag(nbi.OrphanManager.Tag)
		orphanItem.GetNetboxObject().
			SetCustomField(constants.CustomFieldOrphanLastSeenName, todayDate)
		diffMap := utils.ExtractFieldsFromDiffMap(
			utils.StructToNetboxJSONMap(orphanItem.GetNetboxObject()),
			[]string{"tags", "custom_fields"},
		)
		if err := nbi.patchOrphanItem(orphanItem, diffMap); err != nil {
			return fmt.Errorf("failed updating %s object with orphan tag: %s", orphanItem, err)
		}
	} else {
		nbi.Logger.Debugf(nbi.Ctx, "%s is already marked as orphan", orphanItem)
		lastSeenRaw, ok := orphanItem.GetNetboxObject().GetCustomField(constants.CustomFieldOrphanLastSeenName).(string)
		if !ok {
			return fmt.Errorf("failed to get last seen date as string for %s", orphanItem)
		}
		lastSeen, err := time.Parse(
			constants.CustomFieldOrphanLastSeenFormat,
			lastSeenRaw,
		)
		if err != nil {
			return fmt.Errorf("failed parsing last seen date: %s", err)
		}
		if int((time.Since(lastSeen).Hours())/hoursPerDay) > nbi.NetboxConfig.RemoveOrphansAfterDays {
			err := nbi.hardDelete(orphanItem)
			if err != nil {
				return fmt.Errorf("failed deleting %s object: %s", orphanItem, err)
			}
		}
	}
	return nil
}

func (nbi *NetboxInventory) patchOrphanItem(
	orphanItem objects.OrphanItem,
	diffMap map[string]interface{},
) error {
	var err error
	switch orphanItem.(type) {
	case *objects.VlanGroup:
		_, err = service.Patch[objects.VlanGroup](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Prefix:
		_, err = service.Patch[objects.Prefix](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Vlan:
		_, err = service.Patch[objects.Vlan](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.IPAddress:
		_, err = service.Patch[objects.IPAddress](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.VirtualDeviceContext:
		_, err = service.Patch[objects.VirtualDeviceContext](
			nbi.OrphanManager.Ctx,
			nbi.NetboxAPI,
			orphanItem.GetID(),
			diffMap,
		)
	case *objects.Interface:
		_, err = service.Patch[objects.Interface](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.VMInterface:
		_, err = service.Patch[objects.VMInterface](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.VM:
		_, err = service.Patch[objects.VM](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Device:
		_, err = service.Patch[objects.Device](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.VirtualChassis:
		_, err = service.Patch[objects.VirtualChassis](
			nbi.OrphanManager.Ctx,
			nbi.NetboxAPI,
			orphanItem.GetID(),
			diffMap,
		)
	case *objects.Cable:
		_, err = service.Patch[objects.Cable](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Platform:
		_, err = service.Patch[objects.Platform](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.DeviceType:
		_, err = service.Patch[objects.DeviceType](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Manufacturer:
		_, err = service.Patch[objects.Manufacturer](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.DeviceRole:
		_, err = service.Patch[objects.DeviceRole](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.ClusterType:
		_, err = service.Patch[objects.ClusterType](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Cluster:
		_, err = service.Patch[objects.Cluster](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.ClusterGroup:
		_, err = service.Patch[objects.ClusterGroup](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.ContactAssignment:
		_, err = service.Patch[objects.ContactAssignment](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.Contact:
		_, err = service.Patch[objects.Contact](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.WirelessLAN:
		_, err = service.Patch[objects.WirelessLAN](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.WirelessLANGroup:
		_, err = service.Patch[objects.WirelessLANGroup](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.MACAddress:
		_, err = service.Patch[objects.MACAddress](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	case *objects.VirtualDisk:
		_, err = service.Patch[objects.VirtualDisk](nbi.OrphanManager.Ctx, nbi.NetboxAPI, orphanItem.GetID(), diffMap)
	default:
		return fmt.Errorf("unsupported type for orphan item%T", orphanItem)
	}
	return err
}
