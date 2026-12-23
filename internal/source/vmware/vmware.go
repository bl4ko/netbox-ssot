package vmware

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/source/common"
	"github.com/bl4ko/netbox-ssot/internal/utils"
	"github.com/vmware/govmomi/find"
	"github.com/vmware/govmomi/object"
	"github.com/vmware/govmomi/session"
	"github.com/vmware/govmomi/vapi/rest"
	"github.com/vmware/govmomi/vapi/tags"
	"github.com/vmware/govmomi/view"
	"github.com/vmware/govmomi/vim25"
	"github.com/vmware/govmomi/vim25/mo"
	"github.com/vmware/govmomi/vim25/soap"
)

//nolint:revive
type VmwareSource struct {
	common.Config
	Disks       map[string]mo.Datastore
	DataCenters map[string]mo.Datacenter
	Clusters    map[string]mo.ClusterComputeResource
	Hosts       map[string]mo.HostSystem
	Vms         map[string]mo.VirtualMachine
	Networks    NetworkData

	Cluster2Datacenter map[string]string
	Host2Cluster       map[string]string
	VM2Host            map[string]string

	CustomFieldID2Name map[int32]string
	Object2Tags        map[string][]*tags.Tag
	Object2NBTags      map[string][]*objects.Tag
}

type NetworkData struct {
	DistributedVirtualPortgroups map[string]*DistributedPortgroupData
	Vid2Name                     map[int]string
	HostVirtualSwitches          map[string]map[string]*HostVirtualSwitchData
	HostProxySwitches            map[string]map[string]*HostProxySwitchData
	HostPortgroups               map[string]map[string]*HostPortgroupData
}

type DistributedPortgroupData struct {
	Name         string
	VlanIDs      []int
	VlanIDRanges []string
	Private      bool
	Tenant       *objects.Tenant
}

func (d *DistributedPortgroupData) hasSingleVlan() bool {
	return len(d.VlanIDs) == 1 && len(d.VlanIDRanges) == 0 &&
		d.VlanIDs[0] != constants.UntaggedVID && d.VlanIDs[0] != constants.TaggedVID
}

type HostVirtualSwitchData struct {
	mtu   int
	pnics []string
}

type HostProxySwitchData struct {
	name  string
	mtu   int
	pnics []string
}

type HostPortgroupData struct {
	vlanID  int
	vswitch string
	nics    []string
}

func (vc *VmwareSource) Init() error {
	vc.Logger.Debug(vc.Ctx, "vmware source ", vc.SourceConfig.Name)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	escapedUsername := url.PathEscape(vc.SourceConfig.Username)
	escapedPassword := url.PathEscape(vc.SourceConfig.Password)

	vcURL := fmt.Sprintf(
		"%s://%s:%s@%s:%d/sdk",
		vc.SourceConfig.HTTPScheme,
		escapedUsername,
		escapedPassword,
		vc.SourceConfig.Hostname,
		vc.SourceConfig.Port,
	)

	url, err := url.Parse(vcURL)
	if err != nil {
		return fmt.Errorf("failed parsing url for %s with error %s", vc.SourceConfig.Hostname, err)
	}

	insecure := !vc.SourceConfig.ValidateCert && vc.CAFile == ""
	soapClient := soap.NewClient(url, insecure)
	if vc.CAFile != "" {
		err = soapClient.SetRootCAs(vc.CAFile)
		if err != nil {
			return fmt.Errorf("set root CAs: %s", err)
		}
	}
	vim25Client, err := vim25.NewClient(ctx, soapClient)
	if err != nil {
		return fmt.Errorf("failed creating a govmomi client with an error: %s", err)
	}

	sessionManager := session.NewManager(vim25Client)

	if err = sessionManager.Login(ctx, url.User); err != nil {
		return fmt.Errorf("login failed: %s", err)
	}

	viewManager := view.NewManager(vim25Client)

	viewType := []string{
		"Datastore", "Datacenter", "ClusterComputeResource", "HostSystem", "VirtualMachine", "Network",
	}

	containerView, err := viewManager.CreateContainerView(
		ctx,
		vim25Client.ServiceContent.RootFolder,
		viewType,
		true,
	)
	if err != nil {
		return fmt.Errorf("failed creating containerView: %s", err)
	}

	vc.Logger.Debug(
		vc.Ctx,
		"Connection to vmware source ",
		vc.SourceConfig.Hostname,
		" established successfully",
	)

	err = vc.CreateCustomFieldRelation(ctx, vim25Client)
	if err != nil {
		return fmt.Errorf("create custom field relation failed: %s", err)
	}

	err = vc.CreateClusterDataCenterRelation(ctx, vim25Client)
	if err != nil {
		return fmt.Errorf("create cluster datacenter relation failed: %s", err)
	}

	err = vc.CreateObjectTagsRelation(ctx, vim25Client, url.User)
	if err != nil {
		return fmt.Errorf("create object tags relation failed: %s", err)
	}

	initFunctions := []func(context.Context, *view.ContainerView) error{
		vc.initNetworks,
		vc.initDisks,
		vc.initDataCenters,
		vc.initClusters,
		vc.initHosts,
		vc.initVms,
	}

	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(ctx, containerView); err != nil {
			return fmt.Errorf("vmware initialization failure: %v", err)
		}
		duration := time.Since(startTime)
		vc.Logger.Infof(
			vc.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}

	err = containerView.Destroy(ctx)
	if err != nil {
		vc.Logger.Errorf(vc.Ctx, "failed destroying containerView: %s", err)
	}

	err = sessionManager.Logout(ctx)
	if err != nil {
		return fmt.Errorf(
			"error occurred when ending vmware connection to host %s: %s",
			vc.SourceConfig.Hostname,
			err,
		)
	}

	vc.Logger.Debug(
		vc.Ctx,
		"Successfully closed connection to vmware host: ",
		vc.SourceConfig.Hostname,
	)

	return nil
}

