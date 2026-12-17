package inventory

import (
	"context"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddWirelessLAN(
	ctx context.Context,
	newWirelessLan *objects.WirelessLAN,
) (*objects.WirelessLAN, error) {
	newWirelessLan.AddTag(nbi.SsotTag)
	newWirelessLan.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.wirelessLANsLock.Lock()
	defer nbi.wirelessLANsLock.Unlock()
	if _, ok := nbi.wirelessLANsIndexBySSID[newWirelessLan.SSID]; ok {
		oldWirelessLan := nbi.wirelessLANsIndexBySSID[newWirelessLan.SSID]
		if !nbi.isSSOTManaged(&oldWirelessLan.NetboxObject) {
			return oldWirelessLan, nil
		}
		nbi.OrphanManager.RemoveItem(oldWirelessLan)
		diffMap, err := utils.JSONDiffMapExceptID(
			newWirelessLan,
			oldWirelessLan,
			false,
			nbi.SourcePriority,
			nbi.StaleTagRemovalSourceTags,
		)
		if err != nil {
			return nil, err
		}
		if len(diffMap) > 0 {
			nbi.Logger.Debugf(
				ctx,
				"WirelessLAN %s already exists in Netbox but is out of date. Patching it...",
				newWirelessLan.SSID,
			)
			patchedWirelessLan, err := service.Patch[objects.WirelessLAN](
				ctx,
				nbi.NetboxAPI,
				oldWirelessLan.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.wirelessLANsIndexBySSID[newWirelessLan.SSID] = patchedWirelessLan
		} else {
			nbi.Logger.Debugf(ctx, "WirelessLAN %s already exists in Netbox and is up to date...", newWirelessLan.SSID)
		}
	} else {
		nbi.Logger.Debugf(ctx, "WirelessLAN %s does not exist in Netbox. Creating it...", newWirelessLan.SSID)
		newWirelessLan, err := service.Create(ctx, nbi.NetboxAPI, newWirelessLan)
		if err != nil {
			return nil, err
		}
		nbi.wirelessLANsIndexBySSID[newWirelessLan.SSID] = newWirelessLan
	}
	return nbi.wirelessLANsIndexBySSID[newWirelessLan.SSID], nil
}

func (nbi *NetboxInventory) AddWirelessLANGroup(
	ctx context.Context,
	newWirelessLANGroup *objects.WirelessLANGroup,
) (*objects.WirelessLANGroup, error) {
	newWirelessLANGroup.AddTag(nbi.SsotTag)
	newWirelessLANGroup.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.wirelessLANGroupsLock.Lock()
	defer nbi.wirelessLANGroupsLock.Unlock()
	if _, ok := nbi.wirelessLANGroupsIndexByName[newWirelessLANGroup.Name]; ok {
		oldWirelessLANGroup := nbi.wirelessLANGroupsIndexByName[newWirelessLANGroup.Name]
		if !nbi.isSSOTManaged(&oldWirelessLANGroup.NetboxObject) {
			return oldWirelessLANGroup, nil
		}
		nbi.OrphanManager.RemoveItem(oldWirelessLANGroup)
		diffMap, err := utils.JSONDiffMapExceptID(
			newWirelessLANGroup,
			oldWirelessLANGroup,
			false,
			nbi.SourcePriority,
			nbi.StaleTagRemovalSourceTags,
		)
		if err != nil {
			return nil, err
		}
		if len(diffMap) > 0 {
			nbi.Logger.Debugf(
				ctx,
				"WirelessLANGroup %s already exists in Netbox but is out of date. Patching it...",
				newWirelessLANGroup.Name,
			)
			patchedWirelessLANGroup, err := service.Patch[objects.WirelessLANGroup](
				ctx,
				nbi.NetboxAPI,
				oldWirelessLANGroup.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.wirelessLANGroupsIndexByName[newWirelessLANGroup.Name] = patchedWirelessLANGroup
		} else {
			nbi.Logger.Debugf(ctx, "WirelessLANGroup %s already exists in Netbox and is up to date...", newWirelessLANGroup.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "WirelessLANGroup %s does not exist in Netbox. Creating it...", newWirelessLANGroup.Name)
		newWirelessLANGroup, err := service.Create(ctx, nbi.NetboxAPI, newWirelessLANGroup)
		if err != nil {
			return nil, err
		}
		nbi.wirelessLANGroupsIndexByName[newWirelessLANGroup.Name] = newWirelessLANGroup
	}
	return nbi.wirelessLANGroupsIndexByName[newWirelessLANGroup.Name], nil
}
