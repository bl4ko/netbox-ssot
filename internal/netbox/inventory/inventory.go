package inventory

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/logger"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/parser"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

type NetboxInventory struct {
	Logger                    *logger.Logger
	NetboxConfig              *parser.NetboxConfig
	DryRun                    bool
	NetboxAPI                 *service.NetboxClient
	SourcePriority            map[string]int
	StaleTagRemovalSourceTags map[string]bool
	ArpDataLifeSpan           int
	OrphanManager             *OrphanManager
	SsotTag                   *objects.Tag
	IgnoreDeviceTypeTag       *objects.Tag
	Ctx                       context.Context //nolint:containedctx
	incomplete                atomic.Bool

	tagsIndexByName map[string]*objects.Tag
	tagsLock        sync.Mutex

	contactGroupsIndexByName map[string]*objects.ContactGroup
	contactGroupsLock        sync.Mutex

	contactRolesIndexByName map[string]*objects.ContactRole
	contactRolesLock        sync.Mutex

	contactsIndexByName map[string]*objects.Contact
	contactsLock        sync.Mutex

	contactAssignmentsIndex map[constants.ContentType]map[int]map[int]map[int]*objects.ContactAssignment
	contactAssignmentsLock  sync.Mutex

	sitesIndexByName map[string]*objects.Site
	sitesLock        sync.Mutex

	locationsIndexByName map[string]*objects.Location
	locationsLock        sync.Mutex

	siteGroupsIndexByName map[string]*objects.SiteGroup
	siteGroupsLock        sync.Mutex

	manufacturersIndexByName map[string]*objects.Manufacturer
	manufacturersLock        sync.Mutex

	platformsIndexByName map[string]*objects.Platform
	platformsLock        sync.Mutex

	tenantsIndexByName map[string]*objects.Tenant
	tenantsLock        sync.Mutex

	deviceTypesIndexByModel map[string]*objects.DeviceType
	deviceTypesLock         sync.Mutex

	devicesIndexByNameAndSiteID map[string]map[int]*objects.Device
	devicesIndexByID            map[int]*objects.Device
	devicesLock                 sync.Mutex

	virtualChassisIndexByName map[string]*objects.VirtualChassis
	virtualChassisIndexByID   map[int]*objects.VirtualChassis
	virtualChassisLock        sync.Mutex

	cablesIndexByKey    map[string]*objects.Cable
	cablesByTermination map[objects.CableTermination]*objects.Cable
	cablesLock          sync.Mutex

	virtualDeviceContextsIndex map[string]map[int]*objects.VirtualDeviceContext
	virtualDeviceContextsLock  sync.Mutex

	prefixesIndexByPrefix map[string]map[int]*objects.Prefix
	prefixesLock          sync.Mutex

	vrfsIndexByName map[string]*objects.VRF
	vrfsLock        sync.Mutex

	vlanGroupsIndexByName map[string]*objects.VlanGroup
	vlanGroupsLock        sync.Mutex

	vlansIndexByVlanGroupIDAndVID map[int]map[int]*objects.Vlan
	vlansLock                     sync.Mutex

	clusterGroupsIndexByName map[string]*objects.ClusterGroup
	clusterGroupsLock        sync.Mutex

	clusterTypesIndexByName map[string]*objects.ClusterType
	clusterTypesLock        sync.Mutex

	clustersIndexByName map[string]*objects.Cluster
	clustersLock        sync.Mutex

	deviceRolesIndexByName map[string]*objects.DeviceRole
	deviceRolesLock        sync.Mutex

	customFieldsIndexByName map[string]*objects.CustomField
	customFieldsLock        sync.Mutex

	interfacesIndexByDeviceIDAndName map[int]map[string]*objects.Interface
	interfacesIndexByID              map[int]*objects.Interface
	interfacesLock                   sync.Mutex

	vmsIndexByNameAndClusterID map[string]map[int]*objects.VM
	vmsIndexByID               map[int]*objects.VM
	vmsLock                    sync.Mutex

	vmInterfacesIndexByVMIdAndName map[int]map[string]*objects.VMInterface
	vmInterfacesIndexByID          map[int]*objects.VMInterface
	vmInterfacesLock               sync.Mutex

	ipAddressesIndex map[constants.ContentType]map[string]map[string]map[string]*objects.IPAddress
	ipAddressesLock  sync.Mutex

	macAddressesIndex map[constants.ContentType]map[string]map[string]map[string]*objects.MACAddress
	macAddressesLock  sync.Mutex

	wirelessLANGroupsIndexByName map[string]*objects.WirelessLANGroup
	wirelessLANGroupsLock        sync.Mutex

	wirelessLANsIndexBySSID map[string]*objects.WirelessLAN
	wirelessLANsLock        sync.Mutex

	virtualDisksIndexByVMIDAndName map[int]map[string]*objects.VirtualDisk
	virtualDisksLock               sync.Mutex
}

