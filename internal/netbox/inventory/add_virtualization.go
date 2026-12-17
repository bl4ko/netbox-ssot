package inventory

import (
	"context"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddClusterGroup(
	ctx context.Context,
	newCg *objects.ClusterGroup,
) (*objects.ClusterGroup, error) {
	newCg.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newCg.NetboxObject); err != nil {
		return nil, err
	}
	newCg.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.clusterGroupsLock.Lock()
	defer nbi.clusterGroupsLock.Unlock()
	if _, ok := nbi.clusterGroupsIndexByName[newCg.Name]; ok {
		oldCg := nbi.clusterGroupsIndexByName[newCg.Name]
		if !nbi.isSSOTManaged(&oldCg.NetboxObject) {
			return oldCg, nil
		}
		nbi.OrphanManager.RemoveItem(oldCg)
		diffMap, err := utils.JSONDiffMapExceptID(
			newCg,
			oldCg,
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
				"Cluster group %s already exists in Netbox but is out of date. Patching it...",
				newCg.Name,
			)
			patchedCg, err := service.Patch[objects.ClusterGroup](
				ctx,
				nbi.NetboxAPI,
				oldCg.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.clusterGroupsIndexByName[newCg.Name] = patchedCg
		} else {
			nbi.Logger.Debugf(ctx, "Cluster group %s already exists in Netbox and is up to date...", newCg.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Cluster group %s does not exist in Netbox. Creating it...", newCg.Name)
		newCg, err := service.Create(ctx, nbi.NetboxAPI, newCg)
		if err != nil {
			return nil, err
		}
		nbi.clusterGroupsIndexByName[newCg.Name] = newCg
	}
	return nbi.clusterGroupsIndexByName[newCg.Name], nil
}

func (nbi *NetboxInventory) AddClusterType(
	ctx context.Context,
	newClusterType *objects.ClusterType,
) (*objects.ClusterType, error) {
	newClusterType.AddTag(nbi.SsotTag)
	newClusterType.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.clusterTypesLock.Lock()
	defer nbi.clusterTypesLock.Unlock()
	if _, ok := nbi.clusterTypesIndexByName[newClusterType.Name]; ok {
		oldClusterType := nbi.clusterTypesIndexByName[newClusterType.Name]
		if !nbi.isSSOTManaged(&oldClusterType.NetboxObject) {
			return oldClusterType, nil
		}
		nbi.OrphanManager.RemoveItem(oldClusterType)
		diffMap, err := utils.JSONDiffMapExceptID(
			newClusterType,
			oldClusterType,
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
				"Cluster type %s already exists in Netbox but is out of date. Patching it...",
				newClusterType.Name,
			)
			patchedClusterType, err := service.Patch[objects.ClusterType](
				ctx,
				nbi.NetboxAPI,
				oldClusterType.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.clusterTypesIndexByName[newClusterType.Name] = patchedClusterType
			return patchedClusterType, nil
		}
		nbi.Logger.Debugf(
			ctx,
			"Cluster type %s already exists in Netbox and is up to date...",
			newClusterType.Name,
		)
		existingClusterType := nbi.clusterTypesIndexByName[newClusterType.Name]
		return existingClusterType, nil
	}
	nbi.Logger.Debugf(
		ctx,
		"Cluster type %s does not exist in Netbox. Creating it...",
		newClusterType.Name,
	)
	newClusterType, err := service.Create(ctx, nbi.NetboxAPI, newClusterType)
	if err != nil {
		return nil, err
	}
	nbi.clusterTypesIndexByName[newClusterType.Name] = newClusterType
	return newClusterType, nil
}

func (nbi *NetboxInventory) AddCluster(
	ctx context.Context,
	newCluster *objects.Cluster,
) (*objects.Cluster, error) {
	newCluster.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newCluster.NetboxObject); err != nil {
		return nil, err
	}
	newCluster.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.clustersLock.Lock()
	defer nbi.clustersLock.Unlock()
	if _, ok := nbi.clustersIndexByName[newCluster.Name]; ok {
		oldCluster := nbi.clustersIndexByName[newCluster.Name]
		if !nbi.isSSOTManaged(&oldCluster.NetboxObject) {
			return oldCluster, nil
		}
		nbi.OrphanManager.RemoveItem(oldCluster)
		diffMap, err := utils.JSONDiffMapExceptID(
			newCluster,
			oldCluster,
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
				"Cluster %s already exists in Netbox but is out of date. Patching it...",
				newCluster.Name,
			)
			patchedCluster, err := service.Patch[objects.Cluster](
				ctx,
				nbi.NetboxAPI,
				oldCluster.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.clustersIndexByName[newCluster.Name] = patchedCluster
		} else {
			nbi.Logger.Debugf(ctx, "Cluster %s already exists in Netbox and is up to date...", newCluster.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Cluster %s does not exist in Netbox. Creating it...", newCluster.Name)
		createdCluster, err := service.Create(ctx, nbi.NetboxAPI, newCluster)
		if err != nil {
			return nil, err
		}
		nbi.clustersIndexByName[createdCluster.Name] = createdCluster
	}
	return nbi.clustersIndexByName[newCluster.Name], nil
}

func (nbi *NetboxInventory) AddVM(ctx context.Context, newVM *objects.VM) (*objects.VM, error) {
	newVM.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVM.NetboxObject); err != nil {
		return nil, err
	}
	newVM.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.vmsLock.Lock()
	defer nbi.vmsLock.Unlock()
	newVMClusterID := -1
	if newVM.Cluster != nil {
		newVMClusterID = newVM.Cluster.ID
	}
	if len(newVM.Name) > constants.MaxVMNameLength {
		newVM.Name = newVM.Name[:constants.MaxVMNameLength]
	}
	if oldVM, ok := nbi.vmsIndexByNameAndClusterID[newVM.Name][newVMClusterID]; ok {
		if !nbi.isSSOTManaged(&oldVM.NetboxObject) {
			return oldVM, nil
		}
		nbi.OrphanManager.RemoveItem(oldVM)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVM,
			oldVM,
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
				"VM %s already exists in Netbox but is out of date. Patching it...",
				newVM,
			)
			patchedVM, err := service.Patch[objects.VM](ctx, nbi.NetboxAPI, oldVM.ID, diffMap)
			if err != nil {
				nbi.Logger.Errorf(ctx, "Error while patching %s : %s", newVM.Name, err)
				return nil, err
			}
			nbi.vmsIndexByNameAndClusterID[newVM.Name][newVMClusterID] = patchedVM
			nbi.vmsIndexByID[patchedVM.ID] = patchedVM
		} else {
			nbi.Logger.Debugf(ctx, "VM %s already exists in Netbox and is up to date...", newVM)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VM %s does not exist in Netbox. Creating it...", newVM)
		newVM, err := service.Create(ctx, nbi.NetboxAPI, newVM)
		if err != nil {
			return nil, err
		}
		if nbi.vmsIndexByNameAndClusterID[newVM.Name] == nil {
			nbi.vmsIndexByNameAndClusterID[newVM.Name] = make(map[int]*objects.VM)
		}
		nbi.vmsIndexByNameAndClusterID[newVM.Name][newVMClusterID] = newVM
		nbi.vmsIndexByID[newVM.ID] = newVM
		return newVM, nil
	}
	return nbi.vmsIndexByNameAndClusterID[newVM.Name][newVMClusterID], nil
}

func (nbi *NetboxInventory) AddVMInterface(
	ctx context.Context,
	newVMInterface *objects.VMInterface,
) (*objects.VMInterface, error) {
	newVMInterface.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVMInterface.NetboxObject); err != nil {
		return nil, err
	}
	newVMInterface.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.vmInterfacesLock.Lock()
	defer nbi.vmInterfacesLock.Unlock()
	if len(newVMInterface.Name) > constants.MaxVMInterfaceNameLength {
		newVMInterface.Name = newVMInterface.Name[:constants.MaxVMInterfaceNameLength]
	}
	if _, ok := nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID][newVMInterface.Name]; ok {
		oldVMIface := nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID][newVMInterface.Name]
		if !nbi.isSSOTManaged(&oldVMIface.NetboxObject) {
			return oldVMIface, nil
		}
		nbi.OrphanManager.RemoveItem(oldVMIface)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVMInterface,
			oldVMIface,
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
				"VM interface %s already exists in Netbox but is out of date. Patching it...",
				newVMInterface.Name,
			)
			patchedVMInterface, err := service.Patch[objects.VMInterface](
				ctx,
				nbi.NetboxAPI,
				oldVMIface.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID][newVMInterface.Name] = patchedVMInterface
			nbi.vmInterfacesIndexByID[patchedVMInterface.ID] = patchedVMInterface
		} else {
			nbi.Logger.Debugf(ctx, "VM interface %s already exists in Netbox and is up to date...", newVMInterface.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VM interface %s does not exist in Netbox. Creating it...", newVMInterface.Name)
		newVMInterface, err := service.Create(ctx, nbi.NetboxAPI, newVMInterface)
		if err != nil {
			return nil, err
		}
		if nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID] == nil {
			nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID] = make(map[string]*objects.VMInterface)
		}
		nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID][newVMInterface.Name] = newVMInterface
		nbi.vmInterfacesIndexByID[newVMInterface.ID] = newVMInterface
	}
	return nbi.vmInterfacesIndexByVMIdAndName[newVMInterface.VM.ID][newVMInterface.Name], nil
}

