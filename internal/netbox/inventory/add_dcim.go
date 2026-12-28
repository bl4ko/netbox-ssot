package inventory

import (
	"context"
	"fmt"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddSite(
	ctx context.Context,
	newSite *objects.Site,
) (*objects.Site, error) {
	newSite.AddTag(nbi.SsotTag)
	nbi.sitesLock.Lock()
	defer nbi.sitesLock.Unlock()
	if _, ok := nbi.sitesIndexByName[newSite.Name]; ok {
		oldSite := nbi.sitesIndexByName[newSite.Name]
		if !nbi.isSSOTManaged(&oldSite.NetboxObject) {
			return oldSite, nil
		}
		if oldSite.Slug != "" {
			newSite.Slug = oldSite.Slug
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newSite,
			oldSite,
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
				"Site %s already exists in Netbox but is out of date. Patching it... ",
				newSite.Name,
			)
			patchedSite, err := service.Patch[objects.Site](ctx, nbi.NetboxAPI, oldSite.ID, diffMap)
			if err != nil {
				return nil, err
			}
			nbi.sitesIndexByName[newSite.Name] = patchedSite
		} else {
			nbi.Logger.Debugf(ctx, "Site %s already exists in Netbox and is up to date...", newSite.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Site %s does not exist in Netbox. Creating it...", newSite.Name)
		createdContact, err := service.Create(ctx, nbi.NetboxAPI, newSite)
		if err != nil {
			return nil, err
		}
		nbi.sitesIndexByName[newSite.Name] = createdContact
	}
	return nbi.sitesIndexByName[newSite.Name], nil
}

func (nbi *NetboxInventory) AddLocation(
	ctx context.Context,
	newLocation *objects.Location,
) (*objects.Location, error) {
	newLocation.AddTag(nbi.SsotTag)
	nbi.locationsLock.Lock()
	defer nbi.locationsLock.Unlock()
	if _, ok := nbi.locationsIndexByName[newLocation.Name]; ok {
		oldLocation := nbi.locationsIndexByName[newLocation.Name]
		if !nbi.isSSOTManaged(&oldLocation.NetboxObject) {
			return oldLocation, nil
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newLocation,
			oldLocation,
			false,
			nbi.SourcePriority,
			nbi.StaleTagRemovalSourceTags,
		)
		if err != nil {
			return nil, err
		}
		if len(diffMap) > 0 {
			nbi.Logger.Debugf(ctx, "Location %s already exists in Netbox but is out of date. Patching it...", newLocation.Name)
			patchedLocation, err := service.Patch[objects.Location](ctx, nbi.NetboxAPI, oldLocation.ID, diffMap)
			if err != nil {
				return nil, err
			}
			nbi.locationsIndexByName[newLocation.Name] = patchedLocation
		} else {
			nbi.Logger.Debugf(ctx, "Location %s already exists in Netbox and is up to date...", newLocation.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Location %s does not exist in Netbox. Creating it...", newLocation.Name)
		createdLocation, err := service.Create(ctx, nbi.NetboxAPI, newLocation)
		if err != nil {
			return nil, err
		}
		nbi.locationsIndexByName[newLocation.Name] = createdLocation
	}
	return nbi.locationsIndexByName[newLocation.Name], nil
}

func (nbi *NetboxInventory) AddSiteGroup(
	ctx context.Context,
	newSiteGroup *objects.SiteGroup,
) (*objects.SiteGroup, error) {
	newSiteGroup.AddTag(nbi.SsotTag)
	nbi.siteGroupsLock.Lock()
	defer nbi.siteGroupsLock.Unlock()
	if _, ok := nbi.siteGroupsIndexByName[newSiteGroup.Name]; ok {
		oldSiteGroup := nbi.siteGroupsIndexByName[newSiteGroup.Name]
		if !nbi.isSSOTManaged(&oldSiteGroup.NetboxObject) {
			return oldSiteGroup, nil
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newSiteGroup,
			oldSiteGroup,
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
				"SiteGroup %s already exists in Netbox but is out of date. Patching it...",
				newSiteGroup.Name,
			)
			patchedSiteGroup, err := service.Patch[objects.SiteGroup](
				ctx,
				nbi.NetboxAPI,
				oldSiteGroup.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.siteGroupsIndexByName[newSiteGroup.Name] = patchedSiteGroup
		} else {
			nbi.Logger.Debugf(ctx, "SiteGroup %s already exists in Netbox and is up to date...", newSiteGroup.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "SiteGroup %s does not exist in Netbox. Creating it...", newSiteGroup.Name)
		createdSiteGroup, err := service.Create(ctx, nbi.NetboxAPI, newSiteGroup)
		if err != nil {
			return nil, err
		}
		nbi.siteGroupsIndexByName[newSiteGroup.Name] = createdSiteGroup
	}
	return nbi.siteGroupsIndexByName[newSiteGroup.Name], nil
}

func (nbi *NetboxInventory) AddDeviceRole(
	ctx context.Context,
	newDeviceRole *objects.DeviceRole,
) (*objects.DeviceRole, error) {
	newDeviceRole.AddTag(nbi.SsotTag)
	newDeviceRole.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.deviceRolesLock.Lock()
	defer nbi.deviceRolesLock.Unlock()
	if _, ok := nbi.deviceRolesIndexByName[newDeviceRole.Name]; ok {
		oldDeviceRole := nbi.deviceRolesIndexByName[newDeviceRole.Name]
		if !nbi.isSSOTManaged(&oldDeviceRole.NetboxObject) {
			return oldDeviceRole, nil
		}
		nbi.OrphanManager.RemoveItem(oldDeviceRole)
		if oldDeviceRole.Slug != "" {
			newDeviceRole.Slug = oldDeviceRole.Slug
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newDeviceRole,
			oldDeviceRole,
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
				"Device role %s already exists in Netbox but is out of date. Patching it...",
				newDeviceRole.Name,
			)
			patchedDeviceRole, err := service.Patch[objects.DeviceRole](
				ctx,
				nbi.NetboxAPI,
				oldDeviceRole.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.deviceRolesIndexByName[newDeviceRole.Name] = patchedDeviceRole
		} else {
			nbi.Logger.Debugf(ctx, "Device role %s already exists in Netbox and is up to date...", newDeviceRole.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Device role %s does not exist in Netbox. Creating it...", newDeviceRole.Name)
		newDeviceRole, err := service.Create(ctx, nbi.NetboxAPI, newDeviceRole)
		if err != nil {
			return nil, err
		}
		nbi.deviceRolesIndexByName[newDeviceRole.Name] = newDeviceRole
	}
	return nbi.deviceRolesIndexByName[newDeviceRole.Name], nil
}

func (nbi *NetboxInventory) AddManufacturer(
	ctx context.Context,
	newManufacturer *objects.Manufacturer,
) (*objects.Manufacturer, error) {
	newManufacturer.AddTag(nbi.SsotTag)
	newManufacturer.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.manufacturersLock.Lock()
	defer nbi.manufacturersLock.Unlock()
	if _, ok := nbi.manufacturersIndexByName[newManufacturer.Name]; ok {
		oldManufacturer := nbi.manufacturersIndexByName[newManufacturer.Name]
		if !nbi.isSSOTManaged(&oldManufacturer.NetboxObject) {
			return oldManufacturer, nil
		}
		nbi.OrphanManager.RemoveItem(oldManufacturer)
		diffMap, err := utils.JSONDiffMapExceptID(
			newManufacturer,
			oldManufacturer,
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
				"Manufacturer %s already exists in Netbox but is out of date. Patching it...",
				newManufacturer.Name,
			)
			patchedManufacturer, err := service.Patch[objects.Manufacturer](
				ctx,
				nbi.NetboxAPI,
				oldManufacturer.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.manufacturersIndexByName[newManufacturer.Name] = patchedManufacturer
		} else {
			nbi.Logger.Debugf(ctx, "Manufacturer %s already exists in Netbox and is up to date...", newManufacturer.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Manufacturer %s does not exist in Netbox. Creating it...", newManufacturer.Name)
		newManufacturer, err := service.Create(ctx, nbi.NetboxAPI, newManufacturer)
		if err != nil {
			return nil, err
		}
		nbi.manufacturersIndexByName[newManufacturer.Name] = newManufacturer
	}
	return nbi.manufacturersIndexByName[newManufacturer.Name], nil
}

func (nbi *NetboxInventory) AddDeviceType(
	ctx context.Context,
	newDeviceType *objects.DeviceType,
) (*objects.DeviceType, error) {
	newDeviceType.AddTag(nbi.SsotTag)
	newDeviceType.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.deviceTypesLock.Lock()
	defer nbi.deviceTypesLock.Unlock()
	if _, ok := nbi.deviceTypesIndexByModel[newDeviceType.Model]; ok {
		oldDeviceType := nbi.deviceTypesIndexByModel[newDeviceType.Model]
		if !nbi.isSSOTManaged(&oldDeviceType.NetboxObject) {
			return oldDeviceType, nil
		}
		nbi.OrphanManager.RemoveItem(oldDeviceType)
		diffMap, err := utils.JSONDiffMapExceptID(
			newDeviceType,
			oldDeviceType,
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
				"Device type %s already exists in Netbox but is out of date. Patching it...",
				newDeviceType.Model,
			)
			patchedDeviceType, err := service.Patch[objects.DeviceType](
				ctx,
				nbi.NetboxAPI,
				oldDeviceType.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.deviceTypesIndexByModel[newDeviceType.Model] = patchedDeviceType
		} else {
			nbi.Logger.Debugf(ctx, "Device type %s already exists in Netbox and is up to date...", newDeviceType.Model)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Device type %s does not exist in Netbox. Creating it...", newDeviceType.Model)
		newDeviceType, err := service.Create(ctx, nbi.NetboxAPI, newDeviceType)
		if err != nil {
			return nil, err
		}
		nbi.deviceTypesIndexByModel[newDeviceType.Model] = newDeviceType
	}
	return nbi.deviceTypesIndexByModel[newDeviceType.Model], nil
}

func (nbi *NetboxInventory) AddPlatform(
	ctx context.Context,
	newPlatform *objects.Platform,
) (*objects.Platform, error) {
	newPlatform.AddTag(nbi.SsotTag)
	newPlatform.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.platformsLock.Lock()
	defer nbi.platformsLock.Unlock()
	if _, ok := nbi.platformsIndexByName[newPlatform.Name]; ok {
		oldPlatform := nbi.platformsIndexByName[newPlatform.Name]
		if !nbi.isSSOTManaged(&oldPlatform.NetboxObject) {
			return oldPlatform, nil
		}
		nbi.OrphanManager.RemoveItem(oldPlatform)
		diffMap, err := utils.JSONDiffMapExceptID(
			newPlatform,
			oldPlatform,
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
				"Platform %s already exists in Netbox but is out of date. Patching it...",
				newPlatform.Name,
			)
			patchedPlatform, err := service.Patch[objects.Platform](
				ctx,
				nbi.NetboxAPI,
				oldPlatform.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.platformsIndexByName[newPlatform.Name] = patchedPlatform
		} else {
			nbi.Logger.Debugf(ctx, "Platform %s already exists in Netbox and is up to date...", newPlatform.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Platform %s does not exist in Netbox. Creating it...", newPlatform.Name)
		newPlatform, err := service.Create(ctx, nbi.NetboxAPI, newPlatform)
		if err != nil {
			return nil, err
		}
		nbi.platformsIndexByName[newPlatform.Name] = newPlatform
	}
	return nbi.platformsIndexByName[newPlatform.Name], nil
}

func (nbi *NetboxInventory) AddDevice(
	ctx context.Context,
	newDevice *objects.Device,
) (*objects.Device, error) {
	newDevice.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newDevice.NetboxObject); err != nil {
		return nil, err
	}
	nbi.applyDeviceFieldLengthLimitations(newDevice)
	newDevice.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.devicesLock.Lock()
	defer nbi.devicesLock.Unlock()
	if newDevice.Site == nil {
		return nil, fmt.Errorf("device %s is not assigned to a site, but it should be", newDevice)
	}
	if _, ok := nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID]; ok {
		oldDevice := nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID]
		if !nbi.isSSOTManaged(&oldDevice.NetboxObject) {
			return oldDevice, nil
		}
		nbi.OrphanManager.RemoveItem(oldDevice)

		if newDevice.DeviceType != nil && oldDevice.DeviceType != nil &&
			newDevice.DeviceType.ID != oldDevice.DeviceType.ID &&
			oldDevice.HasTag(nbi.IgnoreDeviceTypeTag) {
			newDevice.DeviceType = oldDevice.DeviceType
			newDevice.AddTag(nbi.IgnoreDeviceTypeTag)
		}

		diffMap, err := utils.JSONDiffMapExceptID(
			newDevice,
			oldDevice,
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
				"Device %s already exists in Netbox but is out of date. Patching it...",
				newDevice.Name,
			)
			patchedDevice, err := service.Patch[objects.Device](
				ctx,
				nbi.NetboxAPI,
				oldDevice.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID] = patchedDevice
			nbi.devicesIndexByID[patchedDevice.ID] = patchedDevice
		} else {
			nbi.Logger.Debugf(ctx, "Device %s already exists in Netbox and is up to date...", newDevice.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Device %s does not exist in Netbox. Creating it...", newDevice.Name)
		newDevice, err := service.Create(ctx, nbi.NetboxAPI, newDevice)
		if err != nil {
			return nil, err
		}
		if nbi.devicesIndexByNameAndSiteID[newDevice.Name] == nil {
			nbi.devicesIndexByNameAndSiteID[newDevice.Name] = make(map[int]*objects.Device)
		}
		nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID] = newDevice
		nbi.devicesIndexByID[newDevice.ID] = newDevice
	}
	return nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID], nil
}

func (nbi *NetboxInventory) AddVirtualDeviceContext(
	ctx context.Context,
	newVDC *objects.VirtualDeviceContext,
) (*objects.VirtualDeviceContext, error) {
	newVDC.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVDC.NetboxObject); err != nil {
		return nil, err
	}
	newVDC.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.virtualDeviceContextsLock.Lock()
	defer nbi.virtualDeviceContextsLock.Unlock()
	if newVDC.Device == nil {
		return nil, fmt.Errorf(
			"VirtualDeviceContext %s is not assigned to a device, but it should be",
			newVDC,
		)
	}
	if _, ok := nbi.virtualDeviceContextsIndex[newVDC.Name][newVDC.Device.ID]; ok {
		oldVDC := nbi.virtualDeviceContextsIndex[newVDC.Name][newVDC.Device.ID]
		if !nbi.isSSOTManaged(&oldVDC.NetboxObject) {
			return oldVDC, nil
		}
		nbi.OrphanManager.RemoveItem(oldVDC)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVDC,
			oldVDC,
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
				"VirtualDeviceContext %s already exists in Netbox but is out of date. Patching it...",
				newVDC.Name,
			)
			patchedVDC, err := service.Patch[objects.VirtualDeviceContext](
				ctx,
				nbi.NetboxAPI,
				oldVDC.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.virtualDeviceContextsIndex[newVDC.Name][newVDC.Device.ID] = patchedVDC
		} else {
			nbi.Logger.Debugf(ctx, "VirtualDeviceContext %s already exists in Netbox and is up to date...", newVDC.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VirtualDeviceContext %s does not exist in Netbox. Creating it...", newVDC.Name)
		newDevice, err := service.Create(ctx, nbi.NetboxAPI, newVDC)
		if err != nil {
			return nil, err
		}
		if nbi.virtualDeviceContextsIndex[newDevice.Name] == nil {
			nbi.virtualDeviceContextsIndex[newDevice.Name] = make(map[int]*objects.VirtualDeviceContext)
		}
		nbi.virtualDeviceContextsIndex[newDevice.Name][newDevice.Device.ID] = newDevice
	}
	return nbi.virtualDeviceContextsIndex[newVDC.Name][newVDC.Device.ID], nil
}

type InterfaceSyncOptions struct {
	ClearLAG bool
}

func (nbi *NetboxInventory) AddInterface(
	ctx context.Context,
	newInterface *objects.Interface,
	opts ...InterfaceSyncOptions,
) (*objects.Interface, error) {
	clearLAG := false
	for _, opt := range opts {
		if opt.ClearLAG {
			clearLAG = true
		}
	}
	newInterface.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newInterface.NetboxObject); err != nil {
		return nil, err
	}
	newInterface.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if len(newInterface.Name) > constants.MaxInterfaceNameLength {
		newInterface.Name = newInterface.Name[:constants.MaxInterfaceNameLength]
	}
	nbi.interfacesLock.Lock()
	defer nbi.interfacesLock.Unlock()
	if _, ok := nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID][newInterface.Name]; ok {
		oldInterface := nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID][newInterface.Name]
		if !nbi.isSSOTManaged(&oldInterface.NetboxObject) {
			return oldInterface, nil
		}
		nbi.OrphanManager.RemoveItem(oldInterface)
		diffMap, err := utils.JSONDiffMapExceptID(
			newInterface,
			oldInterface,
			false,
			nbi.SourcePriority,
			nbi.StaleTagRemovalSourceTags,
		)
		if err != nil {
			return nil, err
		}
		if clearLAG && newInterface.LAG == nil && oldInterface.LAG != nil &&
			utils.HasPriorityOver(newInterface, oldInterface, nbi.SourcePriority) {
			diffMap["lag"] = nil
		}
		if len(diffMap) > 0 {
			nbi.Logger.Debugf(
				ctx,
				"Interface %s/%s already exists in Netbox but is out of date. Patching it...",
				newInterface.Device.Name,
				newInterface.Name,
			)
			patchedInterface, err := service.Patch[objects.Interface](
				ctx,
				nbi.NetboxAPI,
				oldInterface.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID][newInterface.Name] = patchedInterface
			nbi.interfacesIndexByID[patchedInterface.ID] = patchedInterface
		} else {
			nbi.Logger.Debugf(
				ctx,
				"Interface %s/%s already exists in Netbox and is up to date...",
				newInterface.Device.Name, newInterface.Name,
			)
		}
	} else {
		nbi.Logger.Debugf(
			ctx,
			"Interface %s/%s does not exist in Netbox. Creating it...",
			newInterface.Device.Name, newInterface.Name,
		)
		newInterface, err := service.Create(ctx, nbi.NetboxAPI, newInterface)
		if err != nil {
			return nil, err
		}
		if nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID] == nil {
			nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID] = make(map[string]*objects.Interface)
		}
		nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID][newInterface.Name] = newInterface
		nbi.interfacesIndexByID[newInterface.ID] = newInterface
		return newInterface, nil
	}
	return nbi.interfacesIndexByDeviceIDAndName[newInterface.Device.ID][newInterface.Name], nil
}

func (nbi *NetboxInventory) AddMACAddress(
	ctx context.Context,
	newMACAddress *objects.MACAddress,
) (*objects.MACAddress, error) {
	newMACAddress.AddTag(nbi.SsotTag)
	newMACAddress.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)

	objType, objName, ifaceName, err := nbi.getIndexValuesForMACAddress(newMACAddress)
	if err != nil {
		return nil, fmt.Errorf("get index values for mac address %+v: %s", newMACAddress, err)
	}

	nbi.verifyMACAddressIndexExists(objType, objName, ifaceName)

	newMACAddress.MAC = strings.ToUpper(newMACAddress.MAC)

	nbi.macAddressesLock.Lock()
	defer nbi.macAddressesLock.Unlock()
	if _, ok := nbi.macAddressesIndex[objType][objName][ifaceName][newMACAddress.MAC]; ok {
		oldMACAddress := nbi.macAddressesIndex[objType][objName][ifaceName][newMACAddress.MAC]
		if !nbi.isSSOTManaged(&oldMACAddress.NetboxObject) {
			return oldMACAddress, nil
		}
		nbi.OrphanManager.RemoveItem(oldMACAddress)

		diffMap, err := utils.JSONDiffMapExceptID(
			newMACAddress,
			oldMACAddress,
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
				"MAC address %s already exists in Netbox but is out of date. Patching it...",
				newMACAddress.MAC,
			)
			patchedMACAddress, err := service.Patch[objects.MACAddress](
				ctx,
				nbi.NetboxAPI,
				oldMACAddress.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.macAddressesIndex[objType][objName][ifaceName][newMACAddress.MAC] = patchedMACAddress
			return patchedMACAddress, nil
		}
		nbi.Logger.Debugf(
			ctx,
			"MAC address %s already exists in Netbox and is up to date...",
			newMACAddress.MAC,
		)
	} else {
		nbi.Logger.Debugf(ctx, "MAC address %s does not exist in Netbox. Creating it...", newMACAddress.MAC)
		newMACAddress, err := service.Create(ctx, nbi.NetboxAPI, newMACAddress)
		if err != nil {
			return nil, err
		}
		nbi.macAddressesIndex[objType][objName][ifaceName][newMACAddress.MAC] = newMACAddress
		return newMACAddress, nil
	}
	return nbi.macAddressesIndex[objType][objName][ifaceName][newMACAddress.MAC], nil
}

func (nbi *NetboxInventory) applyDeviceFieldLengthLimitations(device *objects.Device) {
	if len(device.Name) > constants.MaxDeviceNameLength {
		nbi.Logger.Warningf(
			nbi.Ctx,
			"Device name %s is too long, truncating to %d characters",
			device.Name,
			constants.MaxDeviceNameLength,
		)
		device.Name = device.Name[:constants.MaxDeviceNameLength]
	}
	if len(device.SerialNumber) > constants.MaxSerialNumberLength {
		nbi.Logger.Warningf(
			nbi.Ctx,
			"Device serial %s is too long, truncating to %d characters",
			device.SerialNumber,
			constants.MaxSerialNumberLength,
		)
		device.SerialNumber = device.SerialNumber[:constants.MaxSerialNumberLength]
	}
	if len(device.AssetTag) > constants.MaxAssetTagLength {
		nbi.Logger.Warningf(
			nbi.Ctx,
			"Device asset tag %s is too long, truncating to %d characters",
			device.AssetTag,
			constants.MaxAssetTagLength,
		)
		device.AssetTag = device.AssetTag[:constants.MaxAssetTagLength]
	}
}
