package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type SiteStatus struct {
	Choice
}

var (
	SiteStatusActive          = SiteStatus{Choice{Value: "active", Label: "Active"}}
	SiteStatusOffline         = SiteStatus{Choice{Value: "offline", Label: "Offline"}}
	SiteStatusPlanned         = SiteStatus{Choice{Value: "planned", Label: "Planned"}}
	SiteStatusStaged          = SiteStatus{Choice{Value: "staged", Label: "Staged"}}
	SiteStatusFailed          = SiteStatus{Choice{Value: "failed", Label: "Failed"}}
	SiteStatusInventory       = SiteStatus{Choice{Value: "inventory", Label: "Inventory"}}
	SiteStatusDecommissioning = SiteStatus{
		Choice{Value: "decommissioning", Label: "Decommissioning"},
	}
)

type Site struct {
	NetboxObject
	Name   string      `json:"name,omitempty"`
	Slug   string      `json:"slug,omitempty"`
	Status *SiteStatus `json:"status,omitempty"`
	Tenant *Tenant     `json:"tenant,omitempty"`

	PhysicalAddress string `json:"physical_address,omitempty"`

	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
}

func (s Site) String() string {
	return fmt.Sprintf("Site{Name: %s}", s.Name)
}

func (s *Site) GetNetboxObject() *NetboxObject {
	return &s.NetboxObject
}

func (s *Site) GetID() int {
	return s.ID
}
func (s *Site) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimSite
}
func (s *Site) GetAPIPath() constants.APIPath {
	return constants.SitesAPIPath
}

type SiteGroup struct {
	NetboxObject
	Name   string     `json:"name,omitempty"`
	Slug   string     `json:"slug,omitempty"`
	Parent *SiteGroup `json:"parent,omitempty"`
}

func (sg SiteGroup) String() string {
	return fmt.Sprintf("SiteGroup{Name: %s}", sg.Name)
}

func (sg *SiteGroup) GetNetboxObject() *NetboxObject {
	return &sg.NetboxObject
}

func (sg *SiteGroup) GetID() int {
	return sg.ID
}

func (sg *SiteGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimSiteGroup
}

func (sg *SiteGroup) GetAPIPath() constants.APIPath {
	return constants.SiteGroupsAPIPath
}

type Platform struct {
	NetboxObject
	Name         string        `json:"name,omitempty"`
	Slug         string        `json:"slug,omitempty"`
	Manufacturer *Manufacturer `json:"manufacturer,omitempty"`
}

func (p Platform) String() string {
	return fmt.Sprintf("Platform{Name: %s, Manufacturer: %s}", p.Name, p.Manufacturer)
}

func (p *Platform) GetNetboxObject() *NetboxObject {
	return &p.NetboxObject
}

func (p *Platform) GetID() int {
	return p.ID
}
func (p *Platform) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimPlatform
}
func (p *Platform) GetAPIPath() constants.APIPath {
	return constants.PlatformsAPIPath
}

type Region struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (r Region) String() string {
	return fmt.Sprintf("Region{Name: %s}", r.Name)
}

func (r *Region) GetNetboxObject() *NetboxObject {
	return &r.NetboxObject
}

func (r *Region) GetID() int {
	return r.ID
}
func (r *Region) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimRegion
}
func (r *Region) GetAPIPath() constants.APIPath {
	return constants.RegionsAPIPath
}

type Location struct {
	NetboxObject
	Site   *Site       `json:"site,omitempty"`
	Name   string      `json:"name,omitempty"`
	Slug   string      `json:"slug,omitempty"`
	Status *SiteStatus `json:"status,omitempty"`
}

func (l Location) String() string {
	return fmt.Sprintf("Location{Name: %s, Site: %s}", l.Name, l.Site)
}

func (l *Location) GetID() int {
	return l.ID
}
func (l *Location) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimLocation
}
func (l *Location) GetAPIPath() constants.APIPath {
	return constants.LocationsAPIPath
}

func (l *Location) GetNetboxObject() *NetboxObject {
	return &l.NetboxObject
}

type Manufacturer struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (m Manufacturer) String() string {
	return fmt.Sprintf("Manufacturer{Name: %s}", m.Name)
}

