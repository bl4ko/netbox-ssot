package proxmox

import (
	"fmt"
	"math"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/luthermonson/go-proxmox"
)

func clampUint64ToInt[T ~uint64](v T) int {
	u := uint64(v)
	if u > math.MaxInt {
		return math.MaxInt
	}
	return int(u)
}

func parseDiskSizeMiB(item string) int {
	if !strings.Contains(item, "size") {
		return 0
	}
	_, value, ok := strings.Cut(item, "=")
	if !ok {
		return 0
	}
	switch {
	case strings.HasSuffix(value, "G"):
		size, _ := strconv.Atoi(strings.TrimSuffix(value, "G"))
		return size * constants.KB
	case strings.HasSuffix(value, "T"):
		size, _ := strconv.Atoi(strings.TrimSuffix(value, "T"))
		return size * constants.MB
	}
	return 0
}

func (ps *ProxmoxSource) syncCluster(nbi *inventory.NetboxInventory) error {
	var clusterScopeType constants.ContentType
	var clusterScopeID int

	clusterSite, err := common.MatchClusterToSite(
		ps.Ctx,
		nbi,
		ps.Cluster.Name,
		ps.SourceConfig.ClusterSiteRelations,
	)
	if err != nil {
		return err
	}

	if clusterSite != nil {
		clusterScopeType = constants.ContentTypeDcimSite
		clusterScopeID = clusterSite.ID
	}

	clusterTenant, err := common.MatchClusterToTenant(
		ps.Ctx,
		nbi,
		ps.Cluster.Name,
		ps.SourceConfig.ClusterTenantRelations,
	)
	if err != nil {
		return err
	}

	clusterTypeStruct := &objects.ClusterType{
		NetboxObject: objects.NetboxObject{
			Tags: []*objects.Tag{ps.SourceTypeTag},
		},
		Name: "Proxmox",
		Slug: utils.Slugify("Proxmox"),
	}

	clusterType, err := nbi.AddClusterType(ps.Ctx, clusterTypeStruct)
	if err != nil {
		return fmt.Errorf("add cluster type %+v: %s", clusterTypeStruct, err)
	}

	if ps.Cluster.Name == "" {
		ps.Cluster.Name = ps.SourceConfig.Name
	}

	clusterStruct := &objects.Cluster{
		NetboxObject: objects.NetboxObject{
			Tags: ps.GetSourceTags(),
		},
		Name:      ps.Cluster.Name,
		Type:      clusterType,
		ScopeType: clusterScopeType,
		ScopeID:   clusterScopeID,
		Tenant:    clusterTenant,
	}

	nbCluster, err := nbi.AddCluster(ps.Ctx, clusterStruct)
	if err != nil {
		return fmt.Errorf("add cluster %+v: %s", clusterStruct, err)
	}

	ps.NetboxCluster = nbCluster
	return nil
}

func (ps *ProxmoxSource) syncNodes(nbi *inventory.NetboxInventory) error {
	ps.NetboxNodes = make(map[string]*objects.Device, len(ps.Nodes))

	for _, node := range ps.Nodes {
		var hostSite *objects.Site

		if ps.SourceConfig.AssignDomainName != "" {
			node.Name += ps.SourceConfig.AssignDomainName
		}

		if ps.NetboxCluster.ScopeType == constants.ContentTypeDcimSite {
			hostSite = nbi.GetSiteByID(ps.NetboxCluster.ScopeID)
		}

		var err error
		if hostSite == nil {
			hostSite, err = common.MatchHostToSite(
				ps.Ctx,
				nbi,
				node.Name,
				ps.SourceConfig.HostSiteRelations,
			)
			if err != nil {
				return fmt.Errorf("match host to site: %s", err)
			}
		}

		hostTenant, err := common.MatchHostToTenant(
			ps.Ctx,
			nbi,
			node.Name,
			ps.SourceConfig.HostTenantRelations,
		)
		if err != nil {
			return fmt.Errorf("match host to tenant: %s", err)
		}

		manufacturerStruct := &objects.Manufacturer{
			NetboxObject: objects.NetboxObject{
				Description: constants.DefaultManufacturerDescription,
			},
			Name: constants.DefaultManufacturer,
			Slug: utils.Slugify(constants.DefaultManufacturer),
		}
		hostManufacturer, err := nbi.AddManufacturer(ps.Ctx, manufacturerStruct)
		if err != nil {
			return fmt.Errorf("adding host manufacturer %+v: %s", manufacturerStruct, err)
		}

		deviceTypeStruct := &objects.DeviceType{
			NetboxObject: objects.NetboxObject{
				Description: constants.DefaultDeviceTypeDescription,
			},
			Manufacturer: hostManufacturer,
			Model:        constants.DefaultModel,
			Slug:         utils.Slugify(hostManufacturer.Name + constants.DefaultModel),
		}
		hostDeviceType, err := nbi.AddDeviceType(ps.Ctx, deviceTypeStruct)
		if err != nil {
			return fmt.Errorf("adding host device type %+v: %s", deviceTypeStruct, err)
		}

		var hostRole *objects.DeviceRole
		if len(ps.SourceConfig.HostRoleRelations) > 0 {
			hostRole, err = common.MatchHostToRole(
				ps.Ctx,
				nbi,
				node.Name,
				ps.SourceConfig.HostRoleRelations,
			)
			if err != nil {
				return fmt.Errorf("match host to role: %s", err)
			}
		}
		if hostRole == nil {
			hostRole, err = nbi.AddServerDeviceRole(ps.Ctx)
			if err != nil {
				return fmt.Errorf("add server device role %s", err)
			}
		}

		deviceTags := ps.GetSourceTags()
		deviceTags = append(deviceTags, nbi.IgnoreDeviceTypeTag)

		nbHost, err := nbi.AddDevice(ps.Ctx, &objects.Device{
			NetboxObject: objects.NetboxObject{
				Tags: deviceTags,
				CustomFields: map[string]interface{}{
					constants.CustomFieldHostCPUCoresName: fmt.Sprintf("%d", node.CPUInfo.CPUs),
					constants.CustomFieldHostMemoryName: fmt.Sprintf(
						"%d GiB",
						node.Memory.Total/constants.GiB,
					),
				},
			},
			Name:       node.Name,
			DeviceRole: hostRole,
			Site:       hostSite,
			Tenant:     hostTenant,
			Cluster:    ps.NetboxCluster,
			DeviceType: hostDeviceType,
		})
		if err != nil {
			return fmt.Errorf("add device: %s", err)
		}
		ps.NetboxNodes[node.Name] = nbHost

		err = ps.syncNodeNetworks(nbi, node)
		if err != nil {
			return fmt.Errorf("sync node networks: %s", err)
		}
	}
	return nil
}

