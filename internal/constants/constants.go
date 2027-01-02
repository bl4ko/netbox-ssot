package constants

type SourceType string

const (
	Ovirt        SourceType = "ovirt"
	Vmware       SourceType = "vmware"
	Dnac         SourceType = "dnac"
	Proxmox      SourceType = "proxmox"
	PaloAlto     SourceType = "paloalto"
	Fortigate    SourceType = "fortigate"
	FMC          SourceType = "fmc"
	IOSXE        SourceType = "ios-xe"
	F5           SourceType = "f5"
	HetznerCloud SourceType = "hetznercloud"
	OpenStack    SourceType = "openstack"
)

const WildcardIP = "0.0.0.0"

const SsotTagColor = "00add8"
const SsotTagName = "netbox-ssot"
const SsotTagDescription = "Tag used by netbox-ssot to mark devices that are managed by it"

const OrphanTagName = "netbox-ssot-orphan"
const OrphanTagColor = ColorGrey
const OrphanTagDescription = "Tag used by netbox-ssot to mark orphaned objects"

const IgnoreDeviceTypeTagName = "netbox-ssot-ignore-device-type"
const IgnoreDeviceTypeTagColor = ColorGrey
const IgnoreDeviceTypeTagDescription = "Tag used by netbox-ssot to preserve manually set device types"

const DefaultVlanGroupName = "DefaultVlanGroup"

const DefaultVlanGroupDescription = "Default netbox-ssot VlanGroup for all vlans that are not part of " +
	"any other vlanGroup. This group is required for netbox-ssot vlan index to work."

const DefaultArpTagName = "arp-entry"
const DefaultArpTagColor = ColorRed

const (
	DefaultOSName                  string = "Unknown"
	DefaultOSVersion               string = "X"
	DefaultCPUArch                 string = "unknown"
	DefaultManufacturer            string = "Generic Manufacturer"
	DefaultManufacturerDescription string = "Generic Manufacturer created by netbox-ssot"
	DefaultModel                   string = "Generic Model"
	DefaultSite                    string = "DefaultSite"
	DefaultDeviceTypeDescription   string = "Generic Device Type created by netbox-ssot"
)

type Color string

const (
	ColorDarkRed    = "aa1409"
	ColorRed        = "f44336"
	ColorPink       = "e91e63"
	ColorRose       = "ffe4e1"
	ColorFuchsia    = "ff66ff"
	ColorPurple     = "9c27b0"
	ColorDarkPurple = "673ab7"
	ColorIndigo     = "3f51b5"
	ColorBlue       = "2196f3"
	ColorLightBlue  = "03a9f4"
	ColorCyan       = "00bcd4"
	ColorTeal       = "009688"
	ColorAqua       = "00ffff"
	ColorDarkGreen  = "2f6a31"
	ColorGreen      = "4caf50"
	ColorLightGreen = "8bc34a"
	ColorLime       = "cddc39"
	ColorYellow     = "ffeb3b"
	ColorAmber      = "ffc107"
	ColorOrange     = "ff9800"
	ColorDarkOrange = "ff5722"
	ColorBrown      = "795548"
	ColorLightGrey  = "c0c0c0"
	ColorGrey       = "9e9e9e"
	ColorDarkGrey   = "607d8b"
	ColorBlack      = "111111"
	ColorWhite      = "ffffff"
)

var SourceTagColorMap = map[SourceType]string{
	Ovirt:        ColorDarkRed,
	Vmware:       ColorLightGreen,
	Dnac:         ColorLightBlue,
	PaloAlto:     ColorDarkOrange,
	Fortigate:    ColorDarkGreen,
	FMC:          ColorLightBlue,
	IOSXE:        "0d294f",
	F5:           ColorRed,
	HetznerCloud: "d50c2d",
	OpenStack:    ColorRed,
}