func (m *Manufacturer) GetID() int {
	return m.ID
}
func (m *Manufacturer) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimManufacturer
}
func (m *Manufacturer) GetAPIPath() constants.APIPath {
	return constants.ManufacturersAPIPath
}

func (m *Manufacturer) GetNetboxObject() *NetboxObject {
	return &m.NetboxObject
}

type DeviceType struct {
	NetboxObject
	Manufacturer *Manufacturer `json:"manufacturer,omitempty"`
	Model        string        `json:"model,omitempty"`
	Slug         string        `json:"slug,omitempty"`
}

func (dt DeviceType) String() string {
	var manufacturer string
	if dt.Manufacturer != nil {
		manufacturer = dt.Manufacturer.Name
	}
	return fmt.Sprintf("DeviceType{Manufacturer: %s, Model: %s}", manufacturer, dt.Model)
}

func (dt *DeviceType) GetID() int {
	return dt.ID
}
func (dt *DeviceType) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimDeviceType
}
func (dt *DeviceType) GetAPIPath() constants.APIPath {
	return constants.DeviceTypesAPIPath
}

func (dt *DeviceType) GetNetboxObject() *NetboxObject {
	return &dt.NetboxObject
}

type DeviceRole struct {
	NetboxObject
	Name   string          `json:"name,omitempty"`
	Slug   string          `json:"slug,omitempty"`
	Color  constants.Color `json:"color,omitempty"`
	VMRole bool            `json:"vm_role,omitempty"`
}

func (dr DeviceRole) String() string {
	return fmt.Sprintf("DeviceRole{Name: %s}", dr.Name)
}

func (dr *DeviceRole) GetID() int {
	return dr.ID
}
func (dr *DeviceRole) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimDeviceRole
}
func (dr *DeviceRole) GetAPIPath() constants.APIPath {
	return constants.DeviceRolesAPIPath
}

func (dr *DeviceRole) GetNetboxObject() *NetboxObject {
	return &dr.NetboxObject
}

type DeviceAirFlowType struct {
	Choice
}

var (
	FrontToRear = DeviceAirFlowType{Choice{Value: "front-to-rear", Label: "Front to rear"}}
	RearToFront = DeviceAirFlowType{Choice{Value: "rear-to-front", Label: "Rear to front"}}
	LeftToRight = DeviceAirFlowType{Choice{Value: "left-to-right", Label: "Left to right"}}
	RightToLeft = DeviceAirFlowType{Choice{Value: "right-to-left", Label: "Right to left"}}
	SideToRear  = DeviceAirFlowType{Choice{Value: "side-to-rear", Label: "Side to rear"}}
	Passive     = DeviceAirFlowType{Choice{Value: "passive", Label: "Passive"}}
	Mixed       = DeviceAirFlowType{Choice{Value: "mixed", Label: "Mixed"}}
)

type DeviceStatus struct {
	Choice
}

var (
	DeviceStatusOffline         = DeviceStatus{Choice{Value: "offline", Label: "Offline"}}
	DeviceStatusActive          = DeviceStatus{Choice{Value: "active", Label: "Active"}}
	DeviceStatusPlanned         = DeviceStatus{Choice{Value: "planned", Label: "Planned"}}
	DeviceStatusStaged          = DeviceStatus{Choice{Value: "staged", Label: "Staged"}}
	DeviceStatusFailed          = DeviceStatus{Choice{Value: "failed", Label: "Failed"}}
	DeviceStatusInventory       = DeviceStatus{Choice{Value: "inventory", Label: "Inventory"}}
	DeviceStatusDecommissioning = DeviceStatus{
		Choice{Value: "decommissioning", Label: "Decommissioning"},
	}
)

