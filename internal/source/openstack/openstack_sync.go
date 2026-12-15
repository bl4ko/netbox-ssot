package openstack

import (
	"fmt"
	"net/netip"
	"regexp"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/gophercloud/gophercloud/v2/openstack/networking/v2/subnets"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	GBToMBConversion = 1024
	RegexMatchGroups = 3
	IPv6Version      = 6
)

func (oss *Source) syncServers(nbi *inventory.NetboxInventory) error {
	clusterTypeName := oss.SourceConfig.ClusterType
	if clusterTypeName == "" {
		clusterTypeName = "OpenStack"
	}
	clusterType, err := nbi.AddClusterType(oss.Ctx, &objects.ClusterType{
		NetboxObject: objects.NetboxObject{
			Tags: oss.GetSourceTags(),
		},
		Name: clusterTypeName,
		Slug: utils.Slugify(clusterTypeName),
	})
	if err != nil {
		return fmt.Errorf("error adding cluster type: %s", err)
	}

	cgName := oss.SourceConfig.ClusterGroupName
	if cgName == "" {
		cgName = "OpenStack"
	}
	clusterGroup, err := nbi.AddClusterGroup(oss.Ctx, &objects.ClusterGroup{
		NetboxObject: objects.NetboxObject{
			Tags: oss.GetSourceTags(),
		},
		Name: cgName,
		Slug: utils.Slugify(cgName),
	})
	if err != nil {
		return fmt.Errorf("error adding cluster group: %s", err)
	}

	clusterName := oss.SourceConfig.ClusterName
	if clusterName == "" {
		clusterName = "OpenStack Cloud"
	}
	cluster, err := nbi.AddCluster(oss.Ctx, &objects.Cluster{
		NetboxObject: objects.NetboxObject{
			Tags:        oss.GetSourceTags(),
			Description: fmt.Sprintf("OpenStack Cluster for %s", oss.SourceConfig.Name),
		},
		Name:   clusterName,
		Type:   clusterType,
		Group:  clusterGroup,
		Status: objects.ClusterStatusActive,
	})
	if err != nil {
		return fmt.Errorf("error adding cluster: %s", err)
	}

	vmRole, err := nbi.AddVMDeviceRole(oss.Ctx)
	if err != nil {
		return fmt.Errorf("error adding vm device role: %s", err)
	}

	for _, server := range oss.Servers {
		var vcpus float32
		var memory int
		var disk int
		var flavorName string
		for _, flavor := range oss.Flavors {
			if fMap, ok := server.Flavor.(map[string]interface{}); ok {
				if flavor.ID == fMap["id"] {
					vcpus = float32(flavor.VCPUs)
					memory = flavor.RAM
					disk = flavor.Disk
					flavorName = flavor.Name
					break
				}
			}
		}

		platformName := oss.getPlatformName(&server)
		platform, err := nbi.AddPlatform(oss.Ctx, &objects.Platform{
			Name: platformName,
			Slug: utils.Slugify(platformName),
		})
		if err != nil {
			return fmt.Errorf("error adding platform: %s", err)
		}

		vmStatus := &objects.VMStatusActive
		if server.Status != "ACTIVE" && server.VMState != "active" {
			vmStatus = &objects.VMStatusOffline
		}

		vm := &objects.VM{
			NetboxObject: objects.NetboxObject{
				Tags:        oss.GetSourceTags(),
				Description: flavorName,
				CustomFields: map[string]interface{}{
					constants.CustomFieldSourceName:   oss.SourceConfig.Name,
					constants.CustomFieldSourceIDName: server.ID,
				},
			},
			Name:     server.Name,
			Cluster:  cluster,
			Status:   vmStatus,
			VCPUs:    vcpus,
			Memory:   memory,
			Disk:     disk,
			Role:     vmRole,
			Platform: platform,
		}

		nbVM, err := nbi.AddVM(oss.Ctx, vm)
		if err != nil {
			return fmt.Errorf("error adding vm %s: %s", server.Name, err)
		}

		err = oss.syncVMVolumes(nbi, nbVM, &server)
		if err != nil {
			nbi.MarkIncomplete(oss.Ctx, fmt.Sprintf("openstack volumes for %s: %v", nbVM.Name, err))
			return fmt.Errorf("error syncing volumes for VM %s: %w", nbVM.Name, err)
		}

		err = oss.syncVMInterfaces(nbi, nbVM, &server)
		if err != nil {
			nbi.MarkIncomplete(oss.Ctx, fmt.Sprintf("openstack interfaces for %s: %v", nbVM.Name, err))
			return fmt.Errorf("error syncing interfaces for VM %s: %w", nbVM.Name, err)
		}
	}

	return nil
}

