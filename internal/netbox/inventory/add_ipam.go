package inventory

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddVlanGroup(
	ctx context.Context,
	newVlanGroup *objects.VlanGroup,
) (*objects.VlanGroup, error) {
	newVlanGroup.AddTag(nbi.SsotTag)
	newVlanGroup.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.vlanGroupsLock.Lock()
	defer nbi.vlanGroupsLock.Unlock()
	if _, ok := nbi.vlanGroupsIndexByName[newVlanGroup.Name]; ok {
		oldVlanGroup := nbi.vlanGroupsIndexByName[newVlanGroup.Name]
		if !nbi.isSSOTManaged(&oldVlanGroup.NetboxObject) {
			return oldVlanGroup, nil
		}
		nbi.OrphanManager.RemoveItem(oldVlanGroup)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVlanGroup,
			oldVlanGroup,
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
				"VlanGroup %s already exists in Netbox but is out of date. Patching it...",
				newVlanGroup.Name,
			)
			patchedVlanGroup, err := service.Patch[objects.VlanGroup](
				ctx,
				nbi.NetboxAPI,
				oldVlanGroup.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.vlanGroupsIndexByName[newVlanGroup.Name] = patchedVlanGroup
		} else {
			nbi.Logger.Debugf(ctx, "VlanGroup %s already exists in Netbox and is up to date...", newVlanGroup.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VlanGroup %s does not exist in Netbox. Creating it...", newVlanGroup.Name)
		newVlan, err := service.Create(ctx, nbi.NetboxAPI, newVlanGroup)
		if err != nil {
			return nil, err
		}
		nbi.vlanGroupsIndexByName[newVlan.Name] = newVlan
	}
	return nbi.vlanGroupsIndexByName[newVlanGroup.Name], nil
}

func (nbi *NetboxInventory) AddVlan(
	ctx context.Context,
	newVlan *objects.Vlan,
) (*objects.Vlan, error) {
	newVlan.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVlan.NetboxObject); err != nil {
		return nil, err
	}
	newVlan.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.vlansLock.Lock()
	defer nbi.vlansLock.Unlock()
	if _, ok := nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID][newVlan.Vid]; ok {
		oldVlan := nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID][newVlan.Vid]
		if !nbi.isSSOTManaged(&oldVlan.NetboxObject) {
			return oldVlan, nil
		}
		nbi.OrphanManager.RemoveItem(oldVlan)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVlan,
			oldVlan,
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
				"Vlan %s already exists in Netbox but is out of date. Patching it...",
				newVlan.Name,
			)
			patchedVlan, err := service.Patch[objects.Vlan](ctx, nbi.NetboxAPI, oldVlan.ID, diffMap)
			if err != nil {
				return nil, err
			}
			nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID][newVlan.Vid] = patchedVlan
		} else {
			nbi.Logger.Debugf(ctx, "Vlan %s already exists in Netbox and is up to date...", newVlan.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Vlan %s does not exist in Netbox. Creating it...", newVlan.Name)
		newVlan, err := service.Create(ctx, nbi.NetboxAPI, newVlan)
		if err != nil {
			return nil, err
		}
		if nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID] == nil {
			nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID] = make(map[int]*objects.Vlan)
		}
		nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID][newVlan.Vid] = newVlan
	}
	return nbi.vlansIndexByVlanGroupIDAndVID[newVlan.Group.ID][newVlan.Vid], nil
}

