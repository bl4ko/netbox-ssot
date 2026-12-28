package utils

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
)

func isChoiceEmbedded(v reflect.Value) bool {
	vType := v.Type()
	return vType.Field(0).Type == reflect.TypeOf(objects.Choice{})
}

func choiceValue(v reflect.Value) interface{} {
	return v.Field(0).FieldByName("Value").Interface()
}

type IDObject struct {
	ID int `json:"id"`
}

func isScalarZeroPointer(wasPointer bool, v reflect.Value) bool {
	if !wasPointer || !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func HasPriorityOver(newObj, existingObj interface{}, source2priority map[string]int) bool {
	newObject := reflect.ValueOf(newObj)
	existingObject := reflect.ValueOf(existingObj)
	if !newObject.IsValid() || !existingObject.IsValid() {
		return true
	}
	if newObject.Kind() == reflect.Pointer {
		if newObject.IsNil() {
			return true
		}
		newObject = newObject.Elem()
	}
	if existingObject.Kind() == reflect.Pointer {
		if existingObject.IsNil() {
			return true
		}
		existingObject = existingObject.Elem()
	}
	if newObject.Kind() != reflect.Struct || existingObject.Kind() != reflect.Struct {
		return true
	}
	return hasPriorityOver(newObject, existingObject, source2priority)
}

func hasPriorityOver(newObj, existingObj reflect.Value, source2priority map[string]int) bool {
	newObjCustomFields := newObj.FieldByName("CustomFields")
	existingObjCustomFields := existingObj.FieldByName("CustomFields")

	if newObjCustomFields.IsValid() && existingObjCustomFields.IsValid() {
		if newCustomFields, ok := newObjCustomFields.Interface().(map[string]interface{}); ok {
			if existingCustomFields, ok := existingObjCustomFields.Interface().(map[string]interface{}); ok {
				newArp, _ := newCustomFields[constants.CustomFieldArpEntryName].(bool)
				existingArp, _ := existingCustomFields[constants.CustomFieldArpEntryName].(bool)
				if newArp != existingArp {
					return !newArp
				}

				newSource, newIsStr := newCustomFields[constants.CustomFieldSourceName].(string)
				existingSource, existingIsStr := existingCustomFields[constants.CustomFieldSourceName].(string)
				if newIsStr && existingIsStr {
					newPriority := math.MaxInt
					if priority, newOk := source2priority[newSource]; newOk {
						newPriority = priority
					}
					existingPriority := math.MaxInt
					if priority, existingOk := source2priority[existingSource]; existingOk {
						existingPriority = priority
					}
					return newPriority <= existingPriority
				}
			}
		}
	}

	return true
}

func JSONDiffMapExceptID(
	newObj, existingObj interface{},
	resetFields bool,
	source2priority map[string]int,
	staleTagRemovalSourceTags map[string]bool,
) (map[string]interface{}, error) {
	diff := make(map[string]interface{})

	newObject := reflect.ValueOf(newObj)
	existingObject := reflect.ValueOf(existingObj)

	if newObject.Kind() != existingObject.Kind() {
		return nil, fmt.Errorf("arguments are not of the same type")
	}

	if newObject.Kind() == reflect.Pointer {
		newObject = newObject.Elem()
		existingObject = existingObject.Elem()
	}

	if newObject.Kind() != reflect.Struct {
		return nil, fmt.Errorf("arguments are not structs")
	}

	hasPriority := hasPriorityOver(newObject, existingObject, source2priority)

	for i := 0; i < newObject.NumField(); i++ {
		fieldName := newObject.Type().Field(i).Name
		jsonTag := newObject.Type().Field(i).Tag.Get("json")

		if fieldName == "ID" {
			continue
		}

		if fieldName == "NetboxObject" {
			netboxObjectDiffMap, err := JSONDiffMapExceptID(
				newObject.Field(i).Interface(),
				existingObject.Field(i).Interface(),
				resetFields,
				source2priority,
				staleTagRemovalSourceTags,
			)
			if err != nil {
				return nil, fmt.Errorf(
					"error processing JsonDiffMapExceptID when processing NetboxObject %s",
					err,
				)
			}
			for k, v := range netboxObjectDiffMap {
				diff[k] = v
			}
			continue
		}

		if jsonTag == "" || jsonTag == "-" {
			jsonTag = fieldName
		} else {
			jsonTag = strings.Split(jsonTag, ",")[0]
		}

		if newObject.Field(i).Kind() != existingObject.Field(i).Kind() {
			return nil, fmt.Errorf("field %s is not of the same type in both objects", jsonTag)
		}

		newObjectField := newObject.Field(i)
		existingObjectField := existingObject.Field(i)
		wasPointer := false
		if newObjectField.Kind() == reflect.Pointer {
			wasPointer = true
			newObjectField = newObjectField.Elem()
			existingObjectField = existingObjectField.Elem()
		}

		if !resetFields &&
			(!newObjectField.IsValid() || (!isScalarZeroPointer(wasPointer, newObjectField) && newObjectField.IsZero())) {
			continue
		}

		switch newObjectField.Kind() {
		case reflect.Invalid:
			if existingObjectField.IsValid() {
				diff[jsonTag] = nil
			}

		case reflect.Slice:
			err := addSliceDiff(
				newObjectField,
				existingObjectField,
				jsonTag,
				hasPriority,
				staleTagRemovalSourceTags,
				diff,
			)
			if err != nil {
				return nil, fmt.Errorf(
					"error processing JsonDiffMapExceptID when processing slice %s",
					err,
				)
			}

		case reflect.Struct:
			err := addStructDiff(newObjectField, existingObjectField, jsonTag, hasPriority, diff)
			if err != nil {
				return nil, fmt.Errorf(
					"error processing JsonDiffMapExceptID when processing struct %s",
					err,
				)
			}

		case reflect.Map:
			err := addMapDiff(newObjectField, existingObjectField, jsonTag, hasPriority, diff)
			if err != nil {
				return nil, fmt.Errorf(
					"error processing JsonDiffMapExceptID when processing map %s",
					err,
				)
			}

		default:
			addPrimaryDiff(newObjectField, existingObjectField, jsonTag, hasPriority, diff)
		}
	}

	return diff, nil
}

func mergeTagSlices(
	newSlice reflect.Value,
	existingSlice reflect.Value,
	staleTagRemovalSourceTags map[string]bool,
) ([]IDObject, bool, error) {
	removeStaleTags := false
	newTagsByID := make(map[int]*objects.Tag)
	for i := 0; i < newSlice.Len(); i++ {
		elem := newSlice.Index(i)
		if elem.Kind() == reflect.Pointer {
			elem = elem.Elem()
		}
		tag, ok := newSlice.Index(i).Interface().(*objects.Tag)
		if !ok {
			tagVal, ok2 := elem.Interface().(objects.Tag)
			if !ok2 {
				return nil, false, fmt.Errorf("tag slice contains non-Tag element")
			}
			tag = &tagVal
		}
		newTagsByID[tag.ID] = tag
		if staleTagRemovalSourceTags[tag.Name] {
			removeStaleTags = true
		}
	}

	newTagIDs := make(map[int]bool, len(newTagsByID))
	for id := range newTagsByID {
		newTagIDs[id] = true
	}

	mergedIDs := make(map[int]bool)
	result := make([]IDObject, 0)
	for id := range newTagsByID {
		mergedIDs[id] = true
		result = append(result, IDObject{ID: id})
	}

	if existingSlice.IsValid() && !removeStaleTags {
		for i := 0; i < existingSlice.Len(); i++ {
			elem := existingSlice.Index(i)
			if elem.Kind() == reflect.Pointer {
				elem = elem.Elem()
			}
			var tag objects.Tag
			switch v := elem.Interface().(type) {
			case *objects.Tag:
				tag = *v
			case objects.Tag:
				tag = v
			default:
				return nil, false, fmt.Errorf("existing tag slice contains non-Tag element")
			}
			isManagedBySource := strings.HasPrefix(tag.Name, "Source: ") ||
				tag.Name == constants.SsotTagName ||
				tag.Name == constants.OrphanTagName ||
				tag.Name == constants.IgnoreDeviceTypeTagName
			if !isManagedBySource && !mergedIDs[tag.ID] {
				mergedIDs[tag.ID] = true
				result = append(result, IDObject{ID: tag.ID})
			}
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	existingIDs := make(map[int]bool)
	if existingSlice.IsValid() {
		for i := 0; i < existingSlice.Len(); i++ {
			elem := existingSlice.Index(i)
			if elem.Kind() == reflect.Pointer {
				elem = elem.Elem()
			}
			idField := elem.FieldByName("ID")
			if idField.IsValid() {
				existingIDs[int(idField.Int())] = true
			}
		}
	}
	changed := !reflect.DeepEqual(mergedIDs, existingIDs)

	return result, changed, nil
}

func addSliceDiff(
	newSlice reflect.Value,
	existingSlice reflect.Value,
	jsonTag string,
	hasPriority bool,
	staleTagRemovalSourceTags map[string]bool,
	diffMap map[string]interface{},
) error {
	if !hasPriority {
		return nil
	}

	if !newSlice.IsValid() || newSlice.Len() == 0 {
		if existingSlice.IsValid() && existingSlice.Len() > 0 {
			diffMap[jsonTag] = []interface{}{}
		}
		return nil
	}

	if jsonTag == "tags" {
		mergedTags, changed, err := mergeTagSlices(newSlice, existingSlice, staleTagRemovalSourceTags)
		if err != nil {
			return fmt.Errorf("merge tag slices: %s", err)
		}
		if changed {
			diffMap[jsonTag] = mergedTags
		}
		return nil
	}

	newSlice, err := convertSliceToComparableSlice(newSlice)
	if err != nil {
		return fmt.Errorf("error converting slice to comparable slice: %s", err)
	}
	if !existingSlice.IsValid() || existingSlice.Len() == 0 {
		diffMap[jsonTag] = newSlice.Interface()
		return nil
	}
	existingSlice, err = convertSliceToComparableSlice(existingSlice)
	if err != nil {
		return fmt.Errorf("error converting slice to comparable slice: %s", err)
	}
	newSet := sliceToSet(newSlice)
	existingSet := sliceToSet(existingSlice)
	if !reflect.DeepEqual(newSet, existingSet) {
		diffMap[jsonTag] = newSlice.Interface()
	}
	return nil
}

func convertSliceToComparableSlice(slice reflect.Value) (reflect.Value, error) {
	firstElement := slice.Index(0)
	if firstElement.Kind() == reflect.Pointer {
		firstElement = firstElement.Elem()
	}
	if firstElement.Kind() == reflect.Struct {
		if firstElement.Type() == reflect.TypeOf(objects.CableTermination{}) {
			termSlice := make([]objects.CableTermination, 0, slice.Len())
			for i := 0; i < slice.Len(); i++ {
				element := slice.Index(i)
				if element.Kind() == reflect.Pointer {
					element = element.Elem()
				}
				if term, ok := element.Interface().(objects.CableTermination); ok {
					termSlice = append(termSlice, term)
				}
			}
			return reflect.ValueOf(termSlice), nil
		}
		if !firstElement.FieldByName("ID").IsValid() {
			return reflect.ValueOf(
					nil,
				), fmt.Errorf(
					"slice contains struct that don't contain id field",
				)
		}
		idSlice := make([]int, 0)
		for i := 0; i < slice.Len(); i++ {
			element := slice.Index(i)
			if element.Kind() == reflect.Pointer {
				element = element.Elem()
			}
			idField := element.FieldByName("ID").Interface()
			switch value := idField.(type) {
			case int:
				idSlice = append(idSlice, value)
			default:
				return reflect.ValueOf(nil), fmt.Errorf("id is not int")
			}
		}
		return reflect.ValueOf(idSlice), nil
	}

	return slice, nil
}

func sliceToSet(slice reflect.Value) map[interface{}]bool {
	set := make(map[interface{}]bool)
	for i := 0; i < slice.Len(); i++ {
		element := slice.Index(i)
		if element.Kind() == reflect.Pointer {
			element = element.Elem()
		}
		set[element.Interface()] = true
	}
	return set
}

func addStructDiff(
	newObj reflect.Value,
	existingObj reflect.Value,
	jsonTag string,
	hasPriority bool,
	diffMap map[string]interface{},
) error {
	if !newObj.IsValid() {
		diffMap[jsonTag] = nil
		return nil
	}

	if isChoiceEmbedded(newObj) {
		if !existingObj.IsValid() || existingObj.IsZero() {
			diffMap[jsonTag] = choiceValue(newObj)
		} else if newObj.Interface() != existingObj.Interface() && hasPriority {
			diffMap[jsonTag] = choiceValue(newObj)
		}
		return nil
	}

	idField := newObj.FieldByName("ID")

	if !idField.IsValid() {
		if !existingObj.IsValid() {
			diffMap[jsonTag] = newObj.Interface()
		} else if newObj.Interface() != existingObj.Interface() {
			if hasPriority {
				diffMap[jsonTag] = newObj.Interface()
			}
		}
	} else {
		if !existingObj.IsValid() {
			idValue, ok := idField.Interface().(int)
			if !ok {
				return fmt.Errorf("id field is not an int")
			}
			diffMap[jsonTag] = IDObject{ID: idValue}
		} else if newObj.FieldByName("ID").Interface() != existingObj.FieldByName("ID").Interface() {
			if hasPriority {
				idValue, ok := idField.Interface().(int)
				if !ok {
					return fmt.Errorf("id field is not an int")
				}
				diffMap[jsonTag] = IDObject{ID: idValue}
			}
		}
	}
	return nil
}

func addMapDiff(
	newMap reflect.Value,
	existingMap reflect.Value,
	jsonTag string,
	hasPriority bool,
	diffMap map[string]interface{},
) error {
	if !newMap.IsValid() {
		return nil
	}

	mapsDiff := make(map[string]interface{})
	for _, key := range newMap.MapKeys() {
		if keyValue, ok := key.Interface().(string); ok {
			if !existingMap.MapIndex(key).IsValid() {
				mapsDiff[keyValue] = newMap.MapIndex(key).Interface()
			} else if !reflect.DeepEqual(newMap.MapIndex(key).Interface(), existingMap.MapIndex(key).Interface()) {
				if hasPriority {
					mapsDiff[keyValue] = newMap.MapIndex(key).Interface()
				}
			}
		} else {
			return fmt.Errorf("map keys have to be strings. Not implemented for anything else yet")
		}
	}

	if len(mapsDiff) > 0 {
		for _, key := range existingMap.MapKeys() {
			if keyValue, ok := key.Interface().(string); ok {
				if !newMap.MapIndex(key).IsValid() {
					if !existingMap.MapIndex(key).IsNil() {
						mapsDiff[keyValue] = sanitizeCustomFieldValue(existingMap.MapIndex(key).Interface())
					}
				}
			}
		}
		diffMap[jsonTag] = mapsDiff
	}
	return nil
}

func sanitizeCustomFieldValue(val interface{}) interface{} {
	if m, ok := val.(map[string]interface{}); ok {
		if id, hasID := m["id"]; hasID {
			return id
		}
		if value, hasValue := m["value"]; hasValue {
			if _, hasLabel := m["label"]; hasLabel {
				return value
			}
		}
	}
	if s, ok := val.([]interface{}); ok {
		sanitized := make([]interface{}, len(s))
		for i, item := range s {
			sanitized[i] = sanitizeCustomFieldValue(item)
		}
		return sanitized
	}
	return val
}

func addPrimaryDiff(
	newField reflect.Value,
	existingField reflect.Value,
	jsonTag string,
	hasPriority bool,
	diffMap map[string]interface{},
) {
	switch {
	case !existingField.IsValid():
		diffMap[jsonTag] = newField.Interface()
	case newField.IsZero():
		if !existingField.IsZero() && hasPriority {
			diffMap[jsonTag] = reflect.Zero(newField.Type()).Interface()
		}
	case existingField.IsZero():
		diffMap[jsonTag] = newField.Interface()
	case newField.Interface() != existingField.Interface():
		if hasPriority {
			diffMap[jsonTag] = newField.Interface()
		}
	}
}

func ExtractFieldsFromDiffMap(
	diffMap map[string]interface{},
	field []string,
) map[string]interface{} {
	extractedFields := make(map[string]interface{})
	if len(diffMap) == 0 {
		return extractedFields
	}
	for _, f := range field {
		if value, ok := diffMap[f]; ok {
			extractedFields[f] = value
		}
	}
	return extractedFields
}