func (oss *Source) findImageNameByID(imageID string) string {
	for _, img := range oss.Images {
		if img.ID == imageID {
			return img.Name
		}
	}
	return ""
}

func (oss *Source) getPlatformName(server *Server) string {
	platformGetters := []func(*Server) string{
		oss.getPlatformFromImageMetadata,
		oss.getPlatformFromImageMap,
		oss.getPlatformFromImageMetadataNested,
		oss.getPlatformFromServerMetadata,
		oss.getPlatformFromVolumeMetadata,
		oss.getPlatformFromOSDistro,
	}

	for _, getter := range platformGetters {
		if name := getter(server); name != "" {
			return name
		}
	}

	return "Unknown"
}

func (oss *Source) getPlatformFromImageMetadata(server *Server) string {
	if imgMeta, ok := server.ImageMetadata.(map[string]interface{}); ok {
		if val, ok := imgMeta["image_name"].(string); ok && val != "" {
			return val
		}
		if val, ok := imgMeta["os_distro"].(string); ok && val != "" {
			return oss.cleanPlatformName(val)
		}
		if val, ok := imgMeta["base_image_ref"].(string); ok && val != "" {
			return oss.findImageNameByID(val)
		}
	}
	return ""
}

func (oss *Source) getPlatformFromImageMap(server *Server) string {
	if imgMap, ok := server.Image.(map[string]interface{}); ok {
		if imageID, ok := imgMap["id"].(string); ok && imageID != "" {
			return oss.findImageNameByID(imageID)
		}
	}
	return ""
}

func (oss *Source) getPlatformFromImageMetadataNested(server *Server) string {
	if imgMap, ok := server.Image.(map[string]interface{}); ok {
		if imgMetadata, ok := imgMap["metadata"].(map[string]interface{}); ok {
			if val, ok := imgMetadata["image_name"].(string); ok && val != "" {
				return val
			}
			if val, ok := imgMetadata["os_distro"].(string); ok && val != "" {
				return oss.cleanPlatformName(val)
			}
			if val, ok := imgMetadata["base_image_ref"].(string); ok && val != "" {
				return oss.findImageNameByID(val)
			}
		}
	}
	return ""
}

func (oss *Source) getPlatformFromServerMetadata(server *Server) string {
	if sMeta, ok := server.Metadata.(map[string]interface{}); ok {
		if val, ok := sMeta["image_name"].(string); ok && val != "" {
			return val
		}
		if val, ok := sMeta["image_id"].(string); ok && val != "" {
			return oss.findImageNameByID(val)
		}
		if val, ok := sMeta["base_image_ref"].(string); ok && val != "" {
			return oss.findImageNameByID(val)
		}
		if val, ok := sMeta["image_metadata.base_image_ref"].(string); ok && val != "" {
			return oss.findImageNameByID(val)
		}
	}
	return ""
}

func (oss *Source) getPlatformFromVolumeMetadata(server *Server) string {
	for _, attachment := range server.AttachedVolumes {
		for _, vol := range oss.Volumes {
			if vol.ID == attachment.ID {
				if val, ok := vol.Metadata["image_name"]; ok && val != "" {
					return val
				}
				if val, ok := vol.Metadata["image_id"]; ok && val != "" {
					return oss.findImageNameByID(val)
				}
				if val, ok := vol.Metadata["base_image_ref"]; ok && val != "" {
					return oss.findImageNameByID(val)
				}
			}
		}
	}
	return ""
}

func (oss *Source) getPlatformFromOSDistro(server *Server) string {
	if sMeta, ok := server.Metadata.(map[string]interface{}); ok {
		if distro, ok := sMeta["os_distro"].(string); ok && distro != "" {
			return oss.cleanPlatformName(distro)
		}
	}
	if imgMeta, ok := server.ImageMetadata.(map[string]interface{}); ok {
		if distro, ok := imgMeta["os_distro"].(string); ok && distro != "" {
			return oss.cleanPlatformName(distro)
		}
	}
	return ""
}

func (oss *Source) cleanPlatformName(name string) string {
	re := regexp.MustCompile(`([a-zA-Z]+)(\d+)`)
	matches := re.FindStringSubmatch(name)
	if len(matches) == RegexMatchGroups {
		return cases.Title(language.English).String(matches[1]) + " " + matches[2]
	}
	return cases.Title(language.English).String(name)
}