func proxmoxIfaceTypeToNetboxType(ifaceType string) *objects.InterfaceType {
	switch ifaceType {
	case "bridge", "OVSBridge":
		return &objects.BridgeInterfaceType
	case "bond", "OVSBond":
		return &objects.LAGInterfaceType
	case "vlan", "alias", "OVSIntPort", "vnet":
		return &objects.VirtualInterfaceType
	default:
		return &objects.OtherInterfaceType
	}
}

func (ps *ProxmoxSource) getNodeIfaceVlans(
	nbi *inventory.NetboxInventory,
	nodeNetwork *proxmox.NodeNetwork,
	nodeSite *objects.Site,
) (*objects.InterfaceMode, []*objects.Vlan, error) {
	if nodeNetwork.BridgeVLANAware == 1 {
		return &objects.InterfaceModeTaggedAll, nil, nil
	}
	if nodeNetwork.VLANID == "" {
		return nil, nil, nil
	}
	vid, err := strconv.Atoi(nodeNetwork.VLANID)
	if err != nil {
		return nil, nil, fmt.Errorf("parse vlan id: %s", err)
	}
	vlanSite, err := common.MatchVlanToSite(ps.Ctx, nbi, nodeNetwork.Iface, ps.SourceConfig.VlanSiteRelations)
	if err != nil {
		return nil, nil, fmt.Errorf("match vlan to site: %s", err)
	}
	vlanGroup, err := common.MatchVlanToGroup(
		ps.Ctx,
		nbi,
		nodeNetwork.Iface,
		vlanSite,
		ps.SourceConfig.VlanGroupRelations,
		ps.SourceConfig.VlanGroupSiteRelations,
		"",
	)
	if err != nil {
		return nil, nil, fmt.Errorf("match vlan to group: %s", err)
	}
	vlan, ok := nbi.GetVlan(vlanGroup.ID, vid)
	if !ok || (vlan.Site != nil && (nodeSite == nil || vlan.Site.ID != nodeSite.ID)) {
		return &objects.InterfaceModeTagged, nil, nil
	}
	return &objects.InterfaceModeTagged, []*objects.Vlan{vlan}, nil
}

func (ps *ProxmoxSource) syncNodeNetworks(
	nbi *inventory.NetboxInventory,
	node *proxmox.Node,
) error {
	for _, nodeNetwork := range ps.NodeIfaces[node.Name] {
		active := false
		if nodeNetwork.Active == 1 {
			active = true
		}
		nbHost := ps.NetboxNodes[node.Name]
		if utils.FilterInterfaceName(nodeNetwork.Iface, ps.SourceConfig.InterfaceFilter) {
			ps.Logger.Debugf(
				ps.Ctx,
				"interface %s is filtered out with interfaceFilter %s",
				nodeNetwork.Iface,
				ps.SourceConfig.InterfaceFilter,
			)
			continue
		}
		ifaceMode, taggedVlans, err := ps.getNodeIfaceVlans(nbi, nodeNetwork, nbHost.Site)
		if err != nil {
			return fmt.Errorf("vlans of host interface %s: %s", nodeNetwork.Iface, err)
		}
		_, err = nbi.AddInterface(ps.Ctx, &objects.Interface{
			NetboxObject: objects.NetboxObject{
				Tags: ps.GetSourceTags(),
			},
			Device:      nbHost,
			Name:        nodeNetwork.Iface,
			Status:      active,
			Type:        proxmoxIfaceTypeToNetboxType(nodeNetwork.Type),
			Mode:        ifaceMode,
			TaggedVlans: taggedVlans,
		})
		if err != nil {
			return fmt.Errorf("add host interface: %s", err)
		}
	}
	return nil
}

