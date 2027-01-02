package paloalto

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (pas *PaloAltoSource) syncDevice(nbi *inventory.NetboxInventory) error {
	deviceName := pas.SystemInfo["devicename"]
	if deviceName == "" {
		return fmt.Errorf("can't extract device name from system info")
	}
	var deviceSerialNumber string
	if !pas.SourceConfig.IgnoreSerialNumbers {
		deviceSerialNumber = pas.SystemInfo["serial"]
	}
	deviceModel := pas.SystemInfo["model"]
	if deviceModel == "" {
		pas.Logger.Warningf(
			pas.Ctx,
			"model field in system info is empty. Using fallback mechanism.",
		)
		deviceModel = constants.DefaultModel
	}
	deviceManufacturer, err := nbi.AddManufacturer(pas.Ctx, &objects.Manufacturer{
		Name: "Palo Alto",
		Slug: utils.Slugify("Palo Alto"),
	})
	if err != nil {
		return fmt.Errorf("failed adding manufacturer: %s", err)
	}
	deviceTypeStruct := &objects.DeviceType{
		Manufacturer: deviceManufacturer,
		Model:        deviceModel,
		Slug:         utils.Slugify(deviceManufacturer.Name + deviceModel),
	}
	deviceType, err := nbi.AddDeviceType(pas.Ctx, deviceTypeStruct)
	if err != nil {
		return fmt.Errorf("add device type %+v: %s", deviceTypeStruct, err)
	}

	deviceTenant, err := common.MatchHostToTenant(
		pas.Ctx,
		nbi,
		deviceName,
		pas.SourceConfig.HostTenantRelations,
	)
	if err != nil {
		return fmt.Errorf("match host %s to tenant: %s", deviceName, err)
	}

	var deviceRole *objects.DeviceRole
	if len(pas.SourceConfig.HostRoleRelations) > 0 {
		deviceRole, err = common.MatchHostToRole(
			pas.Ctx,
			nbi,
			deviceName,
			pas.SourceConfig.HostRoleRelations,
		)
		if err != nil {
			return fmt.Errorf("match host to role: %s", err)
		}
	}
	if deviceRole == nil {
		deviceRole, err = nbi.AddFirewallDeviceRole(pas.Ctx)
		if err != nil {
			return fmt.Errorf("add DeviceRole firewall: %s", err)
		}
	}
	deviceSite, err := common.MatchHostToSite(
		pas.Ctx,
		nbi,
		deviceName,
		pas.SourceConfig.HostSiteRelations,
	)
	if err != nil {
		return fmt.Errorf("match host to site: %s", err)
	}
	devicePlatformName := fmt.Sprintf("PAN-OS %s", pas.SystemInfo["sw-version"])
	platformStruct := &objects.Platform{
		Name:         devicePlatformName,
		Slug:         utils.Slugify(devicePlatformName),
		Manufacturer: deviceManufacturer,
	}
	devicePlatform, err := nbi.AddPlatform(pas.Ctx, platformStruct)
	if err != nil {
		return fmt.Errorf("add platform: %s", err)
	}
	deviceStruct := &objects.Device{
		NetboxObject: objects.NetboxObject{
			Tags: pas.GetSourceTags(),
		},
		Name:         deviceName,
		Site:         deviceSite,
		DeviceRole:   deviceRole,
		Status:       &objects.DeviceStatusActive,
		DeviceType:   deviceType,
		Tenant:       deviceTenant,
		Platform:     devicePlatform,
		SerialNumber: deviceSerialNumber,
	}

	deviceOpts := inventory.DeviceSyncOptions{
		MatchBySerial: !pas.SourceConfig.IgnoreSerialNumbers && deviceSerialNumber != "",
	}
	if pas.isHAEnabled() {
		var siteID int
		if deviceSite != nil {
			siteID = deviceSite.ID
		}
		if manualVC := pas.existingManualVirtualChassis(nbi, deviceName, siteID); manualVC != nil {
			pas.Logger.Debugf(
				pas.Ctx,
				"existing VirtualChassis %s (ID %d) is not managed by netbox-ssot; preserving manual Virtual Chassis",
				manualVC.Name,
				manualVC.ID,
			)
			pas.NBVirtualChassis = manualVC
			pas.usingManualVC = true
		} else {
			pas.usingManualVC = false
			nbVC, vcErr := pas.ensureVirtualChassis(nbi, deviceName, siteID, nil)
			if vcErr != nil {
				return fmt.Errorf("add virtual chassis: %w", vcErr)
			}
			pas.NBVirtualChassis = nbVC
			pas.reconcileExistingVCPositions(nbi, deviceName, siteID, nbVC.ID)
			deviceStruct.VirtualChassis = nbVC
			deviceStruct.VCPosition = pas.HAInfo.Local.VCPosition
			deviceStruct.VCPriority = pas.HAInfo.Local.Priority
		}
		if pas.HAInfo.Local.State != "" {
			deviceStruct.SetCustomField(constants.CustomFieldHAStateName, pas.HAInfo.Local.State)
		}
	} else if pas.isHAExplicitlyDisabled() {
		pas.usingManualVC = false
		deviceOpts.ClearVirtualChassis = true
	}

	NBDevice, err := nbi.AddDevice(pas.Ctx, deviceStruct, deviceOpts)
	if err != nil {
		return fmt.Errorf("add device: %s", err)
	}

	pas.NBFirewall = NBDevice
	return nil
}

