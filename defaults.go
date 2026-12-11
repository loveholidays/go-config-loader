package goconfigloader

import (
	"fmt"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

func validateTags(fieldType reflect.Type, visited map[reflect.Type]bool, prefix string) error {
	if visited[fieldType] {
		return nil
	}
	visited[fieldType] = true

	switch fieldType.Kind() {
	case reflect.Ptr, reflect.Slice, reflect.Array, reflect.Map:
		return validateTags(fieldType.Elem(), visited, prefix)
	case reflect.Struct:
		return validateStructTags(fieldType, visited, prefix)
	default:
		return nil
	}
}

func validateStructTags(fieldType reflect.Type, visited map[reflect.Type]bool, prefix string) error {
	for i := 0; i < fieldType.NumField(); i++ {
		if err := validateFieldTags(fieldType.Field(i), visited, prefix); err != nil {
			return err
		}
	}
	return nil
}

func validateFieldTags(field reflect.StructField, visited map[reflect.Type]bool, prefix string) error {
	name := yamlFieldName(field)
	if field.PkgPath != "" || name == "-" {
		return nil
	}
	path := prefix
	if name != "" {
		path = strings.TrimPrefix(prefix+"."+name, ".")
	}
	if err := validateDefaultTag(field, path); err != nil {
		return err
	}
	return validateTags(field.Type, visited, path)
}

func validateDefaultTag(field reflect.StructField, path string) error {
	if _, hasDefault := field.Tag.Lookup("default"); !hasDefault {
		return nil
	}
	if field.Tag.Get("required") == "true" {
		return fmt.Errorf("field '%s' cannot have both required and default tags", path)
	}
	switch indirectType(field.Type).Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return nil
	default:
		return fmt.Errorf("field '%s' cannot declare a default for type %s", path, field.Type)
	}
}

func indirectType(fieldType reflect.Type) reflect.Type {
	for fieldType.Kind() == reflect.Ptr {
		fieldType = fieldType.Elem()
	}
	return fieldType
}

func validateMissing(val reflect.Value, field reflect.StructField, path string) error {
	text, hasDefault := field.Tag.Lookup("default")
	if !hasDefault {
		if field.Tag.Get("required") == "true" {
			return fmt.Errorf("required field '%s' is missing in YAML input", path)
		}
		return validateFields(val, nil, path)
	}
	if err := decodeDefault(val, text); err != nil {
		return fmt.Errorf("invalid default for field '%s': %w", path, err)
	}
	return nil
}

func decodeDefault(val reflect.Value, text string) error {
	if indirectType(val.Type()).Kind() == reflect.String {
		node := yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
		return node.Decode(val.Addr().Interface())
	}

	var document yaml.Node
	if err := yaml.Unmarshal([]byte(text), &document); err != nil {
		return err
	}
	if len(document.Content) == 0 {
		return fmt.Errorf("a YAML value is required")
	}
	return document.Decode(val.Addr().Interface())
}
