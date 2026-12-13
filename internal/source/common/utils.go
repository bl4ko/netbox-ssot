package common

import (
	"context"
	"fmt"
	"net/netip"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func MatchClusterToTenant(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	clusterName string,
	clusterTenantRelations utils.RegexRelations,
) (*objects.Tenant, error) {
	if clusterTenantRelations == nil {
		return nil, nil
	}
	tenantName, err := utils.MatchStringToValue(clusterName, clusterTenantRelations)
	if err != nil {
		return nil, fmt.Errorf("matching cluster to tenant: %s", err)
	}
	if tenantName != "" {
		tenant, ok := nbi.GetTenant(tenantName)
		if !ok {
			tenant, err := nbi.AddTenant(ctx, &objects.Tenant{
				Name: tenantName,
				Slug: utils.Slugify(tenantName),
			})
			if err != nil {
				return nil, fmt.Errorf("add new tenant: %s", err)
			}
			return tenant, nil
		}
		return tenant, nil
	}
	return nil, nil
}

func MatchClusterToSite(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	clusterName string,
	clusterSiteRelations utils.RegexRelations,
) (*objects.Site, error) {
	if clusterSiteRelations == nil {
		return nil, nil
	}
	siteName, err := utils.MatchStringToValue(clusterName, clusterSiteRelations)
	if err != nil {
		return nil, fmt.Errorf("matching cluster to tenant: %s", err)
	}
	if siteName != "" {
		site, ok := nbi.GetSite(siteName)
		if !ok {
			newSite, err := nbi.AddSite(ctx, &objects.Site{
				Name: siteName,
				Slug: utils.Slugify(siteName),
			})
			if err != nil {
				return nil, fmt.Errorf("add new site: %s", err)
			}
			return newSite, nil
		}
		return site, nil
	}
	return nil, nil
}

func MatchVlanToGroup(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	vlanName string,
	vlanSite *objects.Site,
	vlanGroupRelations utils.RegexRelations,
	vlanGroupSiteRelations utils.RegexRelations,
	defaultGroupName string,
) (*objects.VlanGroup, error) {
	createFallbackGroup := func() (*objects.VlanGroup, error) {
		if defaultGroupName != "" {
			vlanGroup, err := nbi.AddVlanGroup(ctx, &objects.VlanGroup{
				Name:      defaultGroupName,
				Slug:      utils.Slugify(defaultGroupName),
				VidRanges: []objects.VidRange{{constants.DefaultVID, constants.MaxVID}},
			})
			if err != nil {
				return nil, fmt.Errorf("add vlan group %s: %s", defaultGroupName, err)
			}
			return vlanGroup, nil
		}
		vlanGroup, err := nbi.CreateDefaultVlanGroupForVlan(ctx, vlanSite)
		if err != nil {
			return nil, fmt.Errorf("create default vlan group for vlan %s: %s", vlanName, err)
		}
		return vlanGroup, nil
	}

	if vlanGroupRelations == nil {
		return createFallbackGroup()
	}
	vlanGroupName, err := utils.MatchStringToValue(vlanName, vlanGroupRelations)
	if err != nil {
		return nil, fmt.Errorf("matching vlan to group: %s", err)
	}
	var vlanGroupSite *objects.Site
	if vlanGroupSiteRelations != nil {
		siteName, err := utils.MatchStringToValue(vlanName, vlanGroupSiteRelations)
		if err != nil {
			return nil, fmt.Errorf("matching vlan to site: %s", err)
		}
		if siteName != "" {
			vlanGroupSite, err = nbi.AddSite(ctx, &objects.Site{
				Name: siteName,
				Slug: utils.Slugify(siteName),
			})
			if err != nil {
				return nil, fmt.Errorf("add site: %s", err)
			}
		}
	}

	if vlanGroupName != "" {
		vlanGroup := &objects.VlanGroup{
			Name:      vlanGroupName,
			Slug:      utils.Slugify(vlanGroupName),
			VidRanges: []objects.VidRange{{constants.DefaultVID, constants.MaxVID}},
		}
		if vlanGroupSite != nil {
			vlanGroup.ScopeType = constants.ContentTypeDcimSite
			vlanGroup.ScopeID = vlanGroupSite.ID
		}
		vlanGroup, err := nbi.AddVlanGroup(ctx, vlanGroup)
		if err != nil {
			return nil, fmt.Errorf("add vlan group %+v: %s", vlanGroup, err)
		}
		return vlanGroup, nil
	}

	return createFallbackGroup()
}

func MatchVlanToTenant(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	vlanName string,
	vlanTenantRelations utils.RegexRelations,
) (*objects.Tenant, error) {
	if vlanTenantRelations == nil {
		return nil, nil
	}
	tenantName, err := utils.MatchStringToValue(vlanName, vlanTenantRelations)
	if err != nil {
		return nil, fmt.Errorf("matching vlan to tenant: %s", err)
	}
	if tenantName != "" {
		tenant, ok := nbi.GetTenant(tenantName)
		if !ok {
			tenant, err := nbi.AddTenant(ctx, &objects.Tenant{
				Name: tenantName,
				Slug: utils.Slugify(tenantName),
			})
			if err != nil {
				return nil, fmt.Errorf("add new tenant: %s", err)
			}
			return tenant, nil
		}
		return tenant, nil
	}

	return nil, nil
}

func MatchVlanToSite(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	vlanName string,
	vlanSiteRelations utils.RegexRelations,
) (*objects.Site, error) {
	if vlanSiteRelations == nil {
		return nil, nil
	}
	siteName, err := utils.MatchStringToValue(vlanName, vlanSiteRelations)
	if err != nil {
		return nil, fmt.Errorf("matching vlan to site: %s", err)
	}
	if siteName != "" {
		site, ok := nbi.GetSite(siteName)
		if !ok {
			newSite, err := nbi.AddSite(ctx, &objects.Site{
				Name: siteName,
				Slug: utils.Slugify(siteName),
			})
			if err != nil {
				return nil, fmt.Errorf("add new site: %s", err)
			}
			return newSite, nil
		}
		return site, nil
	}
	return nil, nil
}

func MatchHostToSite(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	hostName string,
	hostSiteRelations utils.RegexRelations,
) (*objects.Site, error) {
	if hostSiteRelations == nil {
		return nil, nil
	}
	siteName, err := utils.MatchStringToValue(hostName, hostSiteRelations)
	if err != nil {
		return nil, fmt.Errorf("matching host to site: %s", err)
	}
	if siteName != "" {
		newSite, err := nbi.AddSite(ctx, &objects.Site{
			Name: siteName,
			Slug: utils.Slugify(siteName),
		})
		if err != nil {
			return nil, fmt.Errorf("add new site: %s", err)
		}
		return newSite, nil
	}
	site, _ := nbi.GetSite(constants.DefaultSite)
	return site, nil
}

func MatchHostToTenant(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	hostName string,
	hostTenantRelations utils.RegexRelations,
) (*objects.Tenant, error) {
	if hostTenantRelations == nil {
		return nil, nil
	}
	tenantName, err := utils.MatchStringToValue(hostName, hostTenantRelations)
	if err != nil {
		return nil, fmt.Errorf("matching host to tenant: %s", err)
	}
	if tenantName != "" {
		tenant, err := nbi.AddTenant(ctx, &objects.Tenant{
			Name: tenantName,
			Slug: utils.Slugify(tenantName),
		})
		if err != nil {
			return nil, fmt.Errorf("add new tenant: %s", err)
		}
		return tenant, nil
	}
	return nil, nil
}

func MatchHostToRole(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	hostName string,
	hostRoleRelations utils.RegexRelations,
) (*objects.DeviceRole, error) {
	if hostRoleRelations == nil {
		return nil, nil
	}
	roleName, err := utils.MatchStringToValue(hostName, hostRoleRelations)
	if err != nil {
		return nil, fmt.Errorf("matching host to role: %s", err)
	}
	if roleName != "" {
		role, err := nbi.AddDeviceRole(ctx, &objects.DeviceRole{
			Name: roleName,
			Slug: utils.Slugify(roleName),
		})
		if err != nil {
			return nil, fmt.Errorf("add new host role: %s", err)
		}
		return role, nil
	}
	return nil, nil
}

func MatchVMToTenant(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	vmName string,
	vmTenantRelations utils.RegexRelations,
) (*objects.Tenant, error) {
	if vmTenantRelations == nil {
		return nil, nil
	}
	tenantName, err := utils.MatchStringToValue(vmName, vmTenantRelations)
	if err != nil {
		return nil, fmt.Errorf("matching vm to tenant: %s", err)
	}
	if tenantName != "" {
		site, ok := nbi.GetTenant(tenantName)
		if !ok {
			tenant, err := nbi.AddTenant(ctx, &objects.Tenant{
				Name: tenantName,
				Slug: utils.Slugify(tenantName),
			})
			if err != nil {
				return nil, fmt.Errorf("add new tenant: %s", err)
			}
			return tenant, nil
		}
		return site, nil
	}
	return nil, nil
}

func MatchVMToRole(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	vmName string,
	vmRoleRelations utils.RegexRelations,
) (*objects.DeviceRole, error) {
	if vmRoleRelations == nil {
		return nil, nil
	}
	roleName, err := utils.MatchStringToValue(vmName, vmRoleRelations)
	if err != nil {
		return nil, fmt.Errorf("matching vm to role: %s", err)
	}
	if roleName != "" {
		role, err := nbi.AddDeviceRole(ctx, &objects.DeviceRole{
			Name: roleName,
			Slug: utils.Slugify(roleName),
		})
		if err != nil {
			return nil, fmt.Errorf("add new vm role: %s", err)
		}
		return role, nil
	}
	return nil, nil
}

func CreateMACAddressForObjectType(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	mac string,
	targetInterface objects.MACAddressOwner,
) (*objects.MACAddress, error) {
	macAddress := &objects.MACAddress{
		MAC:                mac,
		AssignedObjectType: targetInterface.GetObjectType(),
		AssignedObjectID:   targetInterface.GetID(),
	}
	nbMACAddress, err := nbi.AddMACAddress(ctx, macAddress)
	if err != nil {
		return nil, fmt.Errorf(
			"add mac address %+v for interface %+v: %s",
			macAddress,
			targetInterface,
			err,
		)
	}
	return nbMACAddress, nil
}

func SelectPrimaryIPs(
	ipv4Addresses []*objects.IPAddress,
	ipv6Addresses []*objects.IPAddress,
	defaultGatewayIPv4 string,
	defaultGatewayIPv6 string,
	permittedSubnets []string,
	ignoredSubnets []string,
) (*objects.IPAddress, *objects.IPAddress) {
	return selectPrimaryIP(ipv4Addresses, defaultGatewayIPv4, permittedSubnets, ignoredSubnets),
		selectPrimaryIP(ipv6Addresses, defaultGatewayIPv6, permittedSubnets, ignoredSubnets)
}

func selectPrimaryIP(
	addresses []*objects.IPAddress,
	defaultGateway string,
	permittedSubnets []string,
	ignoredSubnets []string,
) *objects.IPAddress {
	var best *objects.IPAddress
	bestScore := -1
	for _, addr := range addresses {
		if addr == nil || !utils.IsPermittedIPAddress(addr.Address, permittedSubnets, ignoredSubnets) {
			continue
		}
		ip, err := parseIPAddr(addr.Address)
		if err != nil || ip.IsLoopback() || ip.IsUnspecified() ||
			ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			continue
		}
		score := 0
		if defaultGateway != "" && utils.SubnetContainsIPAddress(defaultGateway, addr.Address) {
			score += 2
		}
		if addr.Status == nil || *addr.Status != objects.IPAddressStatusDeprecated {
			score++
		}
		if score > bestScore {
			best = addr
			bestScore = score
		}
	}
	return best
}

