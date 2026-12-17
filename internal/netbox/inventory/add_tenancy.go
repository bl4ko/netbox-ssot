package inventory

import (
	"context"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddTenant(
	ctx context.Context,
	newTenant *objects.Tenant,
) (*objects.Tenant, error) {
	newTenant.AddTag(nbi.SsotTag)
	nbi.tenantsLock.Lock()
	defer nbi.tenantsLock.Unlock()
	if _, ok := nbi.tenantsIndexByName[newTenant.Name]; ok {
		oldTenant := nbi.tenantsIndexByName[newTenant.Name]
		if !nbi.isSSOTManaged(&oldTenant.NetboxObject) {
			return oldTenant, nil
		}
		if oldTenant.Slug != "" {
			newTenant.Slug = oldTenant.Slug
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newTenant,
			oldTenant,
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
				"Tenant %s already exists in Netbox but is out of date. Patching it...",
				newTenant.Name,
			)
			patchedTenant, err := service.Patch[objects.Tenant](
				ctx,
				nbi.NetboxAPI,
				oldTenant.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.tenantsIndexByName[newTenant.Name] = patchedTenant
		} else {
			nbi.Logger.Debugf(ctx, "Tenant %s already exists in Netbox and is up to date...", newTenant.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Tenant %s does not exist in Netbox. Creating it...", newTenant.Name)
		createdTag, err := service.Create(ctx, nbi.NetboxAPI, newTenant)
		if err != nil {
			return nil, err
		}
		nbi.tenantsIndexByName[newTenant.Name] = createdTag
	}
	return nbi.tenantsIndexByName[newTenant.Name], nil
}

func (nbi *NetboxInventory) AddContactRole(
	ctx context.Context,
	newContactRole *objects.ContactRole,
) (*objects.ContactRole, error) {
	newContactRole.AddTag(nbi.SsotTag)
	if err := addSourceNameCustomField(ctx, &newContactRole.NetboxObject); err != nil {
		return nil, err
	}
	nbi.contactRolesLock.Lock()
	defer nbi.contactRolesLock.Unlock()
	if _, ok := nbi.contactRolesIndexByName[newContactRole.Name]; ok {
		oldContactRole := nbi.contactRolesIndexByName[newContactRole.Name]
		if !nbi.isSSOTManaged(&oldContactRole.NetboxObject) {
			return oldContactRole, nil
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newContactRole,
			oldContactRole,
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
				"Contact role %s already exists in Netbox but is out of date. Patching it...",
				newContactRole.Name,
			)
			patchedContactRole, err := service.Patch[objects.ContactRole](
				ctx,
				nbi.NetboxAPI,
				oldContactRole.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.contactRolesIndexByName[newContactRole.Name] = patchedContactRole
		} else {
			nbi.Logger.Debugf(ctx, "Contact role %s already exists in Netbox and is up to date...", newContactRole.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Contact role %s does not exist in Netbox. Creating it...", newContactRole.Name)
		newContactRole, err := service.Create(ctx, nbi.NetboxAPI, newContactRole)
		if err != nil {
			return nil, err
		}
		nbi.contactRolesIndexByName[newContactRole.Name] = newContactRole
	}
	return nbi.contactRolesIndexByName[newContactRole.Name], nil
}

func (nbi *NetboxInventory) AddContactGroup(
	ctx context.Context,
	newContactGroup *objects.ContactGroup,
) (*objects.ContactGroup, error) {
	newContactGroup.AddTag(nbi.SsotTag)
	nbi.contactGroupsLock.Lock()
	defer nbi.contactGroupsLock.Unlock()
	if _, ok := nbi.contactGroupsIndexByName[newContactGroup.Name]; ok {
		oldContactGroup := nbi.contactGroupsIndexByName[newContactGroup.Name]
		if !nbi.isSSOTManaged(&oldContactGroup.NetboxObject) {
			return oldContactGroup, nil
		}
		diffMap, err := utils.JSONDiffMapExceptID(
			newContactGroup,
			oldContactGroup,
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
				"Contact group %s already exists in Netbox but is out of date. Patching it...",
				newContactGroup.Name,
			)
			patchedContactGroup, err := service.Patch[objects.ContactGroup](
				ctx,
				nbi.NetboxAPI,
				oldContactGroup.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.contactGroupsIndexByName[newContactGroup.Name] = patchedContactGroup
		} else {
			nbi.Logger.Debugf(ctx, "Contact group %s already exists in Netbox and is up to date...", newContactGroup.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Contact group %s does not exist in Netbox. Creating it...", newContactGroup.Name)
		newContactGroup, err := service.Create(ctx, nbi.NetboxAPI, newContactGroup)
		if err != nil {
			return nil, err
		}
		nbi.contactGroupsIndexByName[newContactGroup.Name] = newContactGroup
	}
	return nbi.contactGroupsIndexByName[newContactGroup.Name], nil
}

func (nbi *NetboxInventory) AddContact(
	ctx context.Context,
	newContact *objects.Contact,
) (*objects.Contact, error) {
	newContact.AddTag(nbi.SsotTag)
	newContact.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.contactsLock.Lock()
	defer nbi.contactsLock.Unlock()
	if _, ok := nbi.contactsIndexByName[newContact.Name]; ok {
		oldContact := nbi.contactsIndexByName[newContact.Name]
		if !nbi.isSSOTManaged(&oldContact.NetboxObject) {
			return oldContact, nil
		}
		nbi.OrphanManager.RemoveItem(oldContact)
		diffMap, err := utils.JSONDiffMapExceptID(
			newContact,
			oldContact,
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
				"Contact %s already exists in Netbox but is out of date. Patching it...",
				newContact.Name,
			)
			patchedContact, err := service.Patch[objects.Contact](
				ctx,
				nbi.NetboxAPI,
				oldContact.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.contactsIndexByName[newContact.Name] = patchedContact
		} else {
			nbi.Logger.Debugf(ctx, "Contact %s already exists in Netbox and is up to date...", newContact.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Contact %s does not exist in Netbox. Creating it...", newContact.Name)
		createdContact, err := service.Create(ctx, nbi.NetboxAPI, newContact)
		if err != nil {
			return nil, err
		}
		nbi.contactsIndexByName[newContact.Name] = createdContact
	}
	return nbi.contactsIndexByName[newContact.Name], nil
}

func (nbi *NetboxInventory) AddContactAssignment(
	ctx context.Context,
	newCA *objects.ContactAssignment,
) (*objects.ContactAssignment, error) {
	newCA.AddTag(nbi.SsotTag)
	newCA.SetCustomField(constants.CustomFieldOrphanLastSeenName, nil)
	nbi.contactAssignmentsLock.Lock()
	defer nbi.contactAssignmentsLock.Unlock()
	if nbi.contactAssignmentsIndex[newCA.ModelType] == nil {
		nbi.contactAssignmentsIndex[newCA.ModelType] = make(
			map[int]map[int]map[int]*objects.ContactAssignment,
		)
	}
	if nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID] == nil {
		nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID] = make(
			map[int]map[int]*objects.ContactAssignment,
		)
	}
	if nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID] == nil {
		nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID] = make(
			map[int]*objects.ContactAssignment,
		)
	}
	newCA.Tags = append(newCA.Tags, nbi.SsotTag)
	if _, ok := nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID][newCA.Role.ID]; ok {
		oldCA := nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID][newCA.Role.ID]
		if !nbi.isSSOTManaged(&oldCA.NetboxObject) {
			return oldCA, nil
		}
		nbi.OrphanManager.RemoveItem(oldCA)
		diffMap, err := utils.JSONDiffMapExceptID(
			newCA,
			oldCA,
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
				"ContactAssignment %d already exists in Netbox but is out of date. Patching it...",
				newCA.ID,
			)
			patchedCA, err := service.Patch[objects.ContactAssignment](
				ctx,
				nbi.NetboxAPI,
				oldCA.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID][newCA.Role.ID] = patchedCA
		} else {
			nbi.Logger.Debugf(ctx, "ContactAssignment %d already exists in Netbox and is up to date...", newCA.ID)
		}
	} else {
		nbi.Logger.Debugf(ctx, "ContactAssignment %s does not exist in Netbox. Creating it...", newCA)
		newCA, err := service.Create(ctx, nbi.NetboxAPI, newCA)
		if err != nil {
			return nil, err
		}
		nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID][newCA.Role.ID] = newCA
	}
	return nbi.contactAssignmentsIndex[newCA.ModelType][newCA.ObjectID][newCA.Contact.ID][newCA.Role.ID], nil
}