type Device struct {
	NetboxObject

	Name       string      `json:"name,omitempty"`
	DeviceRole *DeviceRole `json:"role,omitempty"`

	DeviceType   *DeviceType        `json:"device_type,omitempty"`
	Airflow      *DeviceAirFlowType `json:"airflow,omitempty"`
	SerialNumber string             `json:"serial,omitempty"`
	AssetTag     string             `json:"asset_tag,omitempty"`

	Site     *Site     `json:"site,omitempty"`
	Location *Location `json:"location,omitempty"`

	Status   *DeviceStatus `json:"status,omitempty"`
	Platform *Platform     `json:"platform,omitempty"`

	PrimaryIPv4 *IPAddress `json:"primary_ip4,omitempty"`
	PrimaryIPv6 *IPAddress `json:"primary_ip6,omitempty"`

	Cluster *Cluster `json:"cluster,omitempty"`

	VirtualChassis *VirtualChassis `json:"virtual_chassis,omitempty"`
	VCPosition     *int            `json:"vc_position,omitempty"`
	VCPriority     *int            `json:"vc_priority,omitempty"`

	Tenant *Tenant `json:"tenant,omitempty"`

	Comments string `json:"comments,omitempty"`
}

func (d Device) String() string {
	return fmt.Sprintf(
		"Device{Name: %s, Type: %s, Role: %s, Site: %s}",
		d.Name,
		d.DeviceType,
		d.DeviceRole,
		d.Site,
	)
}

func (d *Device) GetID() int {
	return d.ID
}
func (d *Device) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimDevice
}
func (d *Device) GetAPIPath() constants.APIPath {
	return constants.DevicesAPIPath
}

func (d *Device) GetPrimaryIPv4Address() *IPAddress {
	return d.PrimaryIPv4
}
func (d *Device) GetPrimaryIPv6Address() *IPAddress {
	return d.PrimaryIPv6
}
func (d *Device) SetPrimaryIPAddress(ip *IPAddress) {
	d.PrimaryIPv4 = ip
}
func (d *Device) SetPrimaryIPv6Address(ip *IPAddress) {
	d.PrimaryIPv6 = ip
}

func (d *Device) GetNetboxObject() *NetboxObject {
	return &d.NetboxObject
}

type InterfaceType struct {
	Choice
}