func (pas *PaloAltoSource) syncInterfaces(nbi *inventory.NetboxInventory) error {
	lags := make(map[string]*objects.Interface, len(pas.AggregateIfaces))
	for _, iface := range pas.AggregateIfaces {
		if iface.Name == "" {
			pas.Logger.Debugf(pas.Ctx, "empty interface name. Skipping...")
			continue
		}
		if utils.FilterInterfaceName(iface.Name, pas.SourceConfig.InterfaceFilter) {
			pas.Logger.Debugf(
				pas.Ctx,
				"interface %s is filtered out with interface filter %s",
				iface.Name,
				pas.SourceConfig.InterfaceFilter,
			)
			continue
		}
		var vdcs []*objects.VirtualDeviceContext
		if vdc := pas.getVirtualDeviceContext(nbi, iface.Name); vdc != nil {
			vdcs = []*objects.VirtualDeviceContext{vdc}
		}
		lag, err := nbi.AddInterface(pas.Ctx, &objects.Interface{
			NetboxObject: objects.NetboxObject{
				Tags:        pas.GetSourceTags(),
				Description: iface.Comment,
			},
			Name:   iface.Name,
			Type:   &objects.LAGInterfaceType,
			Device: pas.NBFirewall,
			MTU:    iface.Mtu,
			Vdcs:   vdcs,
		})
		if err != nil {
			return fmt.Errorf("add aggregate interface %s: %w", iface.Name, err)
		}
		if (lag.Type != nil && lag.Type.Value == objects.LAGInterfaceType.Value) ||
			(nbi.DryRun && lag.Type == nil) {
			lags[iface.Name] = lag
		} else {
			pas.Logger.Warningf(
				pas.Ctx,
				"aggregate interface %s exists in NetBox with non-LAG type; skipping LAG membership assignment",
				iface.Name,
			)
		}
		pas.syncDataplaneIPs(nbi, lag, iface.StaticIps, nil)
		if err := pas.syncSubInterfaces(nbi, iface.Name, lag); err != nil {
			return err
		}
	}

	for _, iface := range pas.Ifaces {
		if iface.Name == "" {
			pas.Logger.Debugf(pas.Ctx, "empty interface name. Skipping...")
			continue
		}
		if utils.FilterInterfaceName(iface.Name, pas.SourceConfig.InterfaceFilter) {
			pas.Logger.Debugf(
				pas.Ctx,
				"interface %s is filtered out with interface filter %s",
				iface.Name,
				pas.SourceConfig.InterfaceFilter,
			)
			continue
		}
		var ifaceLinkSpeed objects.InterfaceSpeed
		ifaceType := &objects.OtherInterfaceType
		if iface.LinkSpeed != "" {
			speed, _ := strconv.Atoi(iface.LinkSpeed)
			ifaceLinkSpeed = objects.InterfaceSpeed(speed)
			if _, ok := objects.IfaceSpeed2IfaceType[objects.InterfaceSpeed(speed)]; ok {
				ifaceType = objects.IfaceSpeed2IfaceType[objects.InterfaceSpeed(speed)]
			}
		}
		ifaceDuplex := paloAltoLinkDuplexToNetbox(iface.LinkDuplex)
		if ifaceDuplex == nil && iface.LinkDuplex != "" {
			pas.Logger.Debugf(pas.Ctx, "not implemented duplex value %s", iface.LinkDuplex)
		}

		var ifaceVdcs []*objects.VirtualDeviceContext
		if vdc := pas.getVirtualDeviceContext(nbi, iface.Name); vdc != nil {
			ifaceVdcs = []*objects.VirtualDeviceContext{vdc}
		}
		nbIface, err := nbi.AddInterface(pas.Ctx, &objects.Interface{
			NetboxObject: objects.NetboxObject{
				Tags:        pas.GetSourceTags(),
				Description: iface.Comment,
			},
			Name:   iface.Name,
			Type:   ifaceType,
			Duplex: ifaceDuplex,
			LAG:    lags[iface.AggregateGroup],
			Device: pas.NBFirewall,
			MTU:    iface.Mtu,
			Speed:  ifaceLinkSpeed,
			Vdcs:   ifaceVdcs,
		}, inventory.InterfaceSyncOptions{ClearLAG: iface.AggregateGroup == ""})
		if err != nil {
			return fmt.Errorf("add interface %s", err)
		}

		pas.syncDataplaneIPs(nbi, nbIface, iface.StaticIps, nil)
		if err := pas.syncSubInterfaces(nbi, iface.Name, nbIface); err != nil {
			return err
		}
	}
	return nil
}