func (nbi *NetboxInventory) AddIPAddress(
	ctx context.Context,
	newIPAddress *objects.IPAddress,
) (*objects.IPAddress, error) {
	newIPAddress.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newIPAddress.NetboxObject); err != nil {
		return nil, err
	}
	newIPAddress.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)

	objType, objName, ifaceName := nbi.getIndexValuesForIPAddress(newIPAddress)
	indexKey := ipAddressIndexKey(newIPAddress)

	nbi.ipAddressesLock.Lock()
	defer nbi.ipAddressesLock.Unlock()
	nbi.ensureIPAddressIndexExistsLocked(objType, objName, ifaceName)

	if _, ok := nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey]; !ok && newIPAddress.VRF == nil {
		if foundKey, foundIP := findIPAddressAcrossVRFs(
			nbi.ipAddressesIndex[objType][objName][ifaceName], newIPAddress.Address,
		); foundIP != nil {
			indexKey = foundKey
			newIPAddress.VRF = foundIP.VRF
		}
	}

	if _, ok := nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey]; !ok {
		if foundKey, foundIP := findIPAddressByHostAcrossVRFs(
			nbi.ipAddressesIndex[objType][objName][ifaceName], newIPAddress.Address,
		); foundIP != nil {
			if newIPAddress.VRF == nil {
				newIPAddress.VRF = foundIP.VRF
			}
			indexKey = foundKey
		}
	}

	if _, ok := nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey]; ok {
		oldIPAddress := nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey]
		if !nbi.isSSOTManaged(&oldIPAddress.NetboxObject) {
			return oldIPAddress, nil
		}
		nbi.OrphanManager.RemoveItem(oldIPAddress)
		diffMap, err := utils.JSONDiffMapExceptID(
			newIPAddress,
			oldIPAddress,
			false,
			nbi.SourcePriority,
			nbi.StaleTagRemovalSourceTags,
		)
		if err != nil {
			nbi.MarkIncomplete(ctx, fmt.Sprintf("diff ip address %s: %v", newIPAddress.Address, err))
			return nil, err
		}
		if len(diffMap) > 0 {
			nbi.Logger.Debugf(
				ctx,
				"IP address %s already exists in Netbox but is out of date. Patching it...",
				newIPAddress.Address,
			)
			patchedIPAddress, err := service.Patch[objects.IPAddress](
				ctx,
				nbi.NetboxAPI,
				oldIPAddress.ID,
				diffMap,
			)
			if err != nil {
				nbi.MarkIncomplete(ctx, fmt.Sprintf("patch ip address %s: %v", newIPAddress.Address, err))
				return nil, err
			}
			nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey] = patchedIPAddress
			return patchedIPAddress, nil
		}
		nbi.Logger.Debugf(
			ctx,
			"IP address %s already exists in Netbox and is up to date...",
			newIPAddress.Address,
		)
	} else {
		nbi.Logger.Debugf(ctx, "IP address %s does not exist in Netbox. Creating it...", newIPAddress.Address)
		createdIPAddress, err := service.Create(ctx, nbi.NetboxAPI, newIPAddress)
		if err != nil {
			if !strings.Contains(err.Error(), "Duplicate") {
				nbi.MarkIncomplete(ctx, fmt.Sprintf("create ip address %s: %v", newIPAddress.Address, err))
				return nil, err
			}
			adoptedIP, adoptErr := nbi.adoptDuplicateIPAddress(ctx, newIPAddress, err)
			if adoptErr != nil {
				nbi.MarkIncomplete(ctx, fmt.Sprintf("duplicate ip address %s: %v", newIPAddress.Address, adoptErr))
				return nil, adoptErr
			}
			nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey] = adoptedIP
			return adoptedIP, nil
		}
		nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey] = createdIPAddress
		return createdIPAddress, nil
	}
	return nbi.ipAddressesIndex[objType][objName][ifaceName][indexKey], nil
}

func sameVRF(a, b *objects.VRF) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return a.ID == b.ID
}

func compatibleTenant(existing, incoming *objects.Tenant) bool {
	if existing == nil {
		return true
	}
	if incoming == nil {
		return false
	}
	return existing.ID == incoming.ID
}

func (nbi *NetboxInventory) adoptDuplicateIPAddress(
	ctx context.Context,
	newIPAddress *objects.IPAddress,
	createErr error,
) (*objects.IPAddress, error) {
	vrfFilter := "&vrf_id=null"
	if newIPAddress.VRF != nil {
		vrfFilter = fmt.Sprintf("&vrf_id=%d", newIPAddress.VRF.ID)
	}
	existingIPs, getErr := service.GetAll[objects.IPAddress](
		ctx,
		nbi.NetboxAPI,
		fmt.Sprintf("&address=%s%s", url.QueryEscape(newIPAddress.Address), vrfFilter),
	)
	if getErr == nil && len(existingIPs) == 0 {
		existingIPs, getErr = service.GetAll[objects.IPAddress](
			ctx,
			nbi.NetboxAPI,
			fmt.Sprintf("&address=%s%s", url.QueryEscape(utils.GetIPAddressWithoutMask(newIPAddress.Address)), vrfFilter),
		)
	}
	if getErr != nil || len(existingIPs) == 0 {
		return nil, createErr
	}
	var chosenIP *objects.IPAddress
	for i := range existingIPs {
		candidate := &existingIPs[i]
		if candidate.AssignedObjectID != 0 || candidate.AssignedObjectType != "" {
			continue
		}
		if !sameVRF(candidate.VRF, newIPAddress.VRF) {
			continue
		}
		if !compatibleTenant(candidate.Tenant, newIPAddress.Tenant) {
			continue
		}
		if !nbi.isSSOTManaged(&candidate.NetboxObject) {
			continue
		}
		chosenIP = candidate
		break
	}
	if chosenIP == nil {
		return nil, createErr
	}
	nbi.OrphanManager.RemoveItem(chosenIP)
	diffMap, diffErr := utils.JSONDiffMapExceptID(
		newIPAddress,
		chosenIP,
		false,
		nbi.SourcePriority,
		nbi.StaleTagRemovalSourceTags,
	)
	if diffErr != nil {
		return nil, diffErr
	}
	if len(diffMap) == 0 {
		return chosenIP, nil
	}
	patchedIP, patchErr := service.Patch[objects.IPAddress](ctx, nbi.NetboxAPI, chosenIP.ID, diffMap)
	if patchErr != nil {
		return nil, createErr
	}
	return patchedIP, nil
}