func (vc *VmwareSource) Sync(nbi *inventory.NetboxInventory) error {
	syncFunctions := []func(*inventory.NetboxInventory) error{}
	if !vc.SourceConfig.IgnoreTags {
		syncFunctions = append(syncFunctions, vc.syncTags)
	}
	syncFunctions = append(syncFunctions,
		vc.syncNetworks,
		vc.syncDatacenters,
		vc.syncClusters,
		vc.syncHosts,
		vc.syncVMs,
	)
	var encounteredErrors []error
	for _, syncFunc := range syncFunctions {
		startTime := time.Now()
		funcName := utils.ExtractFunctionNameWithTrimPrefix(syncFunc, "sync")
		err := syncFunc(nbi)
		if err != nil {
			if vc.SourceConfig.ContinueOnError {
				vc.Logger.Errorf(
					vc.Ctx,
					"Error syncing %s: %s (continuing due to continueOnError flag)",
					funcName,
					err,
				)
				encounteredErrors = append(encounteredErrors, fmt.Errorf("%s: %w", funcName, err))
			} else {
				return err
			}
		} else {
			duration := time.Since(startTime)
			vc.Logger.Infof(
				vc.Ctx,
				"Successfully synced %s in %f seconds",
				funcName,
				duration.Seconds(),
			)
		}
	}
	if len(encounteredErrors) > 0 {
		return fmt.Errorf("encountered %d errors during sync: %v", len(encounteredErrors), encounteredErrors)
	}
	return nil
}

func (vc *VmwareSource) CreateClusterDataCenterRelation(
	ctx context.Context,
	client *vim25.Client,
) error {
	finder := find.NewFinder(client, true)
	datacenters, err := finder.DatacenterList(ctx, "*")
	if err != nil {
		return fmt.Errorf("finder failed creating datacenter list: %s", err)
	}
	vc.Cluster2Datacenter = make(map[string]string)
	for _, dc := range datacenters {
		finder.SetDatacenter(dc)
		clusters, err := finder.ClusterComputeResourceList(ctx, "*")
		if err != nil {
			clusters, err := finder.ComputeResourceList(ctx, "*")

			if err != nil {
				return fmt.Errorf(
					"finder failed finding clusters for datacenter %s: %s",
					dc.InventoryPath,
					err,
				)
			}

			for _, cluster := range clusters {
				vc.Cluster2Datacenter[cluster.Reference().Value] = dc.Reference().Value
			}
		}
		for _, cluster := range clusters {
			vc.Cluster2Datacenter[cluster.Reference().Value] = dc.Reference().Value
		}
	}
	return nil
}

func (vc *VmwareSource) CreateCustomFieldRelation(ctx context.Context, client *vim25.Client) error {
	cfm, err := object.GetCustomFieldsManager(client)
	if err != nil {
		return fmt.Errorf("createCustomFieldRelation: %s", err)
	}
	fieldDefs, err := cfm.Field(ctx)
	if err != nil {
		return fmt.Errorf("createCustomFieldRelation fieldDefs: %s", err)
	}

	vc.CustomFieldID2Name = make(map[int32]string)
	for _, field := range fieldDefs {
		vc.CustomFieldID2Name[field.Key] = field.Name
	}

	return nil
}

func (vc *VmwareSource) CreateObjectTagsRelation(
	ctx context.Context,
	vim25client *vim25.Client,
	userInfo *url.Userinfo,
) error {
	restClient := rest.NewClient(vim25client)

	_, err := restClient.Session(ctx)
	if err != nil {
		return fmt.Errorf("failed creating rest client session: %s", err)
	}

	if err = restClient.Login(ctx, userInfo); err != nil {
		return fmt.Errorf("rest client login failed: %s", err)
	}
	defer func() {
		err := restClient.Logout(ctx)
		if err != nil {
			vc.Logger.Errorf(vc.Ctx, "failed logging out from rest client: %s", err)
		}
	}()

	tagManager := tags.NewManager(restClient)
	tagList, err := tagManager.ListTags(ctx)
	if err != nil {
		return fmt.Errorf("failed listing tags: %s", err)
	}

	objectNames2tags := make(map[string][]*tags.Tag)
	for _, tag := range tagList {
		objs, err := tagManager.GetAttachedObjectsOnTags(ctx, []string{tag})
		if err != nil {
			return fmt.Errorf("failed getting attached objects on tag %+v: %s", tag, err)
		}
		if len(objs) > 0 {
			tagInfo, err := tagManager.GetTag(ctx, tag)
			if err != nil {
				return fmt.Errorf("failed getting tag %+v info: %s", tag, err)
			}
			for _, elem := range objs[0].ObjectIDs {
				objectNames2tags[elem.Reference().Value] = append(
					objectNames2tags[elem.Reference().Value],
					tagInfo,
				)
			}
		}
	}

	vc.Object2Tags = objectNames2tags
	return nil
}