func (nbi *NetboxInventory) AddVirtualDisk(
	ctx context.Context,
	newVirtualDisk *objects.VirtualDisk,
) (*objects.VirtualDisk, error) {
	newVirtualDisk.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newVirtualDisk.NetboxObject); err != nil {
		return nil, err
	}
	newVirtualDisk.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	if len(newVirtualDisk.Name) > constants.MaxVirtualDiskNameLength {
		nbi.Logger.Debugf(
			nbi.Ctx,
			"VirtualDisk name %s is too long, truncating to %d characters",
			newVirtualDisk.Name,
			constants.MaxVirtualDiskNameLength,
		)
		newVirtualDisk.Name = newVirtualDisk.Name[:constants.MaxVirtualDiskNameLength]
	}
	nbi.virtualDisksLock.Lock()
	defer nbi.virtualDisksLock.Unlock()
	if _, ok := nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID][newVirtualDisk.Name]; ok {
		oldVirtualDisk := nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID][newVirtualDisk.Name]
		if !nbi.isSSOTManaged(&oldVirtualDisk.NetboxObject) {
			return oldVirtualDisk, nil
		}
		nbi.OrphanManager.RemoveItem(oldVirtualDisk)
		diffMap, err := utils.JSONDiffMapExceptID(
			newVirtualDisk,
			oldVirtualDisk,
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
				"VirtualDisk %s already exists in Netbox but is out of date. Patching it...",
				newVirtualDisk.Name,
			)
			patchedVirtualDisk, err := service.Patch[objects.VirtualDisk](
				ctx,
				nbi.NetboxAPI,
				oldVirtualDisk.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID][newVirtualDisk.Name] = patchedVirtualDisk
		} else {
			nbi.Logger.Debugf(ctx, "VirtualDisk %s already exists in Netbox and is up to date...", newVirtualDisk.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "VirtualDisk %s does not exist in Netbox. Creating it...", newVirtualDisk.Name)
		newVirtualDisk, err := service.Create(ctx, nbi.NetboxAPI, newVirtualDisk)
		if err != nil {
			return nil, err
		}
		if nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID] == nil {
			nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID] = make(map[string]*objects.VirtualDisk)
		}
		nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID][newVirtualDisk.Name] = newVirtualDisk
	}
	return nbi.virtualDisksIndexByVMIDAndName[newVirtualDisk.VM.ID][newVirtualDisk.Name], nil
}
