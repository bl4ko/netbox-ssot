package inventory

import (
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

func (nbi *NetboxInventory) GetTag(tagName string) (*objects.Tag, bool) {
	nbi.tagsLock.Lock()
	defer nbi.tagsLock.Unlock()
	tag, tagExists := nbi.tagsIndexByName[tagName]
	if !tagExists {
		return nil, false
	}
	return tag, true
}

func (nbi *NetboxInventory) GetManufacturer(manufacturerName string) (*objects.Manufacturer, bool) {
	nbi.manufacturersLock.Lock()
	defer nbi.manufacturersLock.Unlock()
	manufacturer, manufacturerExists := nbi.manufacturersIndexByName[manufacturerName]
	if !manufacturerExists {
		return nil, false
	}
	return manufacturer, true
}

func (nbi *NetboxInventory) GetCustomField(customFieldName string) (*objects.CustomField, bool) {
	nbi.customFieldsLock.Lock()
	defer nbi.customFieldsLock.Unlock()

	customField, customFieldExists := nbi.customFieldsIndexByName[customFieldName]
	if !customFieldExists {
		return nil, false
	}
	return customField, true
}

func (nbi *NetboxInventory) GetVlan(groupID, vlanID int) (*objects.Vlan, bool) {
	nbi.vlansLock.Lock()
	defer nbi.vlansLock.Unlock()

	vlanGroup, groupExists := nbi.vlansIndexByVlanGroupIDAndVID[groupID]
	if !groupExists {
		return nil, false
	}

	vlan, vlanExists := vlanGroup[vlanID]
	if !vlanExists {
		return nil, false
	}
	return vlan, true
}

func (nbi *NetboxInventory) GetTenant(tenantName string) (*objects.Tenant, bool) {
	nbi.tenantsLock.Lock()
	defer nbi.tenantsLock.Unlock()
	tenant, tenantExists := nbi.tenantsIndexByName[tenantName]
	if !tenantExists {
		return nil, false
	}
	return tenant, true
}

func (nbi *NetboxInventory) GetSite(siteName string) (*objects.Site, bool) {
	nbi.sitesLock.Lock()
	defer nbi.sitesLock.Unlock()
	site, siteExists := nbi.sitesIndexByName[siteName]
	if !siteExists {
		return nil, false
	}
	return site, true
}

func (nbi *NetboxInventory) GetSiteByID(siteID int) *objects.Site {
	nbi.sitesLock.Lock()
	defer nbi.sitesLock.Unlock()
	for _, site := range nbi.sitesIndexByName {
		if site.ID == siteID {
			return site
		}
	}
	return nil
}

func (nbi *NetboxInventory) GetVlanGroup(vlanGroupName string) (*objects.VlanGroup, bool) {
	nbi.vlanGroupsLock.Lock()
	defer nbi.vlanGroupsLock.Unlock()
	vlanGroup, vlanGroupExists := nbi.vlanGroupsIndexByName[vlanGroupName]
	if !vlanGroupExists {
		return nil, false
	}
	return vlanGroup, true
}

func (nbi *NetboxInventory) GetClusterGroup(clusterGroupName string) (*objects.ClusterGroup, bool) {
	nbi.clusterGroupsLock.Lock()
	defer nbi.clusterGroupsLock.Unlock()
	clusterGroup, clusterGroupExists := nbi.clusterGroupsIndexByName[clusterGroupName]
	if !clusterGroupExists {
		return nil, false
	}
	return clusterGroup, true
}

func (nbi *NetboxInventory) GetCluster(clusterName string) (*objects.Cluster, bool) {
	nbi.clustersLock.Lock()
	defer nbi.clustersLock.Unlock()
	cluster, clusterExists := nbi.clustersIndexByName[clusterName]
	if !clusterExists {
		return nil, false
	}
	return cluster, true
}

func (nbi *NetboxInventory) GetDevice(deviceName string, siteID int) (*objects.Device, bool) {
	nbi.devicesLock.Lock()
	defer nbi.devicesLock.Unlock()
	device, deviceExists := nbi.devicesIndexByNameAndSiteID[deviceName][siteID]
	if !deviceExists {
		return nil, false
	}
	return device, true
}

func (nbi *NetboxInventory) GetDeviceRole(deviceRoleName string) (*objects.DeviceRole, bool) {
	nbi.deviceRolesLock.Lock()
	defer nbi.deviceRolesLock.Unlock()
	deviceRole, deviceRoleExists := nbi.deviceRolesIndexByName[deviceRoleName]
	if !deviceRoleExists {
		return nil, false
	}
	return deviceRole, true
}

func (nbi *NetboxInventory) GetContactRole(contactRoleName string) (*objects.ContactRole, bool) {
	nbi.contactRolesLock.Lock()
	defer nbi.contactRolesLock.Unlock()

	contactRole, contactRoleExists := nbi.contactRolesIndexByName[contactRoleName]
	if !contactRoleExists {
		return nil, false
	}
	return contactRole, true
}

func (nbi *NetboxInventory) GetVirtualDeviceContext(
	zoneName string,
	deviceID int,
) (*objects.VirtualDeviceContext, bool) {
	nbi.virtualDeviceContextsLock.Lock()
	defer nbi.virtualDeviceContextsLock.Unlock()
	vdc, vdcExists := nbi.virtualDeviceContextsIndex[zoneName][deviceID]
	if !vdcExists {
		return nil, false
	}
	return vdc, true
}

func (nbi *NetboxInventory) GetInterface(
	interfaceName string,
	deviceID int,
) (*objects.Interface, bool) {
	nbi.interfacesLock.Lock()
	defer nbi.interfacesLock.Unlock()

	iface, ifaceExists := nbi.interfacesIndexByDeviceIDAndName[deviceID][interfaceName]
	if !ifaceExists {
		return nil, false
	}
	return iface, true
}

func (nbi *NetboxInventory) GetContactAssignment(
	contentType constants.ContentType,
	objectID int,
	contactID int,
	roleID int,
) (*objects.ContactAssignment, bool) {
	nbi.contactAssignmentsLock.Lock()
	defer nbi.contactAssignmentsLock.Unlock()
	contactAssignment, contactAssignmentExists := nbi.contactAssignmentsIndex[contentType][objectID][contactID][roleID]
	if !contactAssignmentExists {
		return nil, false
	}
	return contactAssignment, true
}

func (nbi *NetboxInventory) GetInterfaceByID(interfaceID int) *objects.Interface {
	nbi.interfacesLock.Lock()
	defer nbi.interfacesLock.Unlock()
	return nbi.interfacesIndexByID[interfaceID]
}

func (nbi *NetboxInventory) GetVMInterfaceByID(vmInterfaceID int) *objects.VMInterface {
	nbi.vmInterfacesLock.Lock()
	defer nbi.vmInterfacesLock.Unlock()
	return nbi.vmInterfacesIndexByID[vmInterfaceID]
}

func (nbi *NetboxInventory) GetDeviceByID(deviceID int) *objects.Device {
	nbi.devicesLock.Lock()
	defer nbi.devicesLock.Unlock()
	return nbi.devicesIndexByID[deviceID]
}

func (nbi *NetboxInventory) GetDeviceBySerial(serial string) (*objects.Device, bool) {
	dev, ok, _ := nbi.GetUniqueDeviceBySerial(serial)
	return dev, ok
}

func (nbi *NetboxInventory) GetUniqueDeviceBySerial(serial string) (*objects.Device, bool, bool) {
	if serial == "" {
		return nil, false, false
	}
	nbi.devicesLock.Lock()
	defer nbi.devicesLock.Unlock()
	var matched *objects.Device
	for _, dev := range nbi.devicesIndexByID {
		if strings.EqualFold(dev.SerialNumber, serial) {
			if matched != nil {
				return nil, false, true
			}
			matched = dev
		}
	}
	if matched == nil {
		return nil, false, false
	}
	return matched, true, false
}

func (nbi *NetboxInventory) GetVirtualChassis(name string) (*objects.VirtualChassis, bool) {
	nbi.virtualChassisLock.Lock()
	defer nbi.virtualChassisLock.Unlock()
	vc, ok := nbi.virtualChassisIndexByName[name]
	if !ok {
		return nil, false
	}
	return vc, true
}

func (nbi *NetboxInventory) GetVirtualChassisByID(vcID int) (*objects.VirtualChassis, bool) {
	nbi.virtualChassisLock.Lock()
	defer nbi.virtualChassisLock.Unlock()
	vc, ok := nbi.virtualChassisIndexByID[vcID]
	if !ok {
		return nil, false
	}
	return vc, true
}

func (nbi *NetboxInventory) IsVirtualChassisSSOTManaged(vcID int) bool {
	nbi.virtualChassisLock.Lock()
	defer nbi.virtualChassisLock.Unlock()
	vc, ok := nbi.virtualChassisIndexByID[vcID]
	if !ok || vc == nil {
		return false
	}
	return nbi.isSSOTManaged(&vc.NetboxObject)
}

func (nbi *NetboxInventory) GetCableByTerminations(
	a, b []objects.CableTermination,
) (*objects.Cable, bool) {
	if len(a) == 0 || len(b) == 0 {
		return nil, false
	}
	key := cablePairKey(a, b)
	nbi.cablesLock.Lock()
	defer nbi.cablesLock.Unlock()
	cable, ok := nbi.cablesIndexByKey[key]
	if !ok {
		return nil, false
	}
	return cable, true
}

func (nbi *NetboxInventory) GetVMByID(vmID int) *objects.VM {
	nbi.vmsLock.Lock()
	defer nbi.vmsLock.Unlock()
	return nbi.vmsIndexByID[vmID]
}

func (nbi *NetboxInventory) GetVMInterfaceByVMIDAndName(vmID int, ifaceName string) *objects.VMInterface {
	nbi.vmInterfacesLock.Lock()
	defer nbi.vmInterfacesLock.Unlock()
	ifaces, ok := nbi.vmInterfacesIndexByVMIdAndName[vmID]
	if !ok {
		return nil
	}
	return ifaces[ifaceName]
}

func (nbi *NetboxInventory) GetIPAddressByAddress(ip string) *objects.IPAddress {
	nbi.ipAddressesLock.Lock()
	defer nbi.ipAddressesLock.Unlock()
	for _, objNames := range nbi.ipAddressesIndex {
		for _, ifaceNames := range objNames {
			for _, addresses := range ifaceNames {
				for addr, ipObj := range addresses {
					addrIP := addr
					if strings.HasPrefix(addrIP, "vrf") {
						if idx := strings.Index(addrIP, "/"); idx != -1 {
							addrIP = addrIP[idx+1:]
						}
					}
					if idx := strings.LastIndex(addrIP, "/"); idx != -1 {
						addrIP = addrIP[:idx]
					}
					if addrIP == ip {
						return ipObj
					}
				}
			}
		}
	}
	return nil
}

func (nbi *NetboxInventory) GetVRF(vrfName string) (*objects.VRF, bool) {
	nbi.vrfsLock.Lock()
	defer nbi.vrfsLock.Unlock()
	vrf, vrfExists := nbi.vrfsIndexByName[vrfName]
	if !vrfExists {
		return nil, false
	}
	return vrf, true
}
