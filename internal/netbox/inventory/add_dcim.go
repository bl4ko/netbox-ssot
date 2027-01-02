package inventory

import (
	"context"
	"fmt"
	"sort"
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

type DeviceSyncOptions struct {
	ClearVirtualChassis  bool
	MatchBySerial        bool
	PreserveExistingName bool
}

const syntheticPeerSourceIDPrefix = "ha-peer:"

func mergeDeviceSyncOptions(opts []DeviceSyncOptions) DeviceSyncOptions {
	var merged DeviceSyncOptions
	for _, opt := range opts {
		if opt.ClearVirtualChassis {
			merged.ClearVirtualChassis = true
		}
		if opt.MatchBySerial {
			merged.MatchBySerial = true
		}
		if opt.PreserveExistingName {
			merged.PreserveExistingName = true
		}
	}
	return merged
}

func (nbi *NetboxInventory) AddDevice(
	ctx context.Context,
	newDevice *objects.Device,
	opts ...DeviceSyncOptions,
) (*objects.Device, error) {
	syncOpts := mergeDeviceSyncOptions(opts)
	newDevice.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newDevice.NetboxObject); err != nil {
		return nil, err
	}
	nbi.applyDeviceFieldLengthLimitations(newDevice)
	newDevice.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if newDevice.Site == nil {
		return nil, fmt.Errorf("device %s is not assigned to a site, but it should be", newDevice)
	}

	var renamedFrom string
	var resultDevice *objects.Device
	var err error

	nbi.devicesLock.Lock()
	oldDevice, exists, matchedBySerial := nbi.resolveExistingDeviceLocked(ctx, newDevice, syncOpts)
	if exists {
		resultDevice, renamedFrom, err = nbi.patchExistingDeviceLocked(
			ctx,
			oldDevice,
			newDevice,
			syncOpts,
			matchedBySerial,
		)
	} else {
		resultDevice, err = nbi.createDeviceLocked(ctx, newDevice)
	}
	nbi.devicesLock.Unlock()

	if err != nil {
		return nil, err
	}
	if renamedFrom != "" && resultDevice != nil {
		nbi.rekeyRenamedDeviceIndexes(renamedFrom, resultDevice)
	}
	return resultDevice, nil
}

func (nbi *NetboxInventory) resolveExistingDeviceLocked(
	ctx context.Context,
	newDevice *objects.Device,
	opts DeviceSyncOptions,
) (*objects.Device, bool, bool) {
	if oldDevice, exists := nbi.devicesIndexByNameAndSiteID[newDevice.Name][newDevice.Site.ID]; exists {
		return oldDevice, true, false
	}
	if !opts.MatchBySerial || newDevice.SerialNumber == "" {
		return nil, false, false
	}
	matched, ambiguous := nbi.findUniqueSSOTDeviceBySerialLocked(newDevice.SerialNumber)
	if ambiguous {
		nbi.Logger.Warningf(
			ctx,
			"Multiple devices share serial %s in NetBox; skipping serial-based adoption for %s",
			newDevice.SerialNumber,
			newDevice.Name,
		)
		return nil, false, false
	}
	if matched == nil {
		return nil, false, false
	}
	if opts.PreserveExistingName {
		newDevice.Name = matched.Name
		if matched.Site != nil {
			newDevice.Site = matched.Site
		}
	}
	return matched, true, true
}