var (
	VirtualInterfaceType = InterfaceType{Choice{Value: "virtual", Label: "Virtual"}}
	BridgeInterfaceType  = InterfaceType{Choice{Value: "bridge", Label: "Bridge"}}
	LAGInterfaceType     = InterfaceType{
		Choice{Value: "lag", Label: "Link Aggregation Group (LAG)"},
	}

	BASEFXInterfaceType = InterfaceType{
		Choice{Value: "100base-fx", Label: "100BASE-FX (10/100ME FIBER)"},
	}
	BASELFXInterfaceType = InterfaceType{
		Choice{Value: "100base-lfx", Label: "100BASE-LFX (10/100ME FIBER)"},
	}
	BASETXInterfaceType = InterfaceType{
		Choice{Value: "100base-tx", Label: "100BASE-TX (10/100ME)"},
	}
	BASET1InterfaceType = InterfaceType{
		Choice{Value: "100base-t1", Label: "100BASE-T1 (10/100ME Single Pair)"},
	}
	GE1FixedInterfaceType = InterfaceType{
		Choice{Value: "1000base-t", Label: "1000BASE-T (1GE)"},
	}
	GE1GBICInterfaceType  = InterfaceType{Choice{Value: "1000base-x-gbic", Label: "GBIC (1GE)"}}
	GE1SFPInterfaceType   = InterfaceType{Choice{Value: "1000base-x-sfp", Label: "SFP (1GE)"}}
	GE2FixedInterfaceType = InterfaceType{
		Choice{Value: "2.5gbase-t", Label: "2.5GBASE-T (2.5GE)"},
	}
	GE5FixedInterfaceType  = InterfaceType{Choice{Value: "5gbase-t", Label: "5GBASE-T (5GE)"}}
	GE10FixedInterfaceType = InterfaceType{Choice{Value: "10gbase-t", Label: "10GBASE-T (10GE)"}}
	GE10CX4InterfaceType   = InterfaceType{
		Choice{Value: "10gbase-cx4", Label: "10GBASE-CX4 (10GE)"},
	}
	GE10SFPPInterfaceType   = InterfaceType{Choice{Value: "10gbase-x-sfpp", Label: "SFP+ (10GE)"}}
	GE10XFPInterfaceType    = InterfaceType{Choice{Value: "10gbase-x-xfp", Label: "XFP (10GE)"}}
	GE10XENPAKInterfaceType = InterfaceType{
		Choice{Value: "10gbase-x-xenpak", Label: "XENPAK (10GE)"},
	}
	GE10X2InterfaceType    = InterfaceType{Choice{Value: "10gbase-x-x2", Label: "X2 (10GE)"}}
	GE25SFP28InterfaceType = InterfaceType{
		Choice{Value: "25gbase-x-sfp28", Label: "SFP28 (25GE)"},
	}
	GE50SFP56InterfaceType = InterfaceType{
		Choice{Value: "50gbase-x-sfp56", Label: "SFP56 (50GE)"},
	}
	GE40QSFPPlusInterfaceType = InterfaceType{
		Choice{Value: "40gbase-x-qsfpp", Label: "QSFP+ (40GE)"},
	}
	GE50QSFP28InterfaceType = InterfaceType{
		Choice{Value: "50gbase-x-sfp28", Label: "QSFP28 (50GE)"},
	}
	GE100CFPInterfaceType  = InterfaceType{Choice{Value: "100gbase-x-cfp", Label: "CFP (100GE)"}}
	GE100CFP2InterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-cfp2", Label: "CFP2 (100GE)"},
	}
	GE100CFP4InterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-cfp4", Label: "CFP4 (100GE)"},
	}
	GE100CXPInterfaceType  = InterfaceType{Choice{Value: "100gbase-x-cxp", Label: "CXP (100GE)"}}
	GE100CPAKInterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-cpak", Label: "Cisco CPAK (100GE)"},
	}
	GE100DSFPInterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-dsfp", Label: "DSFP (100GE)"},
	}
	GE100SFPDDInterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-sfpdd", Label: "SFP-DD (100GE)"},
	}
	GE100QSFP28InterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-qsfp28", Label: "QSFP28 (100GE)"},
	}
	GE100QSFPDDInterfaceType = InterfaceType{
		Choice{Value: "100gbase-x-qsfpdd", Label: "QSFP-DD (100GE)"},
	}
	GE200CFP2InterfaceType = InterfaceType{
		Choice{Value: "200gbase-x-cfp2", Label: "CFP2 (200GE)"},
	}
	GE200QSFP56InterfaceType = InterfaceType{
		Choice{Value: "200gbase-x-qsfp56", Label: "QSFP56 (200GE)"},
	}
	GE200QSFPDDInterfaceType = InterfaceType{
		Choice{Value: "200gbase-x-qsfpdd", Label: "QSFP-DD (200GE)"},
	}
	GE400CFP2InterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-cfp2", Label: "CFP2 (400GE)"},
	}
	GE400QSFP112InterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-qsfp112", Label: "QSFP112 (400GE)"},
	}
	GE400QSFPDDInterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-qsfpdd", Label: "QSFP-DD (400GE)"},
	}
	GE400OSFPInterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-osfp", Label: "OSFP (400GE)"},
	}
	GE400OSFPRHSInterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-osfp-rhs", Label: "OSFP-RHS (400GE)"},
	}
	GE400CDFPInterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-cdfp", Label: "CDFP (400GE)"},
	}
	GE400CFP8InterfaceType = InterfaceType{
		Choice{Value: "400gbase-x-cfp8", Label: "CPF8 (400GE)"},
	}
	GE800QSFPDDInterfaceType = InterfaceType{
		Choice{Value: "800gbase-x-qsfpdd", Label: "QSFP-DD (800GE)"},
	}
	GE800OSFPInterfaceType = InterfaceType{
		Choice{Value: "800gbase-x-osfp", Label: "OSFP (800GE)"},
	}

	IEEE80211AInterfaceType  = InterfaceType{Choice{Value: "ieee802.11a", Label: "IEEE 802.11a"}}
	IEEE80211GInterfaceType  = InterfaceType{Choice{Value: "ieee802.11g", Label: "IEEE 802.11b/g"}}
	IEEE80211NInterfaceType  = InterfaceType{Choice{Value: "ieee802.11n", Label: "IEEE 802.11n"}}
	IEEE80211ACInterfaceType = InterfaceType{Choice{Value: "ieee802.11ac", Label: "IEEE 802.11ac"}}
	IEEE80211ADInterfaceType = InterfaceType{Choice{Value: "ieee802.11ad", Label: "IEEE 802.11ad"}}
	IEEE80211AXInterfaceType = InterfaceType{Choice{Value: "ieee802.11ax", Label: "IEEE 802.11ax"}}

	GPONInterfaceType = InterfaceType{
		Choice{Value: "gpon", Label: "GPON (2.5 Gbps / 1.25 Gps)"},
	}
	XGPONInterfaceType = InterfaceType{
		Choice{Value: "xg-pon", Label: "XG-PON (10 Gbps / 2.5 Gbps)"},
	}
	XGSPONInterfaceType = InterfaceType{Choice{Value: "xgs-pon", Label: "XGS-PON (10 Gbps)"}}
	NGPON2InterfaceType = InterfaceType{
		Choice{Value: "ng-pon2", Label: "NG-PON2 (TWDM-PON) (4x10 Gbps)"},
	}
	EPONInterfaceType     = InterfaceType{Choice{Value: "epon", Label: "EPON (1 Gbps)"}}
	TenGEPONInterfaceType = InterfaceType{Choice{Value: "10g-epon", Label: "10G-EPON (10 Gbps)"}}

	GSMInterfaceType  = InterfaceType{Choice{Value: "gsm", Label: "GSM"}}
	CDMAInterfaceType = InterfaceType{Choice{Value: "cdma", Label: "CDMA"}}
	LTEInterfaceType  = InterfaceType{Choice{Value: "lte", Label: "LTE"}}

	GFC1SFPInterfaceType      = InterfaceType{Choice{Value: "1gfc-sfp", Label: "SFP (1GFC)"}}
	GFC2SFPInterfaceType      = InterfaceType{Choice{Value: "2gfc-sfp", Label: "SFP (2GFC)"}}
	GFC4SFPInterfaceType      = InterfaceType{Choice{Value: "4gfc-sfp", Label: "SFP (4GFC)"}}
	GFC8SFPPInterfaceType     = InterfaceType{Choice{Value: "8gfc-sfpp", Label: "SFP+ (8GFC)"}}
	GFC16SFPPInterfaceType    = InterfaceType{Choice{Value: "16gfc-sfpp", Label: "SFP+ (16GFC)"}}
	GFC32SFP28InterfaceType   = InterfaceType{Choice{Value: "32gfc-sfp28", Label: "SFP28 (32GFC)"}}
	GFC64QSFPPInterfaceType   = InterfaceType{Choice{Value: "64gfc-qsfpp", Label: "QSFP (64GFC)"}}
	GFC128QSFP28InterfaceType = InterfaceType{
		Choice{Value: "128gfc-qsfp28", Label: "QSFP28 (128GFC)"},
	}

	OtherInterfaceType = InterfaceType{Choice{Value: "other", Label: "Other"}}
)