func (pas *PaloAltoSource) syncSubInterfaces(
	nbi *inventory.NetboxInventory,
	name string,
	nbIface *objects.Interface,
) error {
	for _, subIface := range pas.Iface2SubIfaces[name] {
		subIfaceName := subIface.Name
		if subIfaceName == "" {
			pas.Logger.Debugf(pas.Ctx, "empty interface name. Skipping...")
			continue
		}
		if utils.FilterInterfaceName(subIfaceName, pas.SourceConfig.InterfaceFilter) {
			pas.Logger.Debugf(
				pas.Ctx,
				"interface %s is filtered out with interface filter %s",
				subIfaceName,
				pas.SourceConfig.InterfaceFilter,
			)
			continue
		}
		var subIfaceVlan *objects.Vlan
		subIfaceVlans := []*objects.Vlan{}
		var subifaceMode *objects.InterfaceMode
		if subIface.Tag != 0 {
			vlanName := fmt.Sprintf("Vlan%d", subIface.Tag)
			vlanSite, err := common.MatchVlanToSite(
				pas.Ctx,
				nbi,
				vlanName,
				pas.SourceConfig.VlanSiteRelations,
			)
			if err != nil {
				return fmt.Errorf("match vlan to site: %s", err)
			}
			vlanGroup, err := common.MatchVlanToGroup(
				pas.Ctx,
				nbi,
				vlanName,
				vlanSite,
				pas.SourceConfig.VlanGroupRelations,
				pas.SourceConfig.VlanGroupSiteRelations,
				"",
			)
			if err != nil {
				return fmt.Errorf("match vlan to group: %s", err)
			}
			vlanTenant, err := common.MatchVlanToTenant(
				pas.Ctx,
				nbi,
				vlanName,
				pas.SourceConfig.VlanTenantRelations,
			)
			if err != nil {
				return fmt.Errorf("match vlan to tenant: %s", err)
			}
			vlanStruct := &objects.Vlan{
				NetboxObject: objects.NetboxObject{
					Tags:        pas.GetSourceTags(),
					Description: subIface.Comment,
				},
				Status: &objects.VlanStatusActive,
				Name:   fmt.Sprintf("Vlan%d", subIface.Tag),
				Vid:    subIface.Tag,
				Site:   vlanSite,
				Tenant: vlanTenant,
				Group:  vlanGroup,
			}
			subIfaceVlan, err = nbi.AddVlan(pas.Ctx, vlanStruct)
			if err != nil {
				return fmt.Errorf("add vlan %+v: %s", vlanStruct, err)
			}
			subIfaceVlans = append(subIfaceVlans, subIfaceVlan)
			subifaceMode = &objects.InterfaceModeTagged
		}
		var vdcs []*objects.VirtualDeviceContext
		if vdc := pas.getVirtualDeviceContext(nbi, subIfaceName); vdc != nil {
			vdcs = []*objects.VirtualDeviceContext{vdc}
		}
		interfaceStruct := &objects.Interface{
			NetboxObject: objects.NetboxObject{
				Tags:        pas.GetSourceTags(),
				Description: subIface.Comment,
			},
			Name:            subIface.Name,
			Type:            &objects.VirtualInterfaceType,
			Device:          pas.NBFirewall,
			Mode:            subifaceMode,
			TaggedVlans:     subIfaceVlans,
			ParentInterface: nbIface,
			MTU:             subIface.Mtu,
			Vdcs:            vdcs,
		}
		nbSubIface, err := nbi.AddInterface(pas.Ctx, interfaceStruct)
		if err != nil {
			return fmt.Errorf("add subinterface +%v: %s", interfaceStruct, err)
		}
		pas.syncDataplaneIPs(nbi, nbSubIface, subIface.StaticIps, subIfaceVlan)
	}
	return nil
}

