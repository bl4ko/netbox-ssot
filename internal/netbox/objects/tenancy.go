package objects

import (
	"fmt"

	"github.com/bl4ko/netbox-ssot/internal/constants"
)

type TenantGroup struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (tg *TenantGroup) GetID() int {
	return tg.ID
}
func (tg *TenantGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyTenantGroup
}
func (tg *TenantGroup) GetAPIPath() constants.APIPath {
	return constants.TenantGroupsAPIPath
}

func (tg *TenantGroup) GetNetboxObject() *NetboxObject {
	return &tg.NetboxObject
}

type Tenant struct {
	NetboxObject
	Name  string       `json:"name,omitempty"`
	Slug  string       `json:"slug,omitempty"`
	Group *TenantGroup `json:"group,omitempty"`
}

func (t Tenant) String() string {
	return fmt.Sprintf("Tenant{Name: %s}", t.Name)
}

func (t *Tenant) GetID() int {
	return t.ID
}
func (t *Tenant) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyTenant
}
func (t *Tenant) GetAPIPath() constants.APIPath {
	return constants.TenantsAPIPath
}

func (t *Tenant) GetNetboxObject() *NetboxObject {
	return &t.NetboxObject
}

type ContactGroup struct {
	NetboxObject
	Name   string        `json:"name,omitempty"`
	Slug   string        `json:"slug,omitempty"`
	Parent *ContactGroup `json:"parent,omitempty"`
}

func (cg ContactGroup) String() string {
	return fmt.Sprintf("ContactGroup{Name: %s}", cg.Name)
}

func (cg *ContactGroup) GetID() int {
	return cg.ID
}
func (cg *ContactGroup) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyContactGroup
}

func (cg *ContactGroup) GetNetboxObject() *NetboxObject {
	return &cg.NetboxObject
}

const (
	AdminContactRoleName = "Admin"
)

type ContactRole struct {
	NetboxObject
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
}

func (cr ContactRole) String() string {
	return fmt.Sprintf("ContactRole{Name: %s}", cr.Name)
}

func (cr *ContactRole) GetID() int {
	return cr.ID
}
func (cr *ContactRole) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyContactRole
}

func (cr *ContactRole) GetNetboxObject() *NetboxObject {
	return &cr.NetboxObject
}

type Contact struct {
	NetboxObject
	Name     string `json:"name,omitempty"`
	Title    string `json:"title,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Email    string `json:"email,omitempty"`
	Address  string `json:"address,omitempty"`
	Link     string `json:"link,omitempty"`
	Comments string `json:"comments,omitempty"`
}

func (c Contact) String() string {
	return fmt.Sprintf("Contact{Name: %s}", c.Name)
}

func (c *Contact) GetID() int {
	return c.ID
}
func (c *Contact) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyContact
}
func (c *Contact) GetAPIPath() constants.APIPath {
	return constants.ContactsAPIPath
}

func (c *Contact) GetNetboxObject() *NetboxObject {
	return &c.NetboxObject
}

type ContactAssignmentPriority struct {
	Choice
}

var (
	ContactAssignmentPriorityPrimary = ContactAssignmentPriority{
		Choice{Value: "primary", Label: "Primary"},
	}
	ContactAssignmentPrioritySecondary = ContactAssignmentPriority{
		Choice{Value: "secondary", Label: "Secondary"},
	}
	ContactAssignmentPriorityTertiary = ContactAssignmentPriority{
		Choice{Value: "tertiary", Label: "Tertiary"},
	}
	ContactAssignmentPriorityInactive = ContactAssignmentPriority{
		Choice{Value: "inactive", Label: "Inactive"},
	}
)

type ContactAssignment struct {
	NetboxObject
	ModelType constants.ContentType      `json:"object_type,omitempty"`
	ObjectID  int                        `json:"object_id,omitempty"`
	Contact   *Contact                   `json:"contact,omitempty"`
	Role      *ContactRole               `json:"role,omitempty"`
	Priority  *ContactAssignmentPriority `json:"priority,omitempty"`
}

func (ca ContactAssignment) String() string {
	return fmt.Sprintf(
		"ContactAssignment{ObjectType: %s, ObjectID: %d, %v, %v}",
		ca.ModelType,
		ca.ObjectID,
		ca.Contact,
		ca.Role,
	)
}

func (ca *ContactAssignment) GetID() int {
	return ca.ID
}
func (ca *ContactAssignment) GetObjectType() constants.ContentType {
	return constants.ContentTypeTenancyContactAssignment
}
func (ca *ContactAssignment) GetAPIPath() constants.APIPath {
	return constants.ContactAssignmentsAPIPath
}

func (ca *ContactAssignment) GetNetboxObject() *NetboxObject {
	return &ca.NetboxObject
}