func (nbi *NetboxInventory) patchExistingDeviceLocked(
	ctx context.Context,
	oldDevice *objects.Device,
	newDevice *objects.Device,
	opts DeviceSyncOptions,
	matchedBySerial bool,
) (*objects.Device, string, error) {
	if !nbi.isSSOTManaged(&oldDevice.NetboxObject) {
		return oldDevice, "", nil
	}
	nbi.OrphanManager.RemoveItem(oldDevice)

	if newDevice.DeviceType != nil && oldDevice.DeviceType != nil &&
		newDevice.DeviceType.ID != oldDevice.DeviceType.ID &&
		oldDevice.HasTag(nbi.IgnoreDeviceTypeTag) {
		newDevice.DeviceType = oldDevice.DeviceType
		newDevice.AddTag(nbi.IgnoreDeviceTypeTag)
	}

	shouldClearVC, err := nbi.prepareVirtualChassisDetach(ctx, oldDevice, newDevice, opts.ClearVirtualChassis)
	if err != nil {
		return nil, "", err
	}
	if shouldClearVC && oldDevice.GetCustomField(constants.CustomFieldHAStateName) != nil {
		newDevice.SetCustomField(constants.CustomFieldHAStateName, nil)
	}

	diffMap, err := utils.JSONDiffMapExceptID(
		newDevice,
		oldDevice,
		false,
		nbi.SourcePriority,
		nbi.StaleTagRemovalSourceTags,
	)
	if err != nil {
		return nil, "", err
	}
	applyDeviceExtraDiffs(diffMap, oldDevice, newDevice, shouldClearVC, matchedBySerial, opts.PreserveExistingName)

	if len(diffMap) == 0 {
		nbi.Logger.Debugf(ctx, "Device %s already exists in Netbox and is up to date...", newDevice.Name)
		return oldDevice, "", nil
	}

	nbi.Logger.Debugf(
		ctx,
		"Device %s already exists in Netbox but is out of date. Patching it...",
		newDevice.Name,
	)
	patchedDevice, err := service.Patch[objects.Device](ctx, nbi.NetboxAPI, oldDevice.ID, diffMap)
	if err != nil {
		return nil, "", err
	}
	if nbi.DryRun {
		patchedDevice = mergeDryRunDevice(oldDevice, newDevice, shouldClearVC)
	}
	renamedFrom := nbi.updateDeviceIndexLocked(oldDevice, newDevice, patchedDevice)
	return patchedDevice, renamedFrom, nil
}

func applyDeviceExtraDiffs(
	diffMap map[string]interface{},
	oldDevice *objects.Device,
	newDevice *objects.Device,
	shouldClearVC bool,
	matchedBySerial bool,
	preserveExistingName bool,
) {
	if matchedBySerial && !preserveExistingName && oldDevice.Name != newDevice.Name {
		if srcID, ok := oldDevice.GetCustomField(constants.CustomFieldSourceIDName).(string); ok &&
			strings.HasPrefix(srcID, syntheticPeerSourceIDPrefix) {
			diffMap["name"] = newDevice.Name
		}
	}
	if shouldClearVC {
		if oldDevice.VirtualChassis != nil {
			diffMap["virtual_chassis"] = nil
		}
		if oldDevice.VCPosition != nil {
			diffMap["vc_position"] = nil
		}
		if oldDevice.VCPriority != nil {
			diffMap["vc_priority"] = nil
		}
	}
}

func (nbi *NetboxInventory) updateDeviceIndexLocked(
	oldDevice *objects.Device,
	newDevice *objects.Device,
	patchedDevice *objects.Device,
) string {
	targetName := newDevice.Name
	if patchedDevice.Name != "" {
		targetName = patchedDevice.Name
	}
	targetSiteID := newDevice.Site.ID
	if patchedDevice.Site != nil {
		targetSiteID = patchedDevice.Site.ID
	}
	if oldDevice.Site != nil && (oldDevice.Name != targetName || oldDevice.Site.ID != targetSiteID) {
		delete(nbi.devicesIndexByNameAndSiteID[oldDevice.Name], oldDevice.Site.ID)
		if len(nbi.devicesIndexByNameAndSiteID[oldDevice.Name]) == 0 {
			delete(nbi.devicesIndexByNameAndSiteID, oldDevice.Name)
		}
	}
	var renamedFrom string
	if oldDevice.Name != targetName {
		renamedFrom = oldDevice.Name
	}
	if nbi.devicesIndexByNameAndSiteID[targetName] == nil {
		nbi.devicesIndexByNameAndSiteID[targetName] = make(map[int]*objects.Device)
	}
	nbi.devicesIndexByNameAndSiteID[targetName][targetSiteID] = patchedDevice
	nbi.devicesIndexByID[patchedDevice.ID] = patchedDevice
	return renamedFrom
}