var SourceTypeTagColorMap = map[SourceType]string{
	Ovirt:        ColorRed,
	Vmware:       ColorGreen,
	Dnac:         ColorBlue,
	PaloAlto:     ColorOrange,
	Fortigate:    ColorDarkGreen,
	FMC:          ColorBlue,
	IOSXE:        "0d294f",
	F5:           ColorDarkRed,
	HetznerCloud: ColorRed,
	OpenStack:    ColorRed,
}

const (
	DefaultAPITimeout = 15
)

const (
	B       = 1
	KB      = 1000 * B
	MB      = 1000 * KB
	GB      = 1000 * MB
	TB      = 1000 * GB
	KiB     = 1024 * B
	MiB     = 1024 * KiB
	GiB     = 1024 * MiB
	TiB     = 1024 * GiB
	MBPerGB = 1000
)

const (
	IPv4            = 4
	IPv6            = 6
	MaxIPv4MaskBits = 32
	MaxIPv6MaskBits = 128
)

const (
	HTTPSDefaultPort = 443
)

const (
	CustomFieldSourceName        = "source"
	CustomFieldSourceLabel       = "Source"
	CustomFieldSourceDescription = "Name of the source from which the object was collected"

	CustomFieldSourceIDName        = "source_id"
	CustomFieldSourceIDLabel       = "Source ID"
	CustomFieldSourceIDDescription = "ID of the object on the source API"

	CustomFieldOrphanLastSeenName         = "orphan_last_seen"
	CustomFieldOrphanLastSeenLabel        = "Orphan last seen"
	CustomFieldOrphanLastSeenDescription  = "Last time the orphan object was seen"
	CustomFieldOrphanLastSeenFormat       = "2006-01-02 15:04:05"
	CustomFieldOrphanLastSeenDefaultValue = int(^uint(0) >> 1)

	CustomFieldHostCPUCoresName        = "host_cpu_cores"
	CustomFieldHostCPUCoresLabel       = "Host CPU cores"
	CustomFieldHostCPUCoresDescription = "Number of CPU cores on the host"

	CustomFieldHostMemoryName        = "host_memory"
	CustomFieldHostMemoryLabel       = "Host memory"
	CustomFieldHostMemoryDescription = "Amount of memory on the host"

	CustomFieldServerCPUTypeName     = "server_cpu_type"
	CustomFieldServerCPUTypeLabel    = "CPU Type"
	CustomFieldServerCPUTypeDesc     = "The type of CPU the server has"
	CustomFieldServerCategoryName    = "server_category"
	CustomFieldServerCategoryLabel   = "Category"
	CustomFieldServerCategoryDesc    = "The category of the server"
	CustomFieldServerDeprecatedName  = "server_deprecated"
	CustomFieldServerDeprecatedLabel = "Deprecated"
	CustomFieldServerDeprecatedDesc  = "Whether the server type is deprecated"

	CustomFieldDeviceUUIDName        = "uuid"
	CustomFieldDeviceUUIDLabel       = "uuid"
	CustomFieldDeviceUUIDDescription = "Universally Unique Identifier for a device"

	CustomFieldArpEntryName        = "arp_entry"
	CustomFieldArpEntryLabel       = "Arp Entry"
	CustomFieldArpEntryDescription = "Was this IP collected from ARP table"

	CustomFieldHAModeName        = "ha_mode"
	CustomFieldHAModeLabel       = "HA Mode"
	CustomFieldHAModeDescription = "High-availability mode of the virtual chassis (e.g. active-passive, active-active)"

	CustomFieldHAStateName        = "ha_state"
	CustomFieldHAStateLabel       = "HA State"
	CustomFieldHAStateDescription = "Current high-availability state of the device (e.g. active, passive)"
)