func parseIPAddr(address string) (netip.Addr, error) {
	cleaned := utils.RemoveZoneIndexFromIPAddress(address)
	if idx := strings.Index(cleaned, "/"); idx != -1 {
		cleaned = cleaned[:idx]
	}
	return netip.ParseAddr(cleaned)
}

func SetPrimaryIPAddressForObject(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	targetObject objects.IPAddressOwner,
	ipv4 *objects.IPAddress,
	ipv6 *objects.IPAddress,
) error {
	switch targetObject := targetObject.(type) {
	case *objects.Device:
		deviceCopy := *targetObject
		deviceCopy.PrimaryIPv4 = ipv4
		deviceCopy.PrimaryIPv6 = ipv6
		_, err := nbi.AddDevice(ctx, &deviceCopy)
		if err != nil {
			return fmt.Errorf("set primary ip for device %+v: %s", deviceCopy, err)
		}
	case *objects.VM:
		vmCopy := *targetObject
		vmCopy.PrimaryIPv4 = ipv4
		vmCopy.PrimaryIPv6 = ipv6
		_, err := nbi.AddVM(ctx, &vmCopy)
		if err != nil {
			return fmt.Errorf("set primary ip for vm %+v: %s", vmCopy, err)
		}
	}
	return nil
}

func SetPrimaryMACForInterface(
	ctx context.Context,
	nbi *inventory.NetboxInventory,
	targetInterface objects.MACAddressOwner,
	mac *objects.MACAddress,
) error {
	switch targetInterface := targetInterface.(type) {
	case *objects.Interface:
		interfaceCopy := *targetInterface
		interfaceCopy.PrimaryMACAddress = mac
		_, err := nbi.AddInterface(ctx, &interfaceCopy)
		if err != nil {
			return fmt.Errorf("set primary mac for interface %+v: %s", interfaceCopy, err)
		}
	case *objects.VMInterface:
		vmInterfaceCopy := *targetInterface
		vmInterfaceCopy.PrimaryMACAddress = mac
		_, err := nbi.AddVMInterface(ctx, &vmInterfaceCopy)
		if err != nil {
			return fmt.Errorf("set primary mac for interface %+v: %s", vmInterfaceCopy, err)
		}
	}
	return nil
}

func MatchIPToVRF(
	_ context.Context,
	nbi *inventory.NetboxInventory,
	ipAddress string,
	ipVrfRelations utils.RegexRelations,
) (*objects.VRF, error) {
	if ipVrfRelations == nil {
		return nil, nil
	}
	ip := ipAddress
	if idx := strings.Index(ipAddress, "/"); idx != -1 {
		ip = ipAddress[:idx]
	}
	vrfName, err := utils.MatchStringToValue(ip, ipVrfRelations)
	if err != nil {
		return nil, fmt.Errorf("matching ip to vrf: %s", err)
	}
	if vrfName != "" {
		vrf, ok := nbi.GetVRF(vrfName)
		if !ok {
			return nil, fmt.Errorf(
				"VRF %q not found in NetBox: create it manually before syncing",
				vrfName,
			)
		}
		return vrf, nil
	}
	return nil, nil
}
