package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type ClusterGroup struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (cg ClusterGroup) String() string {
	return fmt.Sprintf("ClusterGroup{Name: %s}", cg.Name)
}

func (cg *ClusterGroup) GetID() int {
	return cg.ID
}
func (cg *ClusterGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationClusterGroup
}
func (cg *ClusterGroup) GetAPIPath() constants.APIPath {
	return constants.ClusterGroupsAPIPath
}

func (cg *ClusterGroup) GetNetboxObject() *NetboxObject {
	return &cg.NetboxObject
}

type ClusterType struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (ct ClusterType) String() string {
	return fmt.Sprintf("ClusterType{Name: %s}", ct.Name)
}

func (ct *ClusterType) GetID() int {
	return ct.ID
}
func (ct *ClusterType) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationClusterType
}
func (ct *ClusterType) GetAPIPath() constants.APIPath {
	return constants.ClusterTypesAPIPath
}

func (ct *ClusterType) GetNetboxObject() *NetboxObject {
	return &ct.NetboxObject
}

type ClusterStatus struct {
	Choice
}

var (
	ClusterStatusActive  = ClusterStatus{Choice{Value: "active", Label: "Active"}}
	ClusterStatusOffline = ClusterStatus{Choice{Value: "offline", Label: "Offline"}}
)

type Cluster struct {
	NetboxObject
	Name        string                `json:"name,omitempty"`
	Type        *ClusterType          `json:"type,omitempty"`
	Group       *ClusterGroup         `json:"group,omitempty"`
	ScopeType   constants.ContentType `json:"scope_type,omitempty"`
	ScopeID     int                   `json:"scope_id,omitempty"`
	Status      ClusterStatus         `json:"status,omitempty"`
	TenantGroup *TenantGroup          `json:"tenant_group,omitempty"`
	Tenant      *Tenant               `json:"tenant,omitempty"`
}

func (c Cluster) String() string {
	return fmt.Sprintf("Cluster{Name: %s, Type: %s}", c.Name, c.Type)
}

func (c *Cluster) GetID() int {
	return c.ID
}
func (c *Cluster) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationCluster
}
func (c *Cluster) GetAPIPath() constants.APIPath {
	return constants.ClustersAPIPath
}

func (c *Cluster) GetNetboxObject() *NetboxObject {
	return &c.NetboxObject
}

type VMStatus struct {
	Choice
}

var (
	VMStatusActive  = VMStatus{Choice{Value: "active", Label: "Active"}}
	VMStatusOffline = VMStatus{Choice{Value: "offline", Label: "Offline"}}
)

type VM struct {
	NetboxObject
	Name   string    `json:"name,omitempty"`
	Status *VMStatus `json:"status,omitempty"`

	Site    *Site    `json:"site,omitempty"`
	Cluster *Cluster `json:"cluster,omitempty"`
	Host    *Device  `json:"device,omitempty"`

	TenantGroup *TenantGroup `json:"tenant_group,omitempty"`
	Tenant      *Tenant      `json:"tenant,omitempty"`

	Platform    *Platform  `json:"platform,omitempty"`
	PrimaryIPv4 *IPAddress `json:"primary_ip4,omitempty"`
	PrimaryIPv6 *IPAddress `json:"primary_ip6,omitempty"`

	VCPUs  float32     `json:"vcpus,omitempty"`
	Memory int         `json:"memory,omitempty"`
	Disk   int         `json:"disk,omitempty"`
	Role   *DeviceRole `json:"role,omitempty"`

	Comments string `json:"comments,omitempty"`
}

func (vm VM) String() string {
	return fmt.Sprintf("VM{Name: %s, Cluster: %s}", vm.Name, vm.Cluster)
}

func (vm *VM) GetID() int {
	return vm.ID
}
func (vm *VM) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationVirtualMachine
}
func (vm *VM) GetAPIPath() constants.APIPath {
	return constants.VirtualMachinesAPIPath
}

func (vm *VM) GetPrimaryIPv4Address() *IPAddress {
	return vm.PrimaryIPv4
}
func (vm *VM) GetPrimaryIPv6Address() *IPAddress {
	return vm.PrimaryIPv6
}
func (vm *VM) SetPrimaryIPAddress(ip *IPAddress) {
	vm.PrimaryIPv4 = ip
}
func (vm *VM) SetPrimaryIPv6Address(ip *IPAddress) {
	vm.PrimaryIPv6 = ip
}

func (vm *VM) GetNetboxObject() *NetboxObject {
	return &vm.NetboxObject
}

type VMInterfaceMode struct {
	Choice
}

var (
	VMInterfaceModeAccess    = VMInterfaceMode{Choice{Value: "access", Label: "Access"}}
	VMInterfaceModeTagged    = VMInterfaceMode{Choice{Value: "tagged", Label: "Tagged"}}
	VMInterfaceModeTaggedAll = VMInterfaceMode{Choice{Value: "tagged-all", Label: "Tagged (All)"}}
)

type VMInterface struct {
	NetboxObject
	VM                *VM              `json:"virtual_machine,omitempty"`
	Name              string           `json:"name,omitempty"`
	PrimaryMACAddress *MACAddress      `json:"primary_mac_address,omitempty"`
	MTU               int              `json:"mtu,omitempty"`
	Enabled           bool             `json:"enabled,omitempty"`
	ParentInterface   *VMInterface     `json:"parent,omitempty"`
	BridgedInterface  *VMInterface     `json:"bridge,omitempty"`
	Mode              *VMInterfaceMode `json:"mode,omitempty"`
	TaggedVlans       []*Vlan          `json:"tagged_vlans,omitempty"`
	UntaggedVlan      *Vlan            `json:"untagged_vlan,omitempty"`
}

func (vmi VMInterface) String() string {
	var vm string
	if vmi.VM != nil {
		vm = vmi.VM.Name
	}
	return fmt.Sprintf("VMInterface{Name: %s, VM: %s}", vmi.Name, vm)
}

func (vmi *VMInterface) GetID() int {
	return vmi.ID
}
func (vmi *VMInterface) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationVMInterface
}
func (vmi *VMInterface) GetAPIPath() constants.APIPath {
	return constants.VMInterfacesAPIPath
}

func (vmi *VMInterface) GetPrimaryMACAddress() *MACAddress {
	return vmi.PrimaryMACAddress
}
func (vmi *VMInterface) SetPrimaryMACAddress(mac *MACAddress) {
	vmi.PrimaryMACAddress = mac
}

func (vmi *VMInterface) GetNetboxObject() *NetboxObject {
	return &vmi.NetboxObject
}

type VirtualDisk struct {
	NetboxObject
	VM   *VM    `json:"virtual_machine,omitempty"`
	Name string `json:"name,omitempty"`
	Size int    `json:"size,omitempty"`
}

func (vd VirtualDisk) String() string {
	return fmt.Sprintf(
		"VirtualDisk{Name: %s, VM: %s}",
		vd.Name,
		vd.VM.Name,
	)
}

func (vd *VirtualDisk) GetID() int {
	return vd.ID
}

func (vd *VirtualDisk) GetObjectType() constants.ContentType {
	return constants.ContentTypeVirtualizationVirtualDisk
}

func (vd *VirtualDisk) GetAPIPath() constants.APIPath {
	return constants.VirtualDisksAPIPath
}

func (vd *VirtualDisk) GetNetboxObject() *NetboxObject {
	return &vd.NetboxObject
}
