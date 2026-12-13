# 1. NetBox write format for nested objects and custom fields

## Status

Accepted

## Context

The NetBox REST API returns related objects and object-type custom fields as nested objects (`{"id": 1, "display": ..., "url": ...}`), but on write it expects only the ID. NetBox 4.2+ rejects a nested custom field value with HTTP 400 `Cannot resolve keyword 'display' into field`. Go's default `json.Marshal` of the model structs sends the full nested objects. Some NetBox model fields also have length limits (for example device name 64, serial 50, description 200) defined in `netbox/dcim/models/device_components.py`.

## Decision

- `utils.NetboxJSONMarshal` and `StructToNetboxJSONMap` (`internal/utils/netbox_marshal.go`) build the request body and reduce nested NetBox objects to their IDs.
- `utils.JSONDiffMapExceptID` (`internal/utils/diff_map.go`) compares struct and slice attributes by ID and emits `IDObject{ID}` patches, because PATCH needs only the ID of the related object; objects without an ID field are compared by value.
- `sanitizeCustomFieldValue` converts read-format custom field values to the scalar ID before PATCH.
- The mock NetBox server (`validateCustomFieldsPayload` in `internal/netbox/service/test_objects.go`, `MockExistingPrefixes` in `internal/netbox/inventory/test_objects.go`) rejects nested custom field values like NetBox 4.2 does, so tests catch regressions.
- Field length limits live in `constants.Max*Length` and are applied before writes (`applyDeviceFieldLengthLimitations`, `objects.MaxDescriptionLength`).

## Consequences

Every new object type must go through `NetboxJSONMarshal` and the ID-based diff. A NetBox change to the write format of a field type (see issue #920 for select custom fields on 4.7) needs a matching change in `sanitizeCustomFieldValue` and the mock.