func (nbi *NetboxInventory) createDeviceLocked(
	ctx context.Context,
	newDevice *objects.Device,
) (*objects.Device, error) {
	nbi.Logger.Debugf(ctx, "Device %s does not exist in Netbox. Creating it...", newDevice.Name)
	createdDevice, err := service.Create(ctx, nbi.NetboxAPI, newDevice)
	if err != nil {
		return nil, err
	}
	if nbi.devicesIndexByNameAndSiteID[createdDevice.Name] == nil {
		nbi.devicesIndexByNameAndSiteID[createdDevice.Name] = make(map[int]*objects.Device)
	}
	nbi.devicesIndexByNameAndSiteID[createdDevice.Name][createdDevice.Site.ID] = createdDevice
	nbi.devicesIndexByID[createdDevice.ID] = createdDevice
	return createdDevice, nil
}

func (nbi *NetboxInventory) findUniqueSSOTDeviceBySerialLocked(serial string) (*objects.Device, bool) {
	var matched *objects.Device
	for _, dev := range nbi.devicesIndexByID {
		if strings.EqualFold(dev.SerialNumber, serial) {
			if matched != nil {
				return nil, true
			}
			matched = dev
		}
	}
	if matched == nil || !nbi.isSSOTManaged(&matched.NetboxObject) {
		return nil, false
	}
	return matched, false
}

func (nbi *NetboxInventory) rekeyRenamedDeviceIndexes(oldName string, newDevice *objects.Device) {
	nbi.interfacesLock.Lock()
	devCopy := *newDevice
	for ifaceName, iface := range nbi.interfacesIndexByDeviceIDAndName[newDevice.ID] {
		if iface.Device != nil {
			updatedIface := *iface
			updatedIface.Device = &devCopy
			nbi.interfacesIndexByDeviceIDAndName[newDevice.ID][ifaceName] = &updatedIface
			nbi.interfacesIndexByID[updatedIface.ID] = &updatedIface
		}
	}
	nbi.interfacesLock.Unlock()

	nbi.ipAddressesLock.Lock()
	for _, parentMap := range nbi.ipAddressesIndex[constants.ContentTypeDcimDevice] {
		if oldIPs, ok := parentMap[oldName]; ok {
			if parentMap[newDevice.Name] == nil {
				parentMap[newDevice.Name] = oldIPs
			} else {
				for k, v := range oldIPs {
					parentMap[newDevice.Name][k] = v
				}
			}
			delete(parentMap, oldName)
		}
	}
	nbi.ipAddressesLock.Unlock()

	nbi.macAddressesLock.Lock()
	for _, parentMap := range nbi.macAddressesIndex[constants.ContentTypeDcimDevice] {
		if oldMACs, ok := parentMap[oldName]; ok {
			if parentMap[newDevice.Name] == nil {
				parentMap[newDevice.Name] = oldMACs
			} else {
				for k, v := range oldMACs {
					parentMap[newDevice.Name][k] = v
				}
			}
			delete(parentMap, oldName)
		}
	}
	nbi.macAddressesLock.Unlock()
}

func mergeDryRunDevice(
	oldDevice *objects.Device,
	newDevice *objects.Device,
	clearVC bool,
) *objects.Device {
	merged := *oldDevice
	merged.Name = newDevice.Name
	if newDevice.Site != nil {
		merged.Site = newDevice.Site
	}
	if newDevice.DeviceRole != nil {
		merged.DeviceRole = newDevice.DeviceRole
	}
	if newDevice.DeviceType != nil {
		merged.DeviceType = newDevice.DeviceType
	}
	if newDevice.Platform != nil {
		merged.Platform = newDevice.Platform
	}
	if newDevice.Tenant != nil {
		merged.Tenant = newDevice.Tenant
	}
	if newDevice.Status != nil {
		merged.Status = newDevice.Status
	}
	if newDevice.SerialNumber != "" {
		merged.SerialNumber = newDevice.SerialNumber
	}
	if clearVC {
		merged.VirtualChassis = nil
		merged.VCPosition = nil
		merged.VCPriority = nil
	} else {
		if newDevice.VirtualChassis != nil {
			merged.VirtualChassis = newDevice.VirtualChassis
		}
		if newDevice.VCPosition != nil {
			merged.VCPosition = newDevice.VCPosition
		}
		if newDevice.VCPriority != nil {
			merged.VCPriority = newDevice.VCPriority
		}
	}
	merged.CustomFields = mergeDryRunCustomFields(oldDevice.CustomFields, newDevice.CustomFields)
	if len(newDevice.Tags) > 0 {
		merged.Tags = newDevice.Tags
	}
	return &merged
}

