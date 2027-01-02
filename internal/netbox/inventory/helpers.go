package inventory

import (
	"context"
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) CreateDefaultVlanGroupForVlan(
	ctx context.Context,
	vlanSite *objects.Site,
) (*objects.VlanGroup, error) {
	defaultVlanGroup := &objects.VlanGroup{
		NetboxObject: objects.NetboxObject{
			Tags:        []*objects.Tag{nbi.SsotTag},
			Description: constants.DefaultVlanGroupDescription,
			CustomFields: map[string]interface{}{
				constants.CustomFieldSourceName: nbi.SsotTag.Name,
			},
		},
		VidRanges: []objects.VidRange{{constants.DefaultVID, constants.MaxVID}}}

	if vlanSite != nil {
		defaultVlanGroup.Name = fmt.Sprintf("%s DefaultVlanGroup", vlanSite.Name)
		defaultVlanGroup.ScopeType = constants.ContentTypeDcimSite
		defaultVlanGroup.ScopeID = vlanSite.ID
	} else {
		defaultVlanGroup.Name = constants.DefaultVlanGroupName
	}
	defaultVlanGroup.Slug = utils.Slugify(defaultVlanGroup.Name)

	nbVlanGroup, err := nbi.AddVlanGroup(ctx, defaultVlanGroup)

	if err != nil {
		return nil, fmt.Errorf("add vlan group %+v: %s", defaultVlanGroup, err)
	}
	return nbVlanGroup, nil
}

func (nbi *NetboxInventory) getInterfaceNameAndParentByID(interfaceID int) (string, string, bool) {
	nbi.interfacesLock.Lock()
	defer nbi.interfacesLock.Unlock()
	iface := nbi.interfacesIndexByID[interfaceID]
	if iface == nil {
		return "", "", false
	}
	var parentName string
	if iface.Device != nil {
		parentName = iface.Device.Name
	}
	return iface.Name, parentName, true
}

func (nbi *NetboxInventory) getVMInterfaceNameAndParentByID(vmInterfaceID int) (string, string, bool) {
	nbi.vmInterfacesLock.Lock()
	defer nbi.vmInterfacesLock.Unlock()
	iface := nbi.vmInterfacesIndexByID[vmInterfaceID]
	if iface == nil {
		return "", "", false
	}
	var parentName string
	if iface.VM != nil {
		parentName = iface.VM.Name
	}
	return iface.Name, parentName, true
}

func (nbi *NetboxInventory) getIndexValuesForIPAddress(
	ipAddr *objects.IPAddress,
) (constants.ContentType, string, string) {
	var ipIfaceType constants.ContentType
	var ipIfaceName, ipIfaceParentName string
	if ipAddr.AssignedObjectType != "" {
		switch ipAddr.AssignedObjectType {
		case constants.ContentTypeDcimInterface:
			ipIfaceType = constants.ContentTypeDcimDevice
			name, parent, ok := nbi.getInterfaceNameAndParentByID(ipAddr.AssignedObjectID)
			if !ok {
				return "", "", ""
			}
			ipIfaceName = name
			ipIfaceParentName = parent
		case constants.ContentTypeVirtualizationVMInterface:
			ipIfaceType = constants.ContentTypeVirtualizationVirtualMachine
			name, parent, ok := nbi.getVMInterfaceNameAndParentByID(ipAddr.AssignedObjectID)
			if !ok {
				return "", "", ""
			}
			ipIfaceName = name
			ipIfaceParentName = parent
		default:
			nbi.Logger.Debugf(
				nbi.Ctx,
				"IP address %s has unsupported assigned object type %q, indexing as unassigned",
				ipAddr.Address,
				ipAddr.AssignedObjectType,
			)
			return "", "", ""
		}
	}
	return ipIfaceType, ipIfaceName, ipIfaceParentName
}

func (nbi *NetboxInventory) getIndexValuesForMACAddress(
	macAddr *objects.MACAddress,
) (constants.ContentType, string, string, error) {
	var macIfaceType constants.ContentType
	var macIfaceName, macIfaceParentName string
	if macAddr.AssignedObjectType != "" {
		switch macAddr.AssignedObjectType {
		case constants.ContentTypeDcimInterface:
			macIfaceType = constants.ContentTypeDcimDevice
			name, parent, ok := nbi.getInterfaceNameAndParentByID(macAddr.AssignedObjectID)
			if !ok {
				return "", "", "", nil
			}
			macIfaceName = name
			macIfaceParentName = parent
		case constants.ContentTypeVirtualizationVMInterface:
			macIfaceType = constants.ContentTypeVirtualizationVirtualMachine
			name, parent, ok := nbi.getVMInterfaceNameAndParentByID(macAddr.AssignedObjectID)
			if !ok {
				return "", "", "", nil
			}
			macIfaceName = name
			macIfaceParentName = parent
		default:
			return "", "", "", fmt.Errorf(
				"unsupported assigned object type for mac address %+v: %s",
				macAddr,
				macIfaceType,
			)
		}
	}
	return macIfaceType, macIfaceName, macIfaceParentName, nil
}