func (nbi *NetboxInventory) String() string {
	return fmt.Sprintf(
		"NetBoxInventory{Logger: %+v, NetboxConfig: %+v...}",
		nbi.Logger,
		nbi.NetboxConfig,
	)
}

func (nbi *NetboxInventory) MarkIncomplete(ctx context.Context, reason string) {
	if nbi.incomplete.CompareAndSwap(false, true) && nbi.Logger != nil {
		nbi.Logger.Warningf(ctx, "Marking inventory sync incomplete (orphan deletion will be skipped): %s", reason)
	}
}

func (nbi *NetboxInventory) IsIncomplete() bool {
	return nbi.incomplete.Load()
}

func NewNetboxInventory(
	ctx context.Context,
	logger *logger.Logger,
	nbConfig *parser.NetboxConfig,
	dryRun bool,
) *NetboxInventory {
	sourcePriority := make(map[string]int, len(nbConfig.SourcePriority))
	for i, sourceName := range nbConfig.SourcePriority {
		sourcePriority[sourceName] = i
	}
	orphanManager := NewOrphanManager(logger)

	nbi := &NetboxInventory{
		Ctx:            ctx,
		Logger:         logger,
		NetboxConfig:   nbConfig,
		DryRun:         dryRun,
		SourcePriority: sourcePriority,
		OrphanManager:  orphanManager,
	}
	return nbi
}

func (nbi *NetboxInventory) Init() error {
	baseURL := fmt.Sprintf(
		"%s://%s:%d",
		nbi.NetboxConfig.HTTPScheme,
		nbi.NetboxConfig.Hostname,
		nbi.NetboxConfig.Port,
	)

	nbi.Logger.Debug(nbi.Ctx, "Initializing Netbox API with baseURL: ", baseURL)
	var err error
	nbi.NetboxAPI, err = service.NewNetboxClient(
		nbi.Logger,
		baseURL,
		nbi.NetboxConfig.APIToken,
		nbi.NetboxConfig.ValidateCert,
		nbi.NetboxConfig.Timeout,
		nbi.NetboxConfig.CAFile,
		nbi.DryRun,
	)
	if err != nil {
		return fmt.Errorf("create new netbox client: %s", err)
	}

	err = nbi.checkVersion()
	if err != nil {
		return err
	}

	initFunctions := []func(context.Context) error{
		nbi.initCustomFields,
		nbi.initSsotCustomFields,
		nbi.initTags,
		nbi.initContactGroups,
		nbi.initContactRoles,
		nbi.initAdminContactRole,
		nbi.initContacts,
		nbi.initContactAssignments,
		nbi.initTenants,
		nbi.initSites,
		nbi.initLocations,
		nbi.initSiteGroups,
		nbi.initDefaultSite,
		nbi.initManufacturers,
		nbi.initPlatforms,
		nbi.initVMs,
		nbi.initVirtualDisks,
		nbi.initVMInterfaces,
		nbi.initDevices,
		nbi.initVirtualChassis,
		nbi.initInterfaces,
		nbi.initCables,
		nbi.initIPAddresses,
		nbi.initMACAddresses,
		nbi.initVlanGroups,
		nbi.initPrefixes,
		nbi.initVRFs,
		nbi.initVlans,
		nbi.initDeviceRoles,
		nbi.initDeviceTypes,
		nbi.initClusterGroups,
		nbi.initClusterTypes,
		nbi.initClusters,
		nbi.initVirtualDeviceContexts,
		nbi.initWirelessLANs,
		nbi.initWirelessLANGroups,
	}
	for _, initFunc := range initFunctions {
		startTime := time.Now()
		if err := initFunc(nbi.Ctx); err != nil {
			return fmt.Errorf("%s: %s", err, utils.ExtractFunctionName(initFunc))
		}
		duration := time.Since(startTime)
		nbi.Logger.Infof(
			nbi.Ctx,
			"Successfully initialized %s in %f seconds",
			utils.ExtractFunctionNameWithTrimPrefix(initFunc, "init"),
			duration.Seconds(),
		)
	}

	return nil
}

func (nbi *NetboxInventory) checkVersion() error {
	version, err := service.GetVersion(nbi.Ctx, nbi.NetboxAPI)
	if err != nil {
		return fmt.Errorf("get version: %s", err)
	}
	supportedVersion := 4
	supportedMinorVersion := 2
	versionComponents := strings.Split(version, ".")
	majorVersion, err := strconv.Atoi(versionComponents[0])
	if err != nil {
		return fmt.Errorf("parse major version: %s", err)
	}
	minorVersion, err := strconv.Atoi(versionComponents[1])
	if err != nil {
		return fmt.Errorf("parse minor version: %s", err)
	}
	if majorVersion != supportedVersion || minorVersion < supportedMinorVersion {
		return fmt.Errorf(
			"this version of netbox-ssot works only with netbox version >= 4.2.0, but received version: %s",
			version,
		)
	}
	return nil
}