func mergeDryRunCustomFields(
	oldCF map[string]interface{},
	newCF map[string]interface{},
) map[string]interface{} {
	merged := make(map[string]interface{}, len(oldCF)+len(newCF))
	for k, v := range oldCF {
		merged[k] = v
	}
	for k, v := range newCF {
		merged[k] = v
	}
	return merged
}

func (nbi *NetboxInventory) AddVirtualChassis(
	ctx context.Context,
	newVC *objects.VirtualChassis,
) (*objects.VirtualChassis, error) {
	newVC.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVC.NetboxObject); err != nil {
		return nil, err
	}
	newVC.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if len(newVC.Name) > constants.MaxVirtualChassisNameLength {
		newVC.Name = newVC.Name[:constants.MaxVirtualChassisNameLength]
	}
	if len(newVC.Domain) > constants.MaxVirtualChassisDomainLength {
		newVC.Domain = newVC.Domain[:constants.MaxVirtualChassisDomainLength]
	}
	nbi.virtualChassisLock.Lock()
	defer nbi.virtualChassisLock.Unlock()
	if oldVC, ok := nbi.virtualChassisIndexByName[newVC.Name]; ok {
		if !nbi.isSSOTManaged(&oldVC.NetboxObject) {
			return oldVC, nil
		}
		nbi.OrphanManager.RemoveItem(oldVC)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVC,
			oldVC,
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
				"VirtualChassis %s already exists in Netbox but is out of date. Patching it...",
				newVC.Name,
			)
			patchedVC, err := service.Patch[objects.VirtualChassis](
				ctx,
				nbi.NetboxAPI,
				oldVC.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			if nbi.DryRun {
				merged := *oldVC
				if newVC.Domain != "" {
					merged.Domain = newVC.Domain
				}
				if newVC.Master != nil {
					merged.Master = newVC.Master
				}
				if newVC.Description != "" {
					merged.Description = newVC.Description
				}
				if newVC.Comments != "" {
					merged.Comments = newVC.Comments
				}
				merged.CustomFields = mergeDryRunCustomFields(oldVC.CustomFields, newVC.CustomFields)
				if len(newVC.Tags) > 0 {
					merged.Tags = newVC.Tags
				}
				patchedVC = &merged
			}
			nbi.virtualChassisIndexByName[newVC.Name] = patchedVC
			if nbi.virtualChassisIndexByID == nil {
				nbi.virtualChassisIndexByID = make(map[int]*objects.VirtualChassis)
			}
			nbi.virtualChassisIndexByID[patchedVC.ID] = patchedVC
		} else {
			nbi.Logger.Debugf(ctx, "VirtualChassis %s already exists in Netbox and is up to date...", newVC.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VirtualChassis %s does not exist in Netbox. Creating it...", newVC.Name)
		createdVC, err := service.Create(ctx, nbi.NetboxAPI, newVC)
		if err != nil {
			return nil, err
		}
		if nbi.virtualChassisIndexByName == nil {
			nbi.virtualChassisIndexByName = make(map[string]*objects.VirtualChassis)
		}
		if nbi.virtualChassisIndexByID == nil {
			nbi.virtualChassisIndexByID = make(map[int]*objects.VirtualChassis)
		}
		nbi.virtualChassisIndexByName[createdVC.Name] = createdVC
		nbi.virtualChassisIndexByID[createdVC.ID] = createdVC
	}
	return nbi.virtualChassisIndexByName[newVC.Name], nil
}