var IfaceSpeed2IfaceType = map[InterfaceSpeed]*InterfaceType{
	MBPS10:      &BASETXInterfaceType,
	MBPS100:     &BASETXInterfaceType,
	GBPS1:       &GE1FixedInterfaceType,
	GBPS2:       &GFC2SFPInterfaceType,
	GBPS2Point5: &GE2FixedInterfaceType,
	GBPS4:       &GFC4SFPInterfaceType,
	GBPS5:       &GE5FixedInterfaceType,
	GBPS8:       &GFC8SFPPInterfaceType,
	GBPS10:      &GE10SFPPInterfaceType,
	GBPS16:      &GFC16SFPPInterfaceType,
	GBPS25:      &GE25SFP28InterfaceType,
	GBPS32:      &GFC32SFP28InterfaceType,
	GBPS40:      &GE40QSFPPlusInterfaceType,
	GBPS50:      &GE50QSFP28InterfaceType,
	GBPS64:      &GFC64QSFPPInterfaceType,
	GBPS100:     &GE100QSFP28InterfaceType,
	GBPS128:     &GFC128QSFP28InterfaceType,
	GBPS200:     &GE200QSFP56InterfaceType,
	GBPS400:     &GE400QSFPDDInterfaceType,
	GBPS800:     &GE800QSFPDDInterfaceType,
}

type InterfaceSpeed int64