func (ps *ProxmoxSource) syncVMs(nbi *inventory.NetboxInventory) error {
	const maxGoroutines = 50
	guard := make(chan struct{}, maxGoroutines)
	totalVMs := 0
	for _, vms := range ps.Vms {
		totalVMs += len(vms)
	}
	errChan := make(chan error, totalVMs)
	var wg sync.WaitGroup

	for nodeName, vms := range ps.Vms {
		if ps.SourceConfig.AssignDomainName != "" {
			nodeName += ps.SourceConfig.AssignDomainName
		}
		nbHost := ps.NetboxNodes[nodeName]

		for _, vm := range vms {
			guard <- struct{}{}
			wg.Add(1)

			go func(vm *proxmox.VirtualMachine, nbHost *objects.Device) {
				defer wg.Done()
				defer func() { <-guard }()

				err := ps.syncVM(nbi, vm, nbHost)
				if err != nil {
					errChan <- err
				}
			}(vm, nbHost)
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

func (ps *ProxmoxSource) parseVMDisks(
	vmName string,
	busName string,
	disks map[string]string,
) ([]*objects.VirtualDisk, int) {
	var result []*objects.VirtualDisk
	totalSizeMiB := 0
	for _, disk := range disks {
		diskData := strings.Split(disk, ",")
		diskName := diskData[0]
		diskSize := 0
		for _, item := range diskData[1:] {
			if sz := parseDiskSizeMiB(item); sz > 0 {
				diskSize = sz
				totalSizeMiB += sz
			}
		}
		if diskSize == 0 {
			continue
		}
		ps.Logger.Debugf(
			ps.Ctx,
			"vm.Name: %s adding %s disk: %s/%d",
			vmName,
			busName,
			diskName,
			diskSize,
		)
		result = append(result, &objects.VirtualDisk{
			NetboxObject: objects.NetboxObject{
				Description: diskName,
			},
			Name: diskName,
			Size: diskSize,
		})
	}
	return result, totalSizeMiB
}

func (ps *ProxmoxSource) syncVM(
	nbi *inventory.NetboxInventory,
	vm *proxmox.VirtualMachine,
	nbHost *objects.Device,
) error {
	isTemplate := bool(vm.Template)

	if ps.SourceConfig.IgnoreVMTemplates && isTemplate {
		return nil
	}

	vmStatus := &objects.VMStatusActive
	if vm.Status == "stopped" {
		vmStatus = &objects.VMStatusOffline
	}

	var vmAgentOsInfo *proxmox.AgentOsInfo
	if vm.Status == "running" {
		vmAgentOsInfo, _ = vm.AgentOsInfo(ps.Ctx)
	}

	platformName := "Unknown"
	if vmAgentOsInfo != nil && vmAgentOsInfo.PrettyName != "" {
		platformName = vmAgentOsInfo.PrettyName
	}

	if platformName == "Unknown" && vm.VirtualMachineConfig.OSType != nil {
		if name := proxmoxOSTypeToPlatformName(*vm.VirtualMachineConfig.OSType); name != "" {
			platformName = name
		}
	}

	platformStruct := &objects.Platform{
		Name: platformName,
		Slug: utils.Slugify(platformName),
	}

	vmPlatform, err := nbi.AddPlatform(ps.Ctx, platformStruct)
	if err != nil {
		return fmt.Errorf("failed to add vm's %+v platform: %s", vm, err)
	}

	vmTenant, err := common.MatchVMToTenant(ps.Ctx, nbi, vm.Name, ps.SourceConfig.VMTenantRelations)
	if err != nil {
		return fmt.Errorf("failed to match vm to tenant: %s", err)
	}

	var vmRole *objects.DeviceRole
	if len(ps.SourceConfig.VMRoleRelations) > 0 {
		vmRole, err = common.MatchVMToRole(ps.Ctx, nbi, vm.Name, ps.SourceConfig.VMRoleRelations)
		if err != nil {
			return fmt.Errorf("failed to match vm to role: %s", err)
		}
	}

	if vmRole == nil {
		vmRole, err = nbi.AddVMDeviceRole(ps.Ctx)
		if err != nil {
			return fmt.Errorf("failed to add vm's %+v device role: %s", vm, err)
		}
	}

	vmDisks := make([]*objects.VirtualDisk, 0)
	vmTotalDiskSizeMiB := 0
	for _, bus := range []struct {
		name  string
		disks map[string]string
	}{
		{"virtios", vm.VirtualMachineConfig.VirtIOs},
		{"scsi", vm.VirtualMachineConfig.SCSIs},
		{"sata", vm.VirtualMachineConfig.SATAs},
		{"ide", vm.VirtualMachineConfig.IDEs},
	} {
		disks, totalMiB := ps.parseVMDisks(vm.Name, bus.name, bus.disks)
		vmDisks = append(vmDisks, disks...)
		vmTotalDiskSizeMiB += totalMiB
	}

	if vmTotalDiskSizeMiB == 0 {
		vmTotalDiskSizeMiB = clampUint64ToInt((vm.MaxDisk / constants.GiB) * constants.MBPerGB)
	}

	ps.Logger.Debugf(
		ps.Ctx,
		"vm.Name: %s vmTotalDiskSizeMiB: %d",
		vm.Name,
		vmTotalDiskSizeMiB,
	)

	newTags := ps.GetSourceTags()

	if !ps.SourceConfig.IgnoreTags && vm.Tags != "" && vm.Tags != " " {
		splitTags := strings.Split(vm.Tags, ";")

		for _, tag := range splitTags {
			tag = strings.TrimSpace(tag)
			if tag == "" {
				continue
			}
			vmTag, err := nbi.AddExternalTag(ps.Ctx, &objects.Tag{
				Name:  tag,
				Slug:  utils.Slugify(tag),
				Color: constants.ColorGreen,
			})
			if err != nil {
				ps.Logger.Warningf(ps.Ctx, "skipping vm tag %q: %s", tag, err)
				continue
			}

			newTags = append(newTags, vmTag)
		}
	}

	vmStruct := &objects.VM{
		NetboxObject: objects.NetboxObject{
			Tags: newTags,
			CustomFields: map[string]interface{}{
				constants.CustomFieldSourceName:   ps.SourceConfig.Name,
				constants.CustomFieldSourceIDName: fmt.Sprintf("%d", vm.VMID),
			},
		},
		Name:     vm.Name,
		Cluster:  ps.NetboxCluster,
		Site:     nbHost.Site,
		Tenant:   vmTenant,
		Status:   vmStatus,
		Host:     nbHost,
		Platform: vmPlatform,
		VCPUs:    float32(vm.CPUs),
		Memory:   clampUint64ToInt(vm.MaxMem / constants.MiB),
		Role:     vmRole,
	}

	nbVM, err := nbi.AddVM(ps.Ctx, vmStruct)
	if err != nil {
		return fmt.Errorf("failed to add vm: %s %s", vm.Name, err)
	}

	err = ps.syncVMNetworks(nbi, vm, nbVM)
	if err != nil {
		return fmt.Errorf("failed to sync vm's %+v networks: %s", nbVM, err)
	}

	if !ps.SourceConfig.IgnoreVMDisks {
		err = ps.syncVMDisks(nbi, nbVM, vmDisks)
		if err != nil {
			return fmt.Errorf("failed to sync vm's %+v disks: %s", nbVM, err)
		}
	}

	return nil
}

func (ps *ProxmoxSource) syncVMNetworks(
	nbi *inventory.NetboxInventory,
	vm *proxmox.VirtualMachine,
	nbVM *objects.VM,
) error {
	netMeta := extractVMNetMeta(vm)
	configuredIPv4 := make([]*objects.IPAddress, 0)
	guestIPv4 := make([]*objects.IPAddress, 0)
	configuredIPv6 := make([]*objects.IPAddress, 0)
	guestIPv6 := make([]*objects.IPAddress, 0)
	for _, vmNetwork := range ps.VMIfaces[nbVM.Name] {
		if utils.FilterInterfaceName(vmNetwork.Name, ps.SourceConfig.InterfaceFilter) {
			ps.Logger.Debugf(
				ps.Ctx,
				"interface %s is filtered out with interface filter %s",
				vmNetwork.Name,
				ps.SourceConfig.InterfaceFilter,
			)
			continue
		}
		vmInterfaceStruct := &objects.VMInterface{
			NetboxObject: objects.NetboxObject{
				Tags: ps.GetSourceTags(),
			},
			Name: vmNetwork.Name,
			VM:   nbVM,
		}
		nbVMIface, err := nbi.AddVMInterface(ps.Ctx, vmInterfaceStruct)
		if err != nil {
			return fmt.Errorf("add vm interface %+v: %s", vmInterfaceStruct, err)
		}
		vmIfaceMAC := strings.ToUpper(vmNetwork.HardwareAddress)
		if vmIfaceMAC != "" {
			nbMACAddress, err := common.CreateMACAddressForObjectType(
				ps.Ctx,
				nbi,
				vmIfaceMAC,
				nbVMIface,
			)
			if err != nil {
				return fmt.Errorf("create mac address for object type: %s", err)
			}
			if err = common.SetPrimaryMACForInterface(ps.Ctx, nbi, nbVMIface, nbMACAddress); err != nil {
				return fmt.Errorf("set primary mac for interface %+v: %s", nbVMIface, err)
			}
		}

		isConfiguredNIC := netMeta.configuredMACs[vmIfaceMAC]
		for _, ipAddress := range vmNetwork.IPAddresses {
			if utils.IsPermittedIPAddress(
				ipAddress.IPAddress,
				ps.SourceConfig.PermittedSubnets,
				ps.SourceConfig.IgnoredSubnets,
			) {
				ipAddress.IPAddress = utils.RemoveZoneIndexFromIPAddress(ipAddress.IPAddress)
				ipVRF, err := common.MatchIPToVRF(ps.Ctx, nbi, ipAddress.IPAddress, ps.SourceConfig.IPVrfRelations)
				if err != nil {
					ps.Logger.Warningf(ps.Ctx, "match ip to vrf for %s: %s", ipAddress.IPAddress, err)
				}
				ipStatus := netMeta.ipStatus(ipAddress.IPAddressType, vmIfaceMAC, vmNetwork.Name)
				ipAddressStruct := &objects.IPAddress{
					NetboxObject: objects.NetboxObject{
						Tags: ps.GetSourceTags(),
						CustomFields: map[string]interface{}{
							constants.CustomFieldArpEntryName: false,
						},
					},
					Address:            fmt.Sprintf("%s/%d", ipAddress.IPAddress, ipAddress.Prefix),
					DNSName:            utils.ReverseLookup(ipAddress.IPAddress),
					Tenant:             nbVM.Tenant,
					AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
					AssignedObjectID:   nbVMIface.ID,
					Status:             ipStatus,
					VRF:                ipVRF,
				}
				nbIPAddress, err := nbi.AddIPAddress(ps.Ctx, ipAddressStruct)
				if err != nil {
					ps.Logger.Warningf(
						ps.Ctx,
						"failed adding ip address %s with: %s",
						ipAddressStruct,
						err,
					)
					continue
				}
				switch ipAddress.IPAddressType {
				case "ipv4":
					if isConfiguredNIC {
						configuredIPv4 = append(configuredIPv4, nbIPAddress)
					} else {
						guestIPv4 = append(guestIPv4, nbIPAddress)
					}
				case "ipv6":
					if isConfiguredNIC {
						configuredIPv6 = append(configuredIPv6, nbIPAddress)
					} else {
						guestIPv6 = append(guestIPv6, nbIPAddress)
					}
				default:
					ps.Logger.Warningf(
						ps.Ctx,
						"wrong IP type: %s for ip %s",
						ipAddress.IPAddressType,
						ipAddress.IPAddress,
					)
				}
				prefix, _, err := utils.GetPrefixAndMaskFromIPAddress(nbIPAddress.Address)
				if err != nil {
					ps.Logger.Warningf(
						ps.Ctx,
						"failed extracting prefix from ip address %s with: %s",
						nbIPAddress.Address,
						err,
					)
				} else if !utils.IsHostPrefix(prefix) {
					_, err = nbi.AddPrefix(ps.Ctx, &objects.Prefix{
						Prefix: prefix,
						VRF:    ipVRF,
					})
					if err != nil {
						ps.Logger.Errorf(ps.Ctx, "adding prefix: %s", err)
					}
				}
			}
		}
	}
	primaryIPv4, primaryIPv6 := common.SelectPrimaryIPs(
		append(configuredIPv4, guestIPv4...),
		append(configuredIPv6, guestIPv6...),
		netMeta.defaultGW4,
		netMeta.defaultGW6,
		ps.SourceConfig.PermittedSubnets,
		ps.SourceConfig.IgnoredSubnets,
	)
	if primaryIPv4 != nil || primaryIPv6 != nil {
		if err := common.SetPrimaryIPAddressForObject(ps.Ctx, nbi, nbVM, primaryIPv4, primaryIPv6); err != nil {
			return fmt.Errorf("updating vm primary ip: %s", err)
		}
	}
	return nil
}

func (ps *ProxmoxSource) syncVMDisks(
	nbi *inventory.NetboxInventory,
	vm *objects.VM,
	vmDisks []*objects.VirtualDisk,
) error {
	for _, disk := range vmDisks {
		disk.VM = vm
		_, err := nbi.AddVirtualDisk(ps.Ctx, disk)
		if err != nil {
			return fmt.Errorf("adding VirtualDisk %+v: %s", disk, err)
		}
	}
	return nil
}

func (ps *ProxmoxSource) syncContainers(nbi *inventory.NetboxInventory) error {
	if len(ps.Containers) > 0 {
		containerRole, err := nbi.AddContainerDeviceRole(ps.Ctx)
		if err != nil {
			return fmt.Errorf("create container role: %s", err)
		}
		for nodeName, containers := range ps.Containers {
			if ps.SourceConfig.AssignDomainName != "" {
				nodeName += ps.SourceConfig.AssignDomainName
			}

			nbHost := ps.NetboxNodes[nodeName]
			for _, container := range containers {
				containerStatus := &objects.VMStatusActive
				if container.Status == "stopped" {
					containerStatus = &objects.VMStatusOffline
				}
				vmTenant, err := common.MatchVMToTenant(
					ps.Ctx,
					nbi,
					container.Name,
					ps.SourceConfig.VMTenantRelations,
				)
				if err != nil {
					return fmt.Errorf("match vm to tenant: %s", err)
				}

				newTags := ps.GetSourceTags()

				if !ps.SourceConfig.IgnoreTags {
					if rawTags := strings.TrimSpace(container.Tags); rawTags != "" {
						for _, tag := range strings.Split(rawTags, ";") {
							tag = strings.TrimSpace(tag)
							if tag == "" {
								continue
							}
							ctTag, err := nbi.AddExternalTag(ps.Ctx, &objects.Tag{
								Name:  tag,
								Slug:  utils.Slugify(tag),
								Color: constants.ColorGreen,
							})
							if err != nil {
								ps.Logger.Warningf(ps.Ctx, "skipping container tag %q: %s", tag, err)
								continue
							}
							newTags = append(newTags, ctTag)
						}
					}
				}

				nbContainer, err := nbi.AddVM(ps.Ctx, &objects.VM{
					NetboxObject: objects.NetboxObject{
						Tags: newTags,
						CustomFields: map[string]interface{}{
							constants.CustomFieldSourceIDName: fmt.Sprintf("%d", container.VMID),
						},
					},
					Host:    nbHost,
					Role:    containerRole,
					Cluster: ps.NetboxCluster,
					Tenant:  vmTenant,
					VCPUs:   float32(container.CPUs),
					Memory:  clampUint64ToInt(container.MaxMem / constants.MiB),
					Disk:    clampUint64ToInt(container.MaxDisk / constants.GiB),
					Site:    nbHost.Site,
					Name:    container.Name,
					Status:  containerStatus,
				})
				if err != nil {
					return fmt.Errorf("new vm: %s", err)
				}

				err = ps.syncContainerNetworks(nbi, container, nbContainer)
				if err != nil {
					return fmt.Errorf("sync container networks: %s", err)
				}
			}
		}
	}
	return nil
}

func (ps *ProxmoxSource) syncContainerNetworks(
	nbi *inventory.NetboxInventory,
	container *proxmox.Container,
	nbContainer *objects.VM,
) error {
	netMeta := extractContainerNetMeta(container)
	configuredIPv4 := make([]*objects.IPAddress, 0)
	guestIPv4 := make([]*objects.IPAddress, 0)
	configuredIPv6 := make([]*objects.IPAddress, 0)
	guestIPv6 := make([]*objects.IPAddress, 0)
	for _, containerIface := range ps.ContainerIfaces[nbContainer.Name] {
		if utils.FilterInterfaceName(containerIface.Name, ps.SourceConfig.InterfaceFilter) {
			ps.Logger.Debugf(
				ps.Ctx,
				"interface %s is filtered out with interface filter %s",
				containerIface.Name,
				ps.SourceConfig.InterfaceFilter,
			)
			continue
		}
		vmIfaceStruct := &objects.VMInterface{
			NetboxObject: objects.NetboxObject{
				Tags: ps.GetSourceTags(),
			},
			Name: containerIface.Name,
			VM:   nbContainer,
		}
		nbVMIface, err := nbi.AddVMInterface(ps.Ctx, vmIfaceStruct)
		if err != nil {
			return fmt.Errorf("add vm interface: %s", err)
		}
		vmIfaceMAC := strings.ToUpper(containerIface.HWAddr)
		if vmIfaceMAC != "" {
			nbMACAddress, err := common.CreateMACAddressForObjectType(
				ps.Ctx,
				nbi,
				vmIfaceMAC,
				nbVMIface,
			)
			if err != nil {
				return fmt.Errorf("create mac address for container iface: %s", err)
			}
			if err = common.SetPrimaryMACForInterface(ps.Ctx, nbi, nbVMIface, nbMACAddress); err != nil {
				return fmt.Errorf("set primary mac for container iface %+v: %s", nbVMIface, err)
			}
		}

		isConfiguredNIC := netMeta.configuredMACs[vmIfaceMAC] || netMeta.configuredNames[containerIface.Name]
		if utils.IsPermittedIPAddress(
			containerIface.Inet,
			ps.SourceConfig.PermittedSubnets,
			ps.SourceConfig.IgnoredSubnets,
		) {
			if containerIface.Inet != "" {
				ipVRF, err := common.MatchIPToVRF(ps.Ctx, nbi, containerIface.Inet, ps.SourceConfig.IPVrfRelations)
				if err != nil {
					ps.Logger.Warningf(ps.Ctx, "match ip to vrf for %s: %s", containerIface.Inet, err)
				}
				nbIPAddress, err := nbi.AddIPAddress(ps.Ctx, &objects.IPAddress{
					NetboxObject: objects.NetboxObject{
						Tags: ps.GetSourceTags(),
						CustomFields: map[string]interface{}{
							constants.CustomFieldArpEntryName: false,
						},
					},
					Address:            containerIface.Inet,
					DNSName:            utils.ReverseLookup(containerIface.Inet),
					Tenant:             nbContainer.Tenant,
					AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
					AssignedObjectID:   nbVMIface.ID,
					Status:             netMeta.ipStatus("ipv4", vmIfaceMAC, containerIface.Name),
					VRF:                ipVRF,
				})
				if err != nil {
					ps.Logger.Warningf(ps.Ctx, "add ip address: %s", err)
				} else {
					if isConfiguredNIC {
						configuredIPv4 = append(configuredIPv4, nbIPAddress)
					} else {
						guestIPv4 = append(guestIPv4, nbIPAddress)
					}
					prefix, mask, err := utils.GetPrefixAndMaskFromIPAddress(nbIPAddress.Address)
					if err != nil {
						ps.Logger.Warningf(ps.Ctx, "extract prefix from ip address: %s", err)
					} else if mask != constants.MaxIPv4MaskBits {
						_, err = nbi.AddPrefix(ps.Ctx, &objects.Prefix{
							Prefix: prefix,
							VRF:    ipVRF,
						})
						if err != nil {
							ps.Logger.Errorf(ps.Ctx, "adding prefix: %s", err)
						}
					}
				}
			}
		}
		if utils.IsPermittedIPAddress(
			containerIface.Inet6,
			ps.SourceConfig.PermittedSubnets,
			ps.SourceConfig.IgnoredSubnets,
		) {
			if containerIface.Inet6 != "" {
				containerIface.Inet6 = utils.RemoveZoneIndexFromIPAddress(containerIface.Inet6)
				ipVRF, err := common.MatchIPToVRF(ps.Ctx, nbi, containerIface.Inet6, ps.SourceConfig.IPVrfRelations)
				if err != nil {
					ps.Logger.Warningf(ps.Ctx, "match ip to vrf for %s: %s", containerIface.Inet6, err)
				}
				nbIPAddress, err := nbi.AddIPAddress(ps.Ctx, &objects.IPAddress{
					NetboxObject: objects.NetboxObject{
						Tags: ps.GetSourceTags(),
						CustomFields: map[string]interface{}{
							constants.CustomFieldArpEntryName: false,
						},
					},
					Address:            containerIface.Inet6,
					DNSName:            utils.ReverseLookup(containerIface.Inet6),
					Tenant:             nbContainer.Tenant,
					AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
					AssignedObjectID:   nbVMIface.ID,
					Status:             netMeta.ipStatus("ipv6", vmIfaceMAC, containerIface.Name),
					VRF:                ipVRF,
				})
				if err != nil {
					ps.Logger.Warningf(ps.Ctx, "add ipv6 address: %s", err)
				} else {
					if isConfiguredNIC {
						configuredIPv6 = append(configuredIPv6, nbIPAddress)
					} else {
						guestIPv6 = append(guestIPv6, nbIPAddress)
					}
				}
			}
		}
	}
	primaryIPv4, primaryIPv6 := common.SelectPrimaryIPs(
		append(configuredIPv4, guestIPv4...),
		append(configuredIPv6, guestIPv6...),
		netMeta.defaultGW4,
		netMeta.defaultGW6,
		ps.SourceConfig.PermittedSubnets,
		ps.SourceConfig.IgnoredSubnets,
	)
	if primaryIPv4 != nil || primaryIPv6 != nil {
		if err := common.SetPrimaryIPAddressForObject(ps.Ctx, nbi, nbContainer, primaryIPv4, primaryIPv6); err != nil {
			return fmt.Errorf("updating vm primary ip: %s", err)
		}
	}
	return nil
}

type proxmoxNetMeta struct {
	configuredMACs  map[string]bool
	configuredNames map[string]bool
	macIPv4Status   map[string]*objects.IPAddressStatus
	macIPv6Status   map[string]*objects.IPAddressStatus
	nameIPv4Status  map[string]*objects.IPAddressStatus
	nameIPv6Status  map[string]*objects.IPAddressStatus
	defaultGW4      string
	defaultGW6      string
}

func newProxmoxNetMeta() proxmoxNetMeta {
	return proxmoxNetMeta{
		configuredMACs:  make(map[string]bool),
		configuredNames: make(map[string]bool),
		macIPv4Status:   make(map[string]*objects.IPAddressStatus),
		macIPv6Status:   make(map[string]*objects.IPAddressStatus),
		nameIPv4Status:  make(map[string]*objects.IPAddressStatus),
		nameIPv6Status:  make(map[string]*objects.IPAddressStatus),
	}
}

func (m proxmoxNetMeta) ipStatus(ipType, mac, ifaceName string) *objects.IPAddressStatus {
	switch ipType {
	case "ipv4":
		if status, ok := m.macIPv4Status[mac]; ok {
			return status
		}
		if status, ok := m.nameIPv4Status[ifaceName]; ok {
			return status
		}
	case "ipv6":
		if status, ok := m.macIPv6Status[mac]; ok {
			return status
		}
		if status, ok := m.nameIPv6Status[ifaceName]; ok {
			return status
		}
	}
	return &objects.IPAddressStatusActive
}

func parseProxmoxKV(raw string) map[string]string {
	kv := make(map[string]string)
	for _, part := range strings.Split(raw, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		kv[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return kv
}

func proxmoxIPConfigToStatus(val string) *objects.IPAddressStatus {
	switch strings.ToLower(val) {
	case "dhcp":
		return &objects.IPAddressStatusDHCP
	case "auto":
		return &objects.IPAddressStatusSLAAC
	default:
		return &objects.IPAddressStatusActive
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func extractVMNetMeta(vm *proxmox.VirtualMachine) proxmoxNetMeta {
	meta := newProxmoxNetMeta()
	if vm == nil || vm.VirtualMachineConfig == nil {
		return meta
	}
	cfg := vm.VirtualMachineConfig
	for _, key := range sortedKeys(cfg.IPConfigs) {
		kv := parseProxmoxKV(cfg.IPConfigs[key])
		if meta.defaultGW4 == "" && kv["gw"] != "" {
			meta.defaultGW4 = kv["gw"]
		}
		if meta.defaultGW6 == "" && kv["gw6"] != "" {
			meta.defaultGW6 = kv["gw6"]
		}
	}
	for _, netKey := range sortedKeys(cfg.Nets) {
		kv := parseProxmoxKV(cfg.Nets[netKey])
		var mac string
		for _, v := range kv {
			if _, err := net.ParseMAC(v); err == nil {
				mac = strings.ToUpper(v)
				break
			}
		}
		if mac == "" {
			continue
		}
		meta.configuredMACs[mac] = true
		idx := strings.TrimPrefix(netKey, "net")
		if ipCfgRaw, ok := cfg.IPConfigs["ipconfig"+idx]; ok {
			ipKV := parseProxmoxKV(ipCfgRaw)
			if v, ok := ipKV["ip"]; ok {
				meta.macIPv4Status[mac] = proxmoxIPConfigToStatus(v)
			}
			if v, ok := ipKV["ip6"]; ok {
				meta.macIPv6Status[mac] = proxmoxIPConfigToStatus(v)
			}
		}
	}
	return meta
}

func extractContainerNetMeta(container *proxmox.Container) proxmoxNetMeta {
	meta := newProxmoxNetMeta()
	if container == nil || container.ContainerConfig == nil {
		return meta
	}
	for _, netKey := range sortedKeys(container.ContainerConfig.Nets) {
		kv := parseProxmoxKV(container.ContainerConfig.Nets[netKey])
		mac := strings.ToUpper(kv["hwaddr"])
		ifaceName := kv["name"]
		if mac != "" {
			meta.configuredMACs[mac] = true
		}
		if ifaceName != "" {
			meta.configuredNames[ifaceName] = true
		}
		if v, ok := kv["ip"]; ok {
			status := proxmoxIPConfigToStatus(v)
			if mac != "" {
				meta.macIPv4Status[mac] = status
			}
			if ifaceName != "" {
				meta.nameIPv4Status[ifaceName] = status
			}
		}
		if v, ok := kv["ip6"]; ok {
			status := proxmoxIPConfigToStatus(v)
			if mac != "" {
				meta.macIPv6Status[mac] = status
			}
			if ifaceName != "" {
				meta.nameIPv6Status[ifaceName] = status
			}
		}
		if meta.defaultGW4 == "" && kv["gw"] != "" {
			meta.defaultGW4 = kv["gw"]
		}
		if meta.defaultGW6 == "" && kv["gw6"] != "" {
			meta.defaultGW6 = kv["gw6"]
		}
	}
	return meta
}

func proxmoxOSTypeToPlatformName(osType string) string {
	switch osType {
	case "l26":
		return "Other 2.6.x Linux (64-bit)"
	case "win10":
		return "Windows 10"
	case "win11":
		return "Windows 11"
	default:
		return ""
	}
}