func (nbi *NetboxInventory) prepareVirtualChassisDetach(
	ctx context.Context,
	oldDevice *objects.Device,
	newDevice *objects.Device,
	clearVirtualChassis bool,
) (bool, error) {
	if oldDevice.VirtualChassis != nil {
		nbi.virtualChassisLock.Lock()
		vc := nbi.lookupVirtualChassisLocked(oldDevice.VirtualChassis)
		isManaged := vc != nil && nbi.isSSOTManaged(&vc.NetboxObject)
		nbi.virtualChassisLock.Unlock()
		if !isManaged {
			nbi.Logger.Debugf(
				ctx,
				"VirtualChassis %s is not managed by netbox-ssot; preserving membership of device %s",
				oldDevice.VirtualChassis,
				oldDevice.Name,
			)
			newDevice.VirtualChassis = oldDevice.VirtualChassis
			newDevice.VCPosition = oldDevice.VCPosition
			newDevice.VCPriority = oldDevice.VCPriority
			return false, nil
		}
	}

	if !utils.HasPriorityOver(newDevice, oldDevice, nbi.SourcePriority) {
		return false, nil
	}

	detachingToStandalone := clearVirtualChassis && newDevice.VirtualChassis == nil
	movingVC := oldDevice.VirtualChassis != nil && newDevice.VirtualChassis != nil &&
		newDevice.VirtualChassis.ID != oldDevice.VirtualChassis.ID
	if !detachingToStandalone && !movingVC {
		return false, nil
	}

	if oldDevice.VirtualChassis == nil {
		return detachingToStandalone, nil
	}

	nbi.virtualChassisLock.Lock()
	defer nbi.virtualChassisLock.Unlock()

	vc := nbi.lookupVirtualChassisLocked(oldDevice.VirtualChassis)
	if vc == nil || !nbi.isSSOTManaged(&vc.NetboxObject) {
		newDevice.VirtualChassis = oldDevice.VirtualChassis
		newDevice.VCPosition = oldDevice.VCPosition
		newDevice.VCPriority = oldDevice.VCPriority
		return false, nil
	}

	if vc.Master != nil && vc.Master.ID == oldDevice.ID {
		nbi.Logger.Debugf(
			ctx,
			"Clearing master %s from VirtualChassis %s before detaching device...",
			oldDevice.Name,
			vc.Name,
		)
		patchedVC, err := service.Patch[objects.VirtualChassis](
			ctx,
			nbi.NetboxAPI,
			vc.ID,
			map[string]interface{}{"master": nil},
		)
		if err != nil {
			return false, fmt.Errorf("clear master on virtual chassis %s: %w", vc.Name, err)
		}
		if nbi.DryRun {
			merged := *vc
			merged.Master = nil
			patchedVC = &merged
		}
		nbi.virtualChassisIndexByName[vc.Name] = patchedVC
		nbi.virtualChassisIndexByID[patchedVC.ID] = patchedVC
	}

	return detachingToStandalone, nil
}

func (nbi *NetboxInventory) lookupVirtualChassisLocked(ref *objects.VirtualChassis) *objects.VirtualChassis {
	if ref == nil {
		return nil
	}
	if vc, ok := nbi.virtualChassisIndexByID[ref.ID]; ok {
		return vc
	}
	if ref.Name != "" {
		if vc, ok := nbi.virtualChassisIndexByName[ref.Name]; ok {
			return vc
		}
	}
	return nil
}