func (pas *PaloAltoSource) syncDataplaneIPs(
	nbi *inventory.NetboxInventory,
	nbIface *objects.Interface,
	ips []string,
	prefixVlan *objects.Vlan,
) {
	if len(ips) == 0 {
		return
	}
	if pas.shouldSyncDataplaneIPs() {
		pas.syncIPs(nbi, nbIface, ips, prefixVlan)
		return
	}
	pas.Logger.Debugf(
		pas.Ctx,
		"skipping dataplane IP sync on %s (ha_state=%s); retaining existing IPs on interface %s",
		pas.NBFirewall.Name,
		pas.HAInfo.Local.State,
		nbIface.Name,
	)
	nbi.RetainInterfaceIPs(pas.NBFirewall, nbIface, ips)
}

func (pas *PaloAltoSource) syncIPs(
	nbi *inventory.NetboxInventory,
	nbIface *objects.Interface,
	ips []string,
	prefixVlan *objects.Vlan,
) {
	for _, ipAddress := range ips {
		if utils.IsPermittedIPAddress(
			ipAddress,
			pas.SourceConfig.PermittedSubnets,
			pas.SourceConfig.IgnoredSubnets,
		) {
			ipVRF, err := common.MatchIPToVRF(pas.Ctx, nbi, ipAddress, pas.SourceConfig.IPVrfRelations)
			if err != nil {
				pas.Logger.Warningf(pas.Ctx, "match ip to vrf for %s: %s", ipAddress, err)
			}
			dnsName := utils.ReverseLookup(ipAddress)
			_, err = nbi.AddIPAddress(pas.Ctx, &objects.IPAddress{
				NetboxObject: objects.NetboxObject{
					Tags: pas.GetSourceTags(),
					CustomFields: map[string]interface{}{
						constants.CustomFieldArpEntryName: false,
					},
				},
				Address:            ipAddress,
				AssignedObjectID:   nbIface.ID,
				DNSName:            dnsName,
				AssignedObjectType: constants.ContentTypeDcimInterface,
				VRF:                ipVRF,
			})
			if err != nil {
				pas.Logger.Errorf(
					pas.Ctx,
					"adding ip address %s failed with error: %s",
					ipAddress,
					err,
				)
				continue
			}
			prefix, _, err := utils.GetPrefixAndMaskFromIPAddress(ipAddress)
			if err != nil {
				pas.Logger.Warningf(pas.Ctx, "extract prefix from address: %s", err)
			} else if !utils.IsHostPrefix(prefix) {
				var prefixTenant *objects.Tenant
				if prefixVlan != nil {
					prefixTenant = prefixVlan.Tenant
				}
				prefixStruct := &objects.Prefix{
					Prefix: prefix,
					Tenant: prefixTenant,
					Vlan:   prefixVlan,
					VRF:    ipVRF,
				}
				_, err = nbi.AddPrefix(pas.Ctx, prefixStruct)
				if err != nil {
					pas.Logger.Errorf(pas.Ctx, "adding prefix %+v: %s", prefixStruct, err)
				}
			}
		}
	}
}