const (
	MBPS10      InterfaceSpeed = 10000
	MBPS100     InterfaceSpeed = 100000
	GBPS1       InterfaceSpeed = 1000000
	GBPS2       InterfaceSpeed = 2000000
	GBPS2Point5 InterfaceSpeed = 2500000
	GBPS4       InterfaceSpeed = 4000000
	GBPS5       InterfaceSpeed = 5000000
	GBPS8       InterfaceSpeed = 8000000
	GBPS10      InterfaceSpeed = 10000000
	GBPS16      InterfaceSpeed = 16000000
	GBPS25      InterfaceSpeed = 25000000
	GBPS32      InterfaceSpeed = 32000000
	GBPS40      InterfaceSpeed = 40000000
	GBPS50      InterfaceSpeed = 50000000
	GBPS64      InterfaceSpeed = 64000000
	GBPS100     InterfaceSpeed = 100000000
	GBPS128     InterfaceSpeed = 128000000
	GBPS200     InterfaceSpeed = 200000000
	GBPS400     InterfaceSpeed = 400000000
	GBPS800     InterfaceSpeed = 800000000
)

type InterfaceMode struct {
	Choice
}

var (
	InterfaceModeAccess    = InterfaceMode{Choice{Value: "access", Label: "Access"}}
	InterfaceModeTagged    = InterfaceMode{Choice{Value: "tagged", Label: "Tagged"}}
	InterfaceModeTaggedAll = InterfaceMode{Choice{Value: "tagged-all", Label: "Tagged (All)"}}
)

type InterfaceDuplex struct {
	Choice
}

var (
	DuplexHalf = InterfaceDuplex{Choice{Value: "half", Label: "Half"}}
	DuplexFull = InterfaceDuplex{Choice{Value: "full", Label: "Full"}}
	DuplexAuto = InterfaceDuplex{Choice{Value: "auto", Label: "Auto"}}
)

type Interface struct {
	NetboxObject
	Device            *Device        `json:"device,omitempty"`
	Name              string         `json:"name,omitempty"`
	Status            bool           `json:"enabled,omitempty"`
	Type              *InterfaceType `json:"type,omitempty"`
	Speed             InterfaceSpeed `json:"speed,omitempty"`
	ParentInterface   *Interface     `json:"parent,omitempty"`
	BridgedInterface  *Interface     `json:"bridge,omitempty"`
	LAG               *Interface     `json:"lag,omitempty"`
	MTU               int            `json:"mtu,omitempty"`
	PrimaryMACAddress *MACAddress    `json:"primary_mac_address,omitempty"`

	Duplex *InterfaceDuplex `json:"duplex,omitempty"`

	Mode         *InterfaceMode          `json:"mode,omitempty"`
	TaggedVlans  []*Vlan                 `json:"tagged_vlans,omitempty"`
	UntaggedVlan *Vlan                   `json:"untagged_vlan,omitempty"`
	Vdcs         []*VirtualDeviceContext `json:"vdcs,omitempty"`
}

func (i Interface) String() string {
	return fmt.Sprintf(
		"Interface{Name: %s, Device: %s, Type: %s}",
		i.Name,
		i.Device.Name,
		i.Type.Label,
	)
}

func (i *Interface) GetID() int {
	return i.ID
}
func (i *Interface) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimInterface
}
func (i *Interface) GetAPIPath() constants.APIPath {
	return constants.InterfacesAPIPath
}

func (i *Interface) GetNetboxObject() *NetboxObject {
	return &i.NetboxObject
}

func (i *Interface) GetPrimaryMACAddress() *MACAddress {
	return i.PrimaryMACAddress
}

func (i *Interface) SetPrimaryMACAddress(mac *MACAddress) {
	i.PrimaryMACAddress = mac
}

type VDCStatus struct {
	Choice
}

var (
	VDCStatusActive  = VDCStatus{Choice{Value: "active", Label: "Active"}}
	VDCStatusPlanned = VDCStatus{Choice{Value: "planned", Label: "Planned"}}
	VDCStatusOffline = VDCStatus{Choice{Value: "offline", Label: "Offline"}}
)

type VirtualDeviceContext struct {
	NetboxObject
	Name        string     `json:"name,omitempty"`
	Device      *Device    `json:"device,omitempty"`
	Status      *VDCStatus `json:"status,omitempty"`
	Identifier  int        `json:"identifier,omitempty"`
	Tenant      *Tenant    `json:"tenant,omitempty"`
	PrimaryIPv4 *IPAddress `json:"primary_ipv4,omitempty"`
	PrimaryIPv6 *IPAddress `json:"primary_ipv6,omitempty"`
}