func (nbi *NetboxInventory) RetainVirtualChassisTree(vcID int, excludeDeviceID int) {
	if vcID == 0 {
		return
	}

	nbi.virtualChassisLock.Lock()
	if vc, ok := nbi.virtualChassisIndexByID[vcID]; ok {
		nbi.OrphanManager.RemoveItem(vc)
	}
	nbi.virtualChassisLock.Unlock()

	var members []*objects.Device
	nbi.devicesLock.Lock()
	for _, dev := range nbi.devicesIndexByID {
		if dev.VirtualChassis != nil && dev.VirtualChassis.ID == vcID {
			if excludeDeviceID != 0 && dev.ID == excludeDeviceID {
				continue
			}
			nbi.OrphanManager.RemoveItem(dev)
			members = append(members, dev)
		}
	}
	nbi.devicesLock.Unlock()

	if len(members) == 0 {
		return
	}

	nbi.retainDeviceMetadata(members)
	retainedIfaces := nbi.retainDeviceInterfaces(members)
	nbi.retainInterfaceCables(retainedIfaces)
	nbi.retainDeviceInterfaceAddresses(members, retainedIfaces)
	nbi.retainDeviceVDCs(members)
}

func (nbi *NetboxInventory) retainDeviceMetadata(members []*objects.Device) {
	nbi.platformsLock.Lock()
	for _, dev := range members {
		if dev.Platform != nil && dev.Platform.Name != "" {
			if p, ok := nbi.platformsIndexByName[dev.Platform.Name]; ok {
				nbi.OrphanManager.RemoveItem(p)
			}
		}
	}
	nbi.platformsLock.Unlock()

	nbi.deviceTypesLock.Lock()
	for _, dev := range members {
		if dev.DeviceType != nil && dev.DeviceType.Model != "" {
			if dt, ok := nbi.deviceTypesIndexByModel[dev.DeviceType.Model]; ok {
				nbi.OrphanManager.RemoveItem(dt)
			}
		}
	}
	nbi.deviceTypesLock.Unlock()
}

func (nbi *NetboxInventory) retainDeviceInterfaces(members []*objects.Device) map[int][]*objects.Interface {
	byDevice := make(map[int][]*objects.Interface, len(members))
	nbi.interfacesLock.Lock()
	defer nbi.interfacesLock.Unlock()
	for _, dev := range members {
		for _, iface := range nbi.interfacesIndexByDeviceIDAndName[dev.ID] {
			nbi.OrphanManager.RemoveItem(iface)
			byDevice[dev.ID] = append(byDevice[dev.ID], iface)
		}
	}
	return byDevice
}

func (nbi *NetboxInventory) retainInterfaceCables(ifacesByDevice map[int][]*objects.Interface) {
	nbi.cablesLock.Lock()
	defer nbi.cablesLock.Unlock()
	for _, ifaces := range ifacesByDevice {
		for _, iface := range ifaces {
			term := objects.CableTermination{
				ObjectType: constants.ContentTypeDcimInterface,
				ObjectID:   iface.ID,
			}
			if cable, ok := nbi.cablesByTermination[term]; ok {
				nbi.OrphanManager.RemoveItem(cable)
			}
		}
	}
}

func (nbi *NetboxInventory) retainDeviceInterfaceAddresses(
	members []*objects.Device,
	ifacesByDevice map[int][]*objects.Interface,
) {
	var prefixesToRetain []retainedPrefixKey

	nbi.ipAddressesLock.Lock()
	for _, dev := range members {
		for _, iface := range ifacesByDevice[dev.ID] {
			for _, ipObj := range nbi.ipAddressesIndex[constants.ContentTypeDcimDevice][iface.Name][dev.Name] {
				nbi.OrphanManager.RemoveItem(ipObj)
				prefix, _, err := utils.GetPrefixAndMaskFromIPAddress(ipObj.Address)
				if err == nil && !utils.IsHostPrefix(prefix) {
					vrfID := 0
					if ipObj.VRF != nil {
						vrfID = ipObj.VRF.ID
					}
					prefixesToRetain = append(prefixesToRetain, retainedPrefixKey{prefix: prefix, vrfID: vrfID})
				}
			}
		}
	}
	nbi.ipAddressesLock.Unlock()

	if len(prefixesToRetain) > 0 {
		nbi.prefixesLock.Lock()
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
		nbi.prefixesLock.Unlock()
	}

	nbi.macAddressesLock.Lock()
	for _, dev := range members {
		for _, iface := range ifacesByDevice[dev.ID] {
			for _, macObj := range nbi.macAddressesIndex[constants.ContentTypeDcimDevice][iface.Name][dev.Name] {
				nbi.OrphanManager.RemoveItem(macObj)
			}
		}
	}
	nbi.macAddressesLock.Unlock()
}