const (
	DeviceRoleFirewall            = "Firewall"
	DeviceRoleFirewallDescription = "Device role for marking firewall device."
	DeviceRoleFirewallColor       = "f57842"

	DeviceRoleSwitch            = "Switch"
	DeviceRoleSwitchDescription = "Device role for marking switch device."
	DeviceRoleSwitchColor       = "7aefea"

	DeviceRoleServer            = "Server"
	DeviceRoleServerDescription = "Device role for marking server."
	DeviceRoleServerColor       = "00add8"

	DeviceRoleContainer            = "Container"
	DeviceRoleContainerDescription = "VM role for separating containers from VMs."
	DeviceRoleContainerColor       = "0db7ed"

	DeviceRoleVM            = "VM"
	DeviceRoleVMDescription = "Role for representing VMs."
	DeviceRoleVMColor       = "81eaea"

	DeviceRoleVMTemplate            = "VM Template"
	DeviceRoleVMTemplateDescription = "VM role for separating VM templates from VMs."
	DeviceRoleVMTemplateColor       = "82c1ea"
)

type CtxKey int

const (
	CtxSourceKey CtxKey = iota
)

const (
	UntaggedVID = 0
	DefaultVID  = 1
	MaxVID      = 4094
	TaggedVID   = 4095
)

type ContentType string

const (
	ContentTypeDcimDevice               ContentType = "dcim.device"
	ContentTypeDcimDeviceRole           ContentType = "dcim.devicerole"
	ContentTypeDcimDeviceType           ContentType = "dcim.devicetype"
	ContentTypeDcimInterface            ContentType = "dcim.interface"
	ContentTypeDcimLocation             ContentType = "dcim.location"
	ContentTypeDcimManufacturer         ContentType = "dcim.manufacturer"
	ContentTypeDcimPlatform             ContentType = "dcim.platform"
	ContentTypeDcimRegion               ContentType = "dcim.region"
	ContentTypeDcimSite                 ContentType = "dcim.site"
	ContentTypeDcimSiteGroup            ContentType = "dcim.sitegroup"
	ContentTypeDcimVirtualDeviceContext ContentType = "dcim.virtualdevicecontext"
	ContentTypeDcimVirtualChassis       ContentType = "dcim.virtualchassis"
	ContentTypeDcimCable                ContentType = "dcim.cable"
	ContentTypeDcimMACAddress           ContentType = "dcim.macaddress"

	ContentTypeExtrasCustomField ContentType = "extras.customfield"
	ContentTypeExtrasTag         ContentType = "extras.tag"

	ContentTypeIpamIPAddress ContentType = "ipam.ipaddress"
	ContentTypeIpamVlanGroup ContentType = "ipam.vlangroup"
	ContentTypeIpamVlan      ContentType = "ipam.vlan"
	ContentTypeIpamPrefix    ContentType = "ipam.prefix"
	ContentTypeIpamVRF       ContentType = "ipam.vrf"

	ContentTypeTenancyTenantGroup       ContentType = "tenancy.tenantgroup"
	ContentTypeTenancyTenant            ContentType = "tenancy.tenant"
	ContentTypeTenancyContact           ContentType = "tenancy.contact"
	ContentTypeTenancyContactAssignment ContentType = "tenancy.contactassignment"
	ContentTypeTenancyContactGroup      ContentType = "tenancy.contactgroup"
	ContentTypeTenancyContactRole       ContentType = "tenancy.contactrole"

	ContentTypeVirtualizationCluster        ContentType = "virtualization.cluster"
	ContentTypeVirtualizationClusterGroup   ContentType = "virtualization.clustergroup"
	ContentTypeVirtualizationClusterType    ContentType = "virtualization.clustertype"
	ContentTypeVirtualizationVirtualMachine ContentType = "virtualization.virtualmachine"
	ContentTypeVirtualizationVMInterface    ContentType = "virtualization.vminterface"
	ContentTypeVirtualizationVirtualDisk    ContentType = "virtualization.virtualdisk"

	ContentTypeWirelessLink     ContentType = "wireless.wirelesslink"
	ContentTypeWirelessLAN      ContentType = "wireless.wirelesslan"
	ContentTypeWirelessLANGroup ContentType = "wireless.wirelesslangroup"
)

type APIPath string

