package goconfigloader

import (
	"errors"
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadConfiguration loads config values from the yaml file passed to it via the configPath variable. It returns a
// struct of type configT. The values of the configT struct will be set to the values inside the yaml file. If a
// value marked as required:"true" is missing from YAML, the function will return an error.
func LoadConfiguration[configT interface{}](configPath string) (*configT, error) {
	file, err := os.ReadFile(configPath)

	if err != nil {
		return nil, err
	}

	expandedYaml, err := expandEnvironmentVariables(file)

	if err != nil {
		return nil, err
	}

	var config configT
	err = unmarshalAndValidate([]byte(expandedYaml), &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func expandEnvironmentVariables(file []byte) (string, error) {
	fileText := string(file)

	var missingKeys []string
	expandedYaml := os.Expand(fileText, func(key string) string {
		expanded := os.Getenv(key)
		if expanded == "" {
			missingKeys = append(missingKeys, key)
		}
		return expanded
	})

	if len(missingKeys) != 0 {
		errorMessage := "Missing required environment variables: " + strings.Join(missingKeys, ",")
		return "", errors.New(errorMessage)
	}
	return expandedYaml, nil
}

func unmarshalAndValidate(data []byte, out interface{}) error {
	var fieldsMap map[string]interface{}
	if err := yaml.Unmarshal(data, &fieldsMap); err != nil {
		return err
	}

	if err := yaml.Unmarshal(data, out); err != nil {
		return err
	}

	if err := validateTags(reflect.TypeOf(out).Elem(), make(map[reflect.Type]bool), ""); err != nil {
		return err
	}

	return validateFields(reflect.ValueOf(out).Elem(), fieldsMap, "")
}

func validateFields(val reflect.Value, fieldsMap map[string]interface{}, prefix string) error {
	val = indirectValue(val)
	if val.Kind() != reflect.Struct {
		return nil
	}

	valType := val.Type()
	for i := 0; i < val.NumField(); i++ {
		if !val.Field(i).CanSet() {
			continue
		}
		if err := validateField(val.Field(i), valType.Field(i), fieldsMap, prefix); err != nil {
			return err
		}
	}
	return nil
}

func indirectValue(val reflect.Value) reflect.Value {
	for val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return reflect.Value{}
		}
		val = val.Elem()
	}
	return val
}

func validateField(val reflect.Value, field reflect.StructField, fieldsMap map[string]interface{}, prefix string) error {
	name := yamlFieldName(field)
	if name == "-" {
		return nil
	}
	if name == "" {
		return validateFields(val, fieldsMap, prefix)
	}
	path := name
	if prefix != "" {
		path = prefix + "." + name
	}

	raw, present := fieldsMap[name]
	if !present {
		return validateMissing(val, field, path)
	}
	return validateNested(val, raw, path)
}

func validateNested(val reflect.Value, raw interface{}, path string) error {
	if raw == nil {
		return nil
	}
	nested, ok := raw.(map[string]interface{})
	if !ok {
		nested = nil
	}
	return validateFields(val, nested, path)
}

func yamlFieldName(field reflect.StructField) string {
	tag := strings.Split(field.Tag.Get("yaml"), ",")
	for _, option := range tag[1:] {
		if option == "inline" {
			return ""
		}
	}
	if tag[0] == "" {
		return strings.ToLower(field.Name)
	}
	return tag[0]
}