func (nbi *NetboxInventory) retainDeviceVDCs(members []*objects.Device) {
	nbi.virtualDeviceContextsLock.Lock()
	defer nbi.virtualDeviceContextsLock.Unlock()
	for _, devMap := range nbi.virtualDeviceContextsIndex {
		for _, dev := range members {
			if vdc, ok := devMap[dev.ID]; ok {
				nbi.OrphanManager.RemoveItem(vdc)
			}
		}
	}
}

func terminationSideKey(terms []objects.CableTermination) string {
	parts := make([]string, len(terms))
	for i, t := range terms {
		parts[i] = fmt.Sprintf("%s:%d", t.ObjectType, t.ObjectID)
	}
	sort.Strings(parts)
	return strings.Join(parts, ",")
}

func cablePairKey(a, b []objects.CableTermination) string {
	sideA := terminationSideKey(a)
	sideB := terminationSideKey(b)
	if sideA > sideB {
		sideA, sideB = sideB, sideA
	}
	return sideA + "<->" + sideB
}

func (nbi *NetboxInventory) indexCableLocked(cable *objects.Cable) {
	if nbi.cablesIndexByKey == nil {
		nbi.cablesIndexByKey = make(map[string]*objects.Cable)
	}
	if nbi.cablesByTermination == nil {
		nbi.cablesByTermination = make(map[objects.CableTermination]*objects.Cable)
	}
	if len(cable.ATerminations) > 0 && len(cable.BTerminations) > 0 {
		nbi.cablesIndexByKey[cablePairKey(cable.ATerminations, cable.BTerminations)] = cable
	}
	for _, t := range cable.ATerminations {
		nbi.cablesByTermination[t] = cable
	}
	for _, t := range cable.BTerminations {
		nbi.cablesByTermination[t] = cable
	}
}

func (nbi *NetboxInventory) unindexCableLocked(cable *objects.Cable) {
	if len(cable.ATerminations) > 0 && len(cable.BTerminations) > 0 {
		delete(nbi.cablesIndexByKey, cablePairKey(cable.ATerminations, cable.BTerminations))
	}
	for _, t := range cable.ATerminations {
		if existing, ok := nbi.cablesByTermination[t]; ok && existing.ID == cable.ID {
			delete(nbi.cablesByTermination, t)
		}
	}
	for _, t := range cable.BTerminations {
		if existing, ok := nbi.cablesByTermination[t]; ok && existing.ID == cable.ID {
			delete(nbi.cablesByTermination, t)
		}
	}
}

func (nbi *NetboxInventory) findExistingCableForTerminationsLocked(
	a, b []objects.CableTermination,
) (*objects.Cable, bool) {
	var found *objects.Cable
	check := func(terms []objects.CableTermination) bool {
		for _, t := range terms {
			if existing, ok := nbi.cablesByTermination[t]; ok {
				if found != nil && found.ID != existing.ID {
					return true
				}
				found = existing
			}
		}
		return false
	}
	if check(a) || check(b) {
		return found, true
	}
	return found, false
}