const (
	ContactGroupsAPIPath      APIPath = "/api/tenancy/contact-groups/"
	ContactRolesAPIPath       APIPath = "/api/tenancy/contact-roles/"
	ContactsAPIPath           APIPath = "/api/tenancy/contacts/"
	TenantsAPIPath            APIPath = "/api/tenancy/tenants/"
	TenantGroupsAPIPath       APIPath = "/api/tenancy/tenant-groups/"
	ContactAssignmentsAPIPath APIPath = "/api/tenancy/contact-assignments/"

	PrefixesAPIPath    APIPath = "/api/ipam/prefixes/"
	VlanGroupsAPIPath  APIPath = "/api/ipam/vlan-groups/"
	VlansAPIPath       APIPath = "/api/ipam/vlans/"
	IPAddressesAPIPath APIPath = "/api/ipam/ip-addresses/"
	VRFsAPIPath        APIPath = "/api/ipam/vrfs/"

	ClusterTypesAPIPath    APIPath = "/api/virtualization/cluster-types/"
	ClusterGroupsAPIPath   APIPath = "/api/virtualization/cluster-groups/"
	ClustersAPIPath        APIPath = "/api/virtualization/clusters/"
	VirtualMachinesAPIPath APIPath = "/api/virtualization/virtual-machines/"
	VMInterfacesAPIPath    APIPath = "/api/virtualization/interfaces/"
	VirtualDisksAPIPath    APIPath = "/api/virtualization/virtual-disks/"

	DevicesAPIPath               APIPath = "/api/dcim/devices/"
	MACAddressesAPIPath          APIPath = "/api/dcim/mac-addresses/"
	DeviceRolesAPIPath           APIPath = "/api/dcim/device-roles/"
	DeviceTypesAPIPath           APIPath = "/api/dcim/device-types/"
	InterfacesAPIPath            APIPath = "/api/dcim/interfaces/"
	SitesAPIPath                 APIPath = "/api/dcim/sites/"
	SiteGroupsAPIPath            APIPath = "/api/dcim/site-groups/"
	RegionsAPIPath               APIPath = "/api/dcim/regions/"
	LocationsAPIPath             APIPath = "/api/dcim/locations/"
	ManufacturersAPIPath         APIPath = "/api/dcim/manufacturers/"
	PlatformsAPIPath             APIPath = "/api/dcim/platforms/"
	VirtualDeviceContextsAPIPath APIPath = "/api/dcim/virtual-device-contexts/"
	VirtualChassisAPIPath        APIPath = "/api/dcim/virtual-chassis/"
	CablesAPIPath                APIPath = "/api/dcim/cables/"

	WirelessLANsAPIPath      APIPath = "/api/wireless/wireless-lans/"
	WirelessLANGroupsAPIPath APIPath = "/api/wireless/wireless-lan-groups/"

	CustomFieldsAPIPath APIPath = "/api/extras/custom-fields/"
	TagsAPIPath         APIPath = "/api/extras/tags/"
)

var Arch2Bit = map[string]string{
	"x86_64":  "64-bit",
	"i386":    "32-bit",
	"i486":    "32-bit",
	"i586":    "32-bit",
	"i686":    "32-bit",
	"aarch64": "64-bit",
	"arm64":   "64-bit",
	"arm":     "32-bit",
	"arm32":   "32-bit",
	"ppc64le": "64-bit",
	"s390x":   "64-bit",
	"mips64":  "64-bit",
	"riscv64": "64-bit",
	"unknown": "unknown",
}

const (
	MaxInterfaceNameLength   = 64
	MaxVMNameLength          = 64
	MaxVMInterfaceNameLength = 64
	MaxVirtualDiskNameLength = 64

	MaxDeviceNameLength           = 64
	MaxSerialNumberLength         = 50
	MaxAssetTagLength             = 50
	MaxVirtualChassisNameLength   = 64
	MaxVirtualChassisDomainLength = 30
	MaxCableLabelLength           = 100
)