func (vdc VirtualDeviceContext) String() string {
	return fmt.Sprintf(
		"VirtualDeviceContext{Name: %s, Device: %s, Status: %s}",
		vdc.Name,
		vdc.Device,
		vdc.Status,
	)
}

func (vdc *VirtualDeviceContext) GetID() int {
	return vdc.ID
}
func (vdc *VirtualDeviceContext) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimVirtualDeviceContext
}
func (vdc *VirtualDeviceContext) GetAPIPath() constants.APIPath {
	return constants.VirtualDeviceContextsAPIPath
}

func (vdc *VirtualDeviceContext) GetNetboxObject() *NetboxObject {
	return &vdc.NetboxObject
}

type MACAddress struct {
	NetboxObject
	MAC                string                `json:"mac_address,omitempty"`
	AssignedObjectType constants.ContentType `json:"assigned_object_type,omitempty"`
	AssignedObjectID   int                   `json:"assigned_object_id,omitempty"`
}

func (m MACAddress) String() string {
	return fmt.Sprintf(
		"MACAddress{MAC: %s, AssignedObjectType: %s, AssignedObjectID: %d}",
		m.MAC,
		m.AssignedObjectType,
		m.AssignedObjectID,
	)
}

func (m *MACAddress) GetID() int {
	return m.ID
}
func (m *MACAddress) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimMACAddress
}
func (m *MACAddress) GetAPIPath() constants.APIPath {
	return constants.MACAddressesAPIPath
}

func (m *MACAddress) GetNetboxObject() *NetboxObject {
	return &m.NetboxObject
}

type VirtualChassis struct {
	NetboxObject
	Name     string  `json:"name,omitempty"`
	Domain   string  `json:"domain,omitempty"`
	Master   *Device `json:"master,omitempty"`
	Comments string  `json:"comments,omitempty"`
}

func (vc VirtualChassis) String() string {
	return fmt.Sprintf("VirtualChassis{Name: %s, Domain: %s}", vc.Name, vc.Domain)
}

func (vc *VirtualChassis) GetID() int {
	return vc.ID
}

func (vc *VirtualChassis) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimVirtualChassis
}

func (vc *VirtualChassis) GetAPIPath() constants.APIPath {
	return constants.VirtualChassisAPIPath
}

func (vc *VirtualChassis) GetNetboxObject() *NetboxObject {
	return &vc.NetboxObject
}

type CableStatus struct {
	Choice
}

var (
	CableStatusConnected       = CableStatus{Choice{Value: "connected", Label: "Connected"}}
	CableStatusPlanned         = CableStatus{Choice{Value: "planned", Label: "Planned"}}
	CableStatusDecommissioning = CableStatus{Choice{Value: "decommissioning", Label: "Decommissioning"}}
)

type CableTermination struct {
	ObjectType constants.ContentType `json:"object_type"`
	ObjectID   int                   `json:"object_id"`
}

type Cable struct {
	NetboxObject
	Type          string             `json:"type,omitempty"`
	Status        *CableStatus       `json:"status,omitempty"`
	Tenant        *Tenant            `json:"tenant,omitempty"`
	Label         string             `json:"label,omitempty"`
	Color         constants.Color    `json:"color,omitempty"`
	ATerminations []CableTermination `json:"a_terminations,omitempty"`
	BTerminations []CableTermination `json:"b_terminations,omitempty"`
	Comments      string             `json:"comments,omitempty"`
}

func (c Cable) String() string {
	return fmt.Sprintf(
		"Cable{Label: %s, A: %v, B: %v}",
		c.Label,
		c.ATerminations,
		c.BTerminations,
	)
}

func (c *Cable) GetID() int {
	return c.ID
}

func (c *Cable) GetObjectType() constants.ContentType {
	return constants.ContentTypeDcimCable
}

func (c *Cable) GetAPIPath() constants.APIPath {
	return constants.CablesAPIPath
}

func (c *Cable) GetNetboxObject() *NetboxObject {
	return &c.NetboxObject
}
