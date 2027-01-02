package utils

import (
	"encoding/json"
	"reflect"
	"strings"
)

func NetboxJSONMarshal(obj interface{}) ([]byte, error) {
	objMap := StructToNetboxJSONMap(obj)
	json, err := json.Marshal(objMap)
	return json, err
}

func StructToNetboxJSONMap(obj interface{}) map[string]interface{} {
	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}

	netboxJSONMap := make(map[string]interface{})
	for i := 0; i < v.NumField(); i++ {
		fieldValue := v.Field(i)
		fieldType := v.Type().Field(i)
		jsonTag := fieldType.Tag.Get("json")
		jsonTag = strings.Split(jsonTag, ",")[0]

		if fieldType.Name == "ID" {
			continue
		}

		if fieldType.Name == "NetboxObject" {
			diffMap := StructToNetboxJSONMap(fieldValue.Interface())
			for k, v := range diffMap {
				netboxJSONMap[k] = v
			}
			continue
		}

		wasPointer := false
		if fieldValue.Kind() == reflect.Pointer {
			if fieldValue.IsNil() {
				continue
			}
			wasPointer = true
			fieldValue = fieldValue.Elem()
		}

		if !fieldValue.IsValid() || (!isScalarZeroPointer(wasPointer, fieldValue) && fieldValue.IsZero()) {
			continue
		}

		switch fieldValue.Kind() {
		case reflect.Slice:
			if fieldValue.Len() == 0 {
				continue
			}
			sliceItems := make([]interface{}, 0)
			for j := 0; j < fieldValue.Len(); j++ {
				attribute := fieldValue.Index(j)
				if attribute.Kind() == reflect.Pointer {
					if attribute.IsNil() {
						continue
					}
					attribute = attribute.Elem()
				}
				if attribute.Kind() == reflect.Struct {
					id := attribute.FieldByName("ID")
					if id.IsValid() && id.Int() != 0 {
						sliceItems = append(sliceItems, id.Int())
					} else {
						sliceItems = append(sliceItems, attribute.Interface())
					}
				} else {
					sliceItems = append(sliceItems, attribute.Interface())
				}
			}
			if len(sliceItems) == 0 {
				continue
			}
			netboxJSONMap[jsonTag] = sliceItems
		case reflect.Struct:
			if isChoiceEmbedded(fieldValue) {
				choiceValue := fieldValue.FieldByName("Value")
				if choiceValue.IsValid() {
					netboxJSONMap[jsonTag] = choiceValue.Interface()
				}
			} else {
				id := fieldValue.FieldByName("ID")
				if id.IsValid() {
					netboxJSONMap[jsonTag] = id.Int()
				} else {
					netboxJSONMap[jsonTag] = fieldValue.Interface()
				}
			}
		default:
			netboxJSONMap[jsonTag] = fieldValue.Interface()
		}
	}
	return netboxJSONMap
}
