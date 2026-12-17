package inventory

import (
	"context"
	"fmt"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func (nbi *NetboxInventory) AddTag(ctx context.Context, newTag *objects.Tag) (*objects.Tag, error) {
	nbi.tagsLock.Lock()
	defer nbi.tagsLock.Unlock()
	if _, ok := nbi.tagsIndexByName[newTag.Name]; ok {
		oldTag := nbi.tagsIndexByName[newTag.Name]
		diffMap, err := utils.JSONDiffMapExceptID(
			newTag,
			oldTag,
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
				"Tag %s already exists in Netbox but is out of date. Patching it... ",
				newTag.Name,
			)
			patchedTag, err := service.Patch[objects.Tag](ctx, nbi.NetboxAPI, oldTag.ID, diffMap)
			if err != nil {
				return nil, err
			}
			nbi.tagsIndexByName[newTag.Name] = patchedTag
		} else {
			nbi.Logger.Debugf(ctx, "Tag %s already exists in Netbox and is up to date...", newTag.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Tag %s does not exist in Netbox. Creating it...", newTag.Name)
		createdTag, err := service.Create(ctx, nbi.NetboxAPI, newTag)
		if err != nil {
			return nil, err
		}
		nbi.tagsIndexByName[newTag.Name] = createdTag
	}
	return nbi.tagsIndexByName[newTag.Name], nil
}

func (nbi *NetboxInventory) isReservedTagName(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return true
	}
	lower := strings.ToLower(trimmed)
	if lower == strings.ToLower(constants.SsotTagName) ||
		lower == strings.ToLower(constants.OrphanTagName) ||
		lower == strings.ToLower(constants.IgnoreDeviceTypeTagName) ||
		strings.HasPrefix(lower, "source:") {
		return true
	}
	if nbi.NetboxConfig != nil && nbi.NetboxConfig.Tag != "" &&
		strings.EqualFold(trimmed, nbi.NetboxConfig.Tag) {
		return true
	}
	return false
}

func (nbi *NetboxInventory) AddExternalTag(ctx context.Context, newTag *objects.Tag) (*objects.Tag, error) {
	if newTag == nil || nbi.isReservedTagName(newTag.Name) {
		name := ""
		if newTag != nil {
			name = newTag.Name
		}
		return nil, fmt.Errorf("reserved or empty external tag %q", name)
	}
	nbi.tagsLock.Lock()
	defer nbi.tagsLock.Unlock()
	if oldTag, ok := nbi.tagsIndexByName[newTag.Name]; ok {
		return oldTag, nil
	}
	nbi.Logger.Debugf(ctx, "External tag %q does not exist in Netbox. Creating it...", newTag.Name)
	createdTag, err := service.Create(ctx, nbi.NetboxAPI, newTag)
	if err != nil {
		return nil, err
	}
	nbi.tagsIndexByName[newTag.Name] = createdTag
	return createdTag, nil
}

func (nbi *NetboxInventory) isSSOTManaged(obj *objects.NetboxObject) bool {
	if obj == nil {
		return false
	}
	if nbi.SsotTag != nil && obj.HasTag(nbi.SsotTag) {
		return true
	}
	return obj.HasTagByName(constants.SsotTagName)
}

func (nbi *NetboxInventory) AddCustomField(
	ctx context.Context,
	newCf *objects.CustomField,
) (*objects.CustomField, error) {
	nbi.customFieldsLock.Lock()
	defer nbi.customFieldsLock.Unlock()
	if _, ok := nbi.customFieldsIndexByName[newCf.Name]; ok {
		oldCustomField := nbi.customFieldsIndexByName[newCf.Name]
		diffMap, err := utils.JSONDiffMapExceptID(
			newCf,
			oldCustomField,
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
				"Custom field %s already exists in Netbox but is out of date. Patching it...",
				newCf.Name,
			)
			patchedCf, err := service.Patch[objects.CustomField](
				ctx,
				nbi.NetboxAPI,
				oldCustomField.ID,
				diffMap,
			)
			if err != nil {
				return nil, err
			}
			nbi.customFieldsIndexByName[newCf.Name] = patchedCf
		} else {
			nbi.Logger.Debugf(ctx, "Custom field %s already exists in Netbox and is up to date...", newCf.Name)
		}
	} else {
		nbi.Logger.Debugf(ctx, "Custom field %s does not exist in Netbox. Creating it...", newCf.Name)
		createdCf, err := service.Create(ctx, nbi.NetboxAPI, newCf)
		if err != nil {
			return nil, err
		}
		nbi.customFieldsIndexByName[createdCf.Name] = createdCf
	}
	return nbi.customFieldsIndexByName[newCf.Name], nil
}

func addSourceNameCustomField(ctx context.Context, netboxObject *objects.NetboxObject) error {
	sourceName, ok := ctx.Value(constants.CtxSourceKey).(string)
	if !ok {
		return fmt.Errorf("missing or non-string source name in context")
	}
	if netboxObject.CustomFields == nil {
		netboxObject.CustomFields = make(map[string]interface{})
	}
	netboxObject.CustomFields[constants.CustomFieldSourceName] = sourceName
	return nil
}