func (nbi *NetboxInventory) AddPrefix(
	ctx context.Context,
	newPrefix *objects.Prefix,
) (*objects.Prefix, error) {
	newPrefix.AddTag(nbi.SsotTag)
	newPrefix.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if err := addSourceNameCustomField(ctx, &newPrefix.NetboxObject); err != nil {
		return nil, err
	}

	vrfID := 0
	if newPrefix.VRF != nil {
		vrfID = newPrefix.VRF.ID
	}

	nbi.prefixesLock.Lock()
	defer nbi.prefixesLock.Unlock()

	if nbi.prefixesIndexByPrefix[newPrefix.Prefix] == nil {
		nbi.prefixesIndexByPrefix[newPrefix.Prefix] = make(map[int]*objects.Prefix)
	}

	if _, ok := nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID]; !ok && newPrefix.VRF == nil {
		if foundVrfID, foundPrefix := findPrefixAcrossVRFs(
			nbi.prefixesIndexByPrefix[newPrefix.Prefix],
		); foundPrefix != nil {
			vrfID = foundVrfID
			newPrefix.VRF = foundPrefix.VRF
		}
	}

	if _, ok := nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID]; ok {
		oldPrefix := nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID]
		if !nbi.isSSOTManaged(&oldPrefix.NetboxObject) {
			return oldPrefix, nil
		}
		nbi.OrphanManager.RemoveItem(oldPrefix)
		diffMap, err := utils.JSONDiffMapExceptID(
			newPrefix,
			oldPrefix,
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
				"Prefix %s already exists in Netbox but is out of date. Patching it...",
				newPrefix.Prefix,
			)
			patchedPrefix, err := service.Patch[objects.Prefix](
				ctx,
				nbi.NetboxAPI,
				oldPrefix.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID] = patchedPrefix
		} else {
			nbi.Logger.Debugf(ctx, "Prefix %s already exists in Netbox and is up to date...", newPrefix.Prefix)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Prefix %s does not exist in Netbox. Creating it...", newPrefix.Prefix)
		newPrefix, err := service.Create(ctx, nbi.NetboxAPI, newPrefix)
		if err != nil {
			return nil, err
		}
		nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID] = newPrefix
		return newPrefix, nil
	}
	return nbi.prefixesIndexByPrefix[newPrefix.Prefix][vrfID], nil
}

type retainedPrefixKey struct {
	prefix string
	vrfID  int
}

func (nbi *NetboxInventory) RetainInterfaceIPs(
	device *objects.Device,
	iface *objects.Interface,
	ips []string,
) {
	if device == nil || iface == nil || len(ips) == 0 {
		return
	}

	var prefixesToRetain []retainedPrefixKey

	nbi.ipAddressesLock.Lock()
	ifaceIPs := nbi.ipAddressesIndex[constants.ContentTypeDcimDevice][iface.Name][device.Name]
	for _, ipStr := range ips {
		if ifaceIPs == nil {
			break
		}
		_, foundIP := findIPAddressAcrossVRFs(ifaceIPs, ipStr)
		if foundIP == nil {
			_, foundIP = findIPAddressByHostAcrossVRFs(ifaceIPs, ipStr)
		}
		if foundIP == nil {
			continue
		}
		nbi.OrphanManager.RemoveItem(foundIP)
		prefix, _, err := utils.GetPrefixAndMaskFromIPAddress(foundIP.Address)
		if err == nil && !utils.IsHostPrefix(prefix) {
			vrfID := 0
			if foundIP.VRF != nil {
				vrfID = foundIP.VRF.ID
			}
			prefixesToRetain = append(prefixesToRetain, retainedPrefixKey{prefix: prefix, vrfID: vrfID})
		}
	}
	nbi.ipAddressesLock.Unlock()

	if len(prefixesToRetain) == 0 {
		return
	}

	nbi.prefixesLock.Lock()
	defer nbi.prefixesLock.Unlock()
	for _, key := range prefixesToRetain {
		vrfMap := nbi.prefixesIndexByPrefix[key.prefix]
		if vrfMap == nil {
			continue
		}
		if existing, ok := vrfMap[key.vrfID]; ok {
			nbi.OrphanManager.RemoveItem(existing)
		} else if key.vrfID == 0 {
			if _, existing := findPrefixAcrossVRFs(vrfMap); existing != nil {
				nbi.OrphanManager.RemoveItem(existing)
			}
		}
	}
}
