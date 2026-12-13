package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type IPAddressStatus struct {
	Choice
}

var (
	IPAddressStatusActive     = IPAddressStatus{Choice{Value: "active", Label: "Active"}}
	IPAddressStatusReserved   = IPAddressStatus{Choice{Value: "reserved", Label: "Reserved"}}
	IPAddressStatusDeprecated = IPAddressStatus{Choice{Value: "deprecated", Label: "Deprecated"}}
	IPAddressStatusDHCP       = IPAddressStatus{Choice{Value: "dhcp", Label: "DHCP"}}
	IPAddressStatusSLAAC      = IPAddressStatus{Choice{Value: "slaac", Label: "SLAAC"}}
)

type IPAddressRole struct {
	Choice
}

var (
	IPAddressRoleLoopback  = IPAddressRole{Choice{Value: "loopback", Label: "Loopback"}}
	IPAddressRoleSecondary = IPAddressRole{Choice{Value: "secondary", Label: "Secondary"}}
	IPAddressRoleAnycast   = IPAddressRole{Choice{Value: "anycast", Label: "Anycast"}}
	IPAddressRoleVIP       = IPAddressRole{Choice{Value: "vip", Label: "VIP"}}
	IPAddressRoleVRRP      = IPAddressRole{Choice{Value: "vrrp", Label: "VRRP"}}
	IPAddressRoleHSRP      = IPAddressRole{Choice{Value: "hsrp", Label: "HSRP"}}
	IPAddressRoleGLBP      = IPAddressRole{Choice{Value: "glbp", Label: "GLBP"}}
	IPAddressRoleCARP      = IPAddressRole{Choice{Value: "carp", Label: "CARP"}}
)

type IPAddress struct {
	NetboxObject
	Address            string                `json:"address,omitempty"`
	Status             *IPAddressStatus      `json:"status,omitempty"`
	Role               *IPAddressRole        `json:"role,omitempty"`
	DNSName            string                `json:"dns_name,omitempty"`
	Tenant             *Tenant               `json:"tenant,omitempty"`
	VRF                *VRF                  `json:"vrf,omitempty"`
	AssignedObjectType constants.ContentType `json:"assigned_object_type,omitempty"`
	AssignedObjectID   int                   `json:"assigned_object_id,omitempty"`
}

func (ip IPAddress) String() string {
	return fmt.Sprintf(
		"IPAddress{ID: %d, Address: %s, Status: %s, DNSName: %s}",
		ip.ID,
		ip.Address,
		ip.Status,
		ip.DNSName,
	)
}

func (ip *IPAddress) GetID() int {
	return ip.ID
}
func (ip *IPAddress) GetObjectType() constants.ContentType {
	return constants.ContentTypeIpamIPAddress
}
func (ip *IPAddress) GetAPIPath() constants.APIPath {
	return constants.IPAddressesAPIPath
}

func (ip *IPAddress) GetNetboxObject() *NetboxObject {
	return &ip.NetboxObject
}

type VRF struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	RD   string `json:"rd,omitempty"`
}

func (v VRF) String() string {
	return fmt.Sprintf("VRF{ID: %d, Name: %s, RD: %s}", v.ID, v.Name, v.RD)
}

func (v *VRF) GetID() int                           { return v.ID }
func (v *VRF) GetObjectType() constants.ContentType { return constants.ContentTypeIpamVRF }
func (v *VRF) GetAPIPath() constants.APIPath        { return constants.VRFsAPIPath }
func (v *VRF) GetNetboxObject() *NetboxObject       { return &v.NetboxObject }

type VidRange [2]int

type VlanGroup struct {
	NetboxObject
	Name      string                `json:"name,omitempty"`
	Slug      string                `json:"slug,omitempty"`
	VidRanges []VidRange            `json:"vid_ranges,omitempty"`
	ScopeType constants.ContentType `json:"scope_type,omitempty"`
	ScopeID   int                   `json:"scope_id,omitempty"`
}

func (vg VlanGroup) String() string {
	return fmt.Sprintf("VlanGroup{Name: %s, VidRanges: %v}", vg.Name, vg.VidRanges)
}

func (vg *VlanGroup) GetID() int {
	return vg.ID
}
func (vg *VlanGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeIpamVlanGroup
}
func (vg *VlanGroup) GetAPIPath() constants.APIPath {
	return constants.VlanGroupsAPIPath
}

func (vg *VlanGroup) GetNetboxObject() *NetboxObject {
	return &vg.NetboxObject
}

type VlanStatus struct {
	Choice
}

var (
	VlanStatusActive     = VlanStatus{Choice{Value: "active", Label: "Active"}}
	VlanStatusReserved   = VlanStatus{Choice{Value: "reserved", Label: "Reserved"}}
	VlanStatusDeprecated = VlanStatus{Choice{Value: "deprecated", Label: "Deprecated"}}
)

type Vlan struct {
	NetboxObject
	Name     string      `json:"name,omitempty"`
	Vid      int         `json:"vid,omitempty"`
	Group    *VlanGroup  `json:"group,omitempty"`
	Status   *VlanStatus `json:"status,omitempty"`
	Tenant   *Tenant     `json:"tenant,omitempty"`
	Site     *Site       `json:"site,omitempty"`
	Comments string      `json:"comments,omitempty"`
}

func (v Vlan) String() string {
	var group string
	if v.Group != nil {
		group = v.Group.Name
	}
	return fmt.Sprintf(
		"Vlan{ID: %d, Name: %s, Vid: %d, Group: %s}",
		v.ID, v.Name, v.Vid, group)
}

func (v *Vlan) GetID() int {
	return v.ID
}
func (v *Vlan) GetObjectType() constants.ContentType {
	return constants.ContentTypeIpamVlan
}
func (v *Vlan) GetAPIPath() constants.APIPath {
	return constants.VlansAPIPath
}

func (v *Vlan) GetNetboxObject() *NetboxObject {
	return &v.NetboxObject
}

type IPRange struct {
	NetboxObject
}

type PrefixStatus struct {
	Choice
}

var (
	PrefixStatusContainer  = PrefixStatus{Choice{Value: "container", Label: "Container"}}
	PrefixStatusActive     = PrefixStatus{Choice{Value: "active", Label: "Active"}}
	PrefixStatusReserved   = PrefixStatus{Choice{Value: "reserved", Label: "Reserved"}}
	PrefixStatusDeprecated = PrefixStatus{Choice{Value: "deprecated", Label: "Deprecated"}}
)

type Prefix struct {
	NetboxObject
	Prefix string        `json:"prefix,omitempty"`
	Status *PrefixStatus `json:"status,omitempty"`

	ScopeID   int                   `json:"scope_id,omitempty"`
	ScopeType constants.ContentType `json:"scope_type,omitempty"`

	Vlan *Vlan `json:"vlan,omitempty"`

	Tenant *Tenant `json:"tenant,omitempty"`

	VRF *VRF `json:"vrf,omitempty"`

	Comments string `json:"comments,omitempty"`
}

func (p Prefix) String() string {
	return fmt.Sprintf("Prefix{Prefix: %s}", p.Prefix)
}

func (p *Prefix) GetID() int {
	return p.ID
}
func (p *Prefix) GetObjectType() constants.ContentType {
	return constants.ContentTypeIpamPrefix
}
func (p *Prefix) GetAPIPath() constants.APIPath {
	return constants.PrefixesAPIPath
}

func (p *Prefix) GetNetboxObject() *NetboxObject {
	return &p.NetboxObject
}