func (pas *PaloAltoSource) syncSecurityZones(nbi *inventory.NetboxInventory) error {
	for _, securityZone := range pas.SecurityZones {
		virtualDeviceContextStruct := &objects.VirtualDeviceContext{
			NetboxObject: objects.NetboxObject{
				Tags: pas.GetSourceTags(),
			},
			Name:   securityZone.Name,
			Device: pas.NBFirewall,
			Status: &objects.VDCStatusActive,
		}
		_, err := nbi.AddVirtualDeviceContext(pas.Ctx, virtualDeviceContextStruct)
		if err != nil {
			return fmt.Errorf("add VirtualDeviceContext %+v: %s", virtualDeviceContextStruct, err)
		}
	}
	return nil
}

func (pas *PaloAltoSource) getVirtualDeviceContext(
	nbi *inventory.NetboxInventory,
	ifaceName string,
) *objects.VirtualDeviceContext {
	var virtualDeviceContext *objects.VirtualDeviceContext
	zoneName := pas.Iface2SecurityZone[ifaceName]
	if vdc, ok := nbi.GetVirtualDeviceContext(zoneName, pas.NBFirewall.ID); ok {
		virtualDeviceContext = vdc
	}
	return virtualDeviceContext
}

func (pas *PaloAltoSource) syncArpTable(nbi *inventory.NetboxInventory) error {
	if !pas.SourceConfig.CollectArpData {
		pas.Logger.Info(pas.Ctx, "skipping collecting of arp data")
		return nil
	}

	arpTag, err := nbi.AddTag(pas.Ctx, &objects.Tag{
		Name:        constants.DefaultArpTagName,
		Slug:        utils.Slugify(constants.DefaultArpTagName),
		Color:       constants.DefaultArpTagColor,
		Description: "tag created for ip's collected from arp table",
	})
	if err != nil {
		return fmt.Errorf("add tag: %s", err)
	}

	const maxGoroutines = 100
	guard := make(chan struct{}, maxGoroutines)
	errChan := make(chan error, len(pas.ArpData))
	var wg sync.WaitGroup

	for _, entry := range pas.ArpData {
		if entry.MAC != "(incomplete)" {
			guard <- struct{}{}
			wg.Add(1)

			go func(entry ArpEntry) {
				defer wg.Done()
				defer func() { <-guard }()

				err := pas.syncArpEntry(nbi, entry, arpTag)
				if err != nil {
					errChan <- err
				}
			}(entry)
		}
	}

	wg.Wait()
	close(errChan)
	close(guard)

	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

func (pas *PaloAltoSource) syncArpEntry(
	nbi *inventory.NetboxInventory,
	entry ArpEntry,
	arpTag *objects.Tag,
) error {
	if utils.IsPermittedIPAddress(
		entry.IP,
		pas.SourceConfig.PermittedSubnets,
		pas.SourceConfig.IgnoredSubnets,
	) {
		newTags := pas.GetSourceTags()
		newTags = append(newTags, arpTag)
		currentTime := time.Now()
		dnsName := utils.ReverseLookup(entry.IP)
		defaultMask := 32
		addressWithMask := fmt.Sprintf("%s/%d", entry.IP, defaultMask)

		ipVRF, err := common.MatchIPToVRF(pas.Ctx, nbi, addressWithMask, pas.SourceConfig.IPVrfRelations)
		if err != nil {
			pas.Logger.Warningf(pas.Ctx, "match ip to vrf for %s: %s", addressWithMask, err)
		}

		ipAddressStruct := &objects.IPAddress{
			NetboxObject: objects.NetboxObject{
				Tags:        newTags,
				Description: fmt.Sprintf("IP collected from %s arp table", pas.SourceConfig.Name),
				CustomFields: map[string]interface{}{
					constants.CustomFieldOrphanLastSeenName: currentTime.Format(
						constants.CustomFieldOrphanLastSeenFormat,
					),
					constants.CustomFieldArpEntryName: true,
				},
			},
			Address: addressWithMask,
			DNSName: dnsName,
			Status:  &objects.IPAddressStatusActive,
			VRF:     ipVRF,
		}
		_, err = nbi.AddIPAddress(pas.Ctx, ipAddressStruct)
		if err != nil {
			return fmt.Errorf("add arp ip address: %s", err)
		}
	}
	return nil
}

func paloAltoLinkDuplexToNetbox(linkDuplex string) *objects.InterfaceDuplex {
	switch linkDuplex {
	case "full":
		return &objects.DuplexFull
	case "auto":
		return &objects.DuplexAuto
	case "half":
		return &objects.DuplexHalf
	default:
		return nil
	}
}