func (nbi *NetboxInventory) AddCable(
	ctx context.Context,
	newCable *objects.Cable,
) (*objects.Cable, error) {
	if len(newCable.ATerminations) == 0 || len(newCable.BTerminations) == 0 {
		return nil, fmt.Errorf("cable %s must have both A and B terminations", newCable)
	}
	newCable.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newCable.NetboxObject); err != nil {
		return nil, err
	}
	newCable.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if len(newCable.Label) > constants.MaxCableLabelLength {
		newCable.Label = newCable.Label[:constants.MaxCableLabelLength]
	}

	key := cablePairKey(newCable.ATerminations, newCable.BTerminations)
	nbi.cablesLock.Lock()
	defer nbi.cablesLock.Unlock()

	if oldCable, ok := nbi.cablesIndexByKey[key]; ok {
		if !nbi.isSSOTManaged(&oldCable.NetboxObject) {
			return oldCable, nil
		}
		nbi.OrphanManager.RemoveItem(oldCable)
		if terminationSideKey(newCable.ATerminations) == terminationSideKey(oldCable.BTerminations) &&
			terminationSideKey(newCable.BTerminations) == terminationSideKey(oldCable.ATerminations) {
			newCable.ATerminations, newCable.BTerminations = newCable.BTerminations, newCable.ATerminations
		}
		return nbi.patchCableLocked(ctx, oldCable, newCable)
	}

	if existingCable, conflict := nbi.findExistingCableForTerminationsLocked(
		newCable.ATerminations,
		newCable.BTerminations,
	); existingCable != nil {
		if conflict || !nbi.isSSOTManaged(&existingCable.NetboxObject) {
			nbi.Logger.Warningf(
				ctx,
				"Cannot create cable %s: termination already connected to existing cable ID %d",
				newCable,
				existingCable.ID,
			)
			return existingCable, nil
		}
		if !utils.HasPriorityOver(newCable, existingCable, nbi.SourcePriority) {
			nbi.OrphanManager.RemoveItem(existingCable)
			return existingCable, nil
		}
		nbi.OrphanManager.RemoveItem(existingCable)
		return nbi.patchCableLocked(ctx, existingCable, newCable)
	}

	nbi.Logger.Debugf(ctx, "Cable %s does not exist in Netbox. Creating it...", newCable)
	createdCable, err := service.Create(ctx, nbi.NetboxAPI, newCable)
	if err != nil {
		return nil, err
	}
	nbi.indexCableLocked(createdCable)
	return createdCable, nil
}

func (nbi *NetboxInventory) patchCableLocked(
	ctx context.Context,
	oldCable *objects.Cable,
	newCable *objects.Cable,
) (*objects.Cable, error) {
	diffMap, err := utils.JSONDiffMapExceptID(
		newCable,
		oldCable,
		false,
		nbi.SourcePriority,
		nbi.StaleTagRemovalSourceTags,
	)
	if err != nil {
		return nil, err
	}
	if len(diffMap) == 0 {
		nbi.Logger.Debugf(ctx, "Cable %s already exists in Netbox and is up to date...", newCable)
		return oldCable, nil
	}
	nbi.Logger.Debugf(ctx, "Cable %s already exists in Netbox but is out of date. Patching it...", newCable)
	patchedCable, err := service.Patch[objects.Cable](ctx, nbi.NetboxAPI, oldCable.ID, diffMap)
	if err != nil {
		return nil, err
	}
	if nbi.DryRun {
		merged := *oldCable
		if newCable.Type != "" {
			merged.Type = newCable.Type
		}
		if newCable.Status != nil {
			merged.Status = newCable.Status
		}
		if newCable.Label != "" {
			merged.Label = newCable.Label
		}
		if newCable.Color != "" {
			merged.Color = newCable.Color
		}
		if len(newCable.ATerminations) > 0 {
			merged.ATerminations = newCable.ATerminations
		}
		if len(newCable.BTerminations) > 0 {
			merged.BTerminations = newCable.BTerminations
		}
		merged.CustomFields = mergeDryRunCustomFields(oldCable.CustomFields, newCable.CustomFields)
		if len(newCable.Tags) > 0 {
			merged.Tags = newCable.Tags
		}
		patchedCable = &merged
	}
	nbi.unindexCableLocked(oldCable)
	nbi.indexCableLocked(patchedCable)
	return patchedCable, nil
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

	newMACAddress.MAC = strings.ToUpper(newMACAddress.MAC)

	nbi.macAddressesLock.Lock()
	defer nbi.macAddressesLock.Unlock()
	nbi.ensureMACAddressIndexExistsLocked(objType, objName, ifaceName)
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