func (oss *Source) syncVMVolumes(
	nbi *inventory.NetboxInventory,
	nbVM *objects.VM,
	server *Server,
) error {
	for _, attached := range server.AttachedVolumes {
		for _, vol := range oss.Volumes {
			if vol.ID == attached.ID {
				_, err := nbi.AddVirtualDisk(oss.Ctx, &objects.VirtualDisk{
					NetboxObject: objects.NetboxObject{
						Description: fmt.Sprintf("Volume ID: %s", vol.ID),
					},
					VM:   nbVM,
					Name: vol.Name,
					Size: vol.Size * GBToMBConversion,
				})
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (oss *Source) syncVMInterfaces(
	nbi *inventory.NetboxInventory,
	nbVM *objects.VM,
	server *Server,
) error {
	var primaryIPv4 *objects.IPAddress
	var primaryIPv6 *objects.IPAddress

	addrMap := server.Addresses
	if addrMap == nil {
		return nil
	}
	for netName, addrs := range addrMap {
		vmi, err := nbi.AddVMInterface(oss.Ctx, &objects.VMInterface{
			NetboxObject: objects.NetboxObject{
				Tags: oss.GetSourceTags(),
			},
			VM:      nbVM,
			Name:    netName,
			Enabled: true,
		})
		if err != nil {
			return err
		}

		addrList, ok := addrs.([]interface{})
		if !ok {
			continue
		}

		for _, a := range addrList {
			addrMap, ok := a.(map[string]interface{})
			if !ok {
				continue
			}

			ipStr, _ := addrMap["addr"].(string)
			version, _ := addrMap["version"].(float64)

			if ipStr == "" || !utils.IsPermittedIPAddress(
				ipStr,
				oss.SourceConfig.PermittedSubnets,
				oss.SourceConfig.IgnoredSubnets,
			) {
				continue
			}

			address := oss.resolveIPAddressWithMask(netName, ipStr, int(version))

			nbIP, err := nbi.AddIPAddress(oss.Ctx, &objects.IPAddress{
				NetboxObject: objects.NetboxObject{
					Tags: oss.GetSourceTags(),
				},
				Address:            address,
				AssignedObjectType: constants.ContentTypeVirtualizationVMInterface,
				AssignedObjectID:   vmi.ID,
				Status:             &objects.IPAddressStatusActive,
			})
			if err != nil {
				oss.Logger.Errorf(oss.Ctx, "Error adding IP %s to interface %s: %v", ipStr, netName, err)
				continue
			}

			if int(version) == 4 && primaryIPv4 == nil {
				primaryIPv4 = nbIP
			} else if int(version) == 6 && primaryIPv6 == nil {
				primaryIPv6 = nbIP
			}
		}
	}

	if primaryIPv4 != nil || primaryIPv6 != nil {
		err := common.SetPrimaryIPAddressForObject(oss.Ctx, nbi, nbVM, primaryIPv4, primaryIPv6)
		if err != nil {
			return fmt.Errorf("error updating vm primary ip: %s", err)
		}
	}

	return nil
}

func (oss *Source) resolveIPAddressWithMask(netName, ipStr string, version int) string {
	addr, err := netip.ParseAddr(ipStr)
	if err == nil {
		networkIDs := make(map[string]bool)
		subnetIDs := make(map[string]bool)
		for _, network := range oss.Networks {
			if network.Name == netName {
				networkIDs[network.ID] = true
				for _, subnetID := range network.Subnets {
					subnetIDs[subnetID] = true
				}
			}
		}

		if len(networkIDs) > 0 || len(subnetIDs) > 0 {
			if maskBits, ok := matchBestSubnetMask(addr, oss.Subnets, func(s subnets.Subnet) bool {
				return subnetIDs[s.ID] || networkIDs[s.NetworkID]
			}); ok {
				return fmt.Sprintf("%s/%d", ipStr, maskBits)
			}
		}
		if maskBits, ok := matchBestSubnetMask(addr, oss.Subnets, nil); ok {
			return fmt.Sprintf("%s/%d", ipStr, maskBits)
		}
	}

	hostMask := constants.MaxIPv4MaskBits
	if version == IPv6Version || (err == nil && addr.Is6()) {
		hostMask = constants.MaxIPv6MaskBits
	}
	return fmt.Sprintf("%s/%d", ipStr, hostMask)
}

func matchBestSubnetMask(
	addr netip.Addr,
	candidates []subnets.Subnet,
	filter func(subnets.Subnet) bool,
) (int, bool) {
	bestBits := -1
	for _, s := range candidates {
		if filter != nil && !filter(s) {
			continue
		}
		prefix, err := netip.ParsePrefix(s.CIDR)
		if err != nil {
			continue
		}
		if prefix.Contains(addr) && prefix.Bits() > bestBits {
			bestBits = prefix.Bits()
		}
	}
	return bestBits, bestBits >= 0
}