func (nbi *NetboxInventory) verifyIPAddressIndexExists(
	ifaceType constants.ContentType,
	ifaceName string,
	ifaceParentName string,
) {
	nbi.ipAddressesLock.Lock()
	defer nbi.ipAddressesLock.Unlock()
	nbi.ensureIPAddressIndexExistsLocked(ifaceType, ifaceName, ifaceParentName)
}

func (nbi *NetboxInventory) ensureIPAddressIndexExistsLocked(
	ifaceType constants.ContentType,
	ifaceName string,
	ifaceParentName string,
) {
	if nbi.ipAddressesIndex == nil {
		nbi.ipAddressesIndex = make(
			map[constants.ContentType]map[string]map[string]map[string]*objects.IPAddress,
		)
	}
	if nbi.ipAddressesIndex[ifaceType] == nil {
		nbi.ipAddressesIndex[ifaceType] = make(
			map[string]map[string]map[string]*objects.IPAddress,
		)
	}

	if nbi.ipAddressesIndex[ifaceType][ifaceName] == nil {
		nbi.ipAddressesIndex[ifaceType][ifaceName] = make(
			map[string]map[string]*objects.IPAddress,
		)
	}

	if nbi.ipAddressesIndex[ifaceType][ifaceName][ifaceParentName] == nil {
		nbi.ipAddressesIndex[ifaceType][ifaceName][ifaceParentName] = make(
			map[string]*objects.IPAddress,
		)
	}
}

func (nbi *NetboxInventory) verifyMACAddressIndexExists(
	ifaceType constants.ContentType,
	ifaceName string,
	ifaceParentName string,
) {
	nbi.macAddressesLock.Lock()
	defer nbi.macAddressesLock.Unlock()
	nbi.ensureMACAddressIndexExistsLocked(ifaceType, ifaceName, ifaceParentName)
}

func (nbi *NetboxInventory) ensureMACAddressIndexExistsLocked(
	ifaceType constants.ContentType,
	ifaceName string,
	ifaceParentName string,
) {
	if nbi.macAddressesIndex == nil {
		nbi.macAddressesIndex = make(
			map[constants.ContentType]map[string]map[string]map[string]*objects.MACAddress,
		)
	}
	if nbi.macAddressesIndex[ifaceType] == nil {
		nbi.macAddressesIndex[ifaceType] = make(
			map[string]map[string]map[string]*objects.MACAddress,
		)
	}

	if nbi.macAddressesIndex[ifaceType][ifaceName] == nil {
		nbi.macAddressesIndex[ifaceType][ifaceName] = make(
			map[string]map[string]*objects.MACAddress,
		)
	}

	if nbi.macAddressesIndex[ifaceType][ifaceName][ifaceParentName] == nil {
		nbi.macAddressesIndex[ifaceType][ifaceName][ifaceParentName] = make(
			map[string]*objects.MACAddress,
		)
	}
}

func ipAddressIndexKey(ipAddress *objects.IPAddress) string {
	if ipAddress.VRF != nil {
		return fmt.Sprintf("vrf%d/%s", ipAddress.VRF.ID, ipAddress.Address)
	}
	return ipAddress.Address
}

func findIPAddressAcrossVRFs(index map[string]*objects.IPAddress, address string) (string, *objects.IPAddress) {
	for key, ip := range index {
		if ip.Address == address {
			return key, ip
		}
	}
	return "", nil
}

func findIPAddressByHostAcrossVRFs(index map[string]*objects.IPAddress, address string) (string, *objects.IPAddress) {
	hostAddress := utils.GetIPAddressWithoutMask(address)
	for key, ip := range index {
		if utils.GetIPAddressWithoutMask(ip.Address) == hostAddress {
			return key, ip
		}
	}
	return "", nil
}

func findPrefixAcrossVRFs(vrfMap map[int]*objects.Prefix) (int, *objects.Prefix) {
	for vrfID, prefix := range vrfMap {
		return vrfID, prefix
	}
	return 0, nil
}
