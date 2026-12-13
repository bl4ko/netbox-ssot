package utils

import (
	"reflect"
	"strings"
)

func ExtractJSONTagsFromStructIntoString(inputStruct interface{}) string {
	jsonFields := ExtractJSONTagsFromStruct(inputStruct)
	return strings.Join(jsonFields, ",")
}

func ExtractJSONTagsFromStruct(inputStruct interface{}) []string {
	var jsonFields []string

	var extractFields func(reflect.Type)
	extractFields = func(t reflect.Type) {
		if t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}

		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)

			if field.Anonymous {
				extractFields(field.Type)
				continue
			}

			tag := field.Tag.Get("json")
			if tag != "" && tag != "-" {
				tagParts := strings.Split(tag, ",")
				jsonFields = append(jsonFields, tagParts[0])
			}
		}
	}

	t := reflect.TypeOf(inputStruct)
	extractFields(t)

	return jsonFields
}
