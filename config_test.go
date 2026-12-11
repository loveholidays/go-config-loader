//nolint:tagliatelle //Yaml camel case instead of snake case
package goconfigloader_test

import (
	"reflect"
	"testing"
	"time"

	config "github.com/loveholidays/go-config-loader"
)

type TestConfig struct {
	InnerConfig InnerConfig `yaml:"inner"`
	SomeNumber  int         `yaml:"someNumber"`
	SomeString  string      `yaml:"someString"`
}

type InnerConfig struct {
	OtherNumber int    `yaml:"otherNumber"`
	OtherString string `yaml:"otherString"`
}

type genericConfig struct {
	DummyConfig1 string `yaml:"dummy_config_1" required:"true"`
	DummyConfig2 string `yaml:"dummy_config_2"`
	DummyConfig3 string `yaml:"dummy_config_3"`
}

type nestedConfig struct {
	DummyConfig1 nestedField `yaml:"dummy_config_1"`
	DummyConfig2 string      `yaml:"dummy_config_2"`
}

type nestedField struct {
	NestedField1 bool    `yaml:"nested_field_1" required:"true"`
	NestedField2 *string `yaml:"nested_pointer_1" required:"true"`
}

type defaultConfig struct {
	SomeNumber   int             `yaml:"someNumber" default:"3"`
	SomeBoolean  bool            `yaml:"someBoolean" default:"true"`
	SomeString   string          `yaml:"someString" default:"# literal: value"`
	EmptyString  string          `yaml:"emptyString" default:""`
	SomeDuration time.Duration   `yaml:"someDuration" default:"5s"`
	SomeFloat    float64         `yaml:"someFloat" default:"1.5"`
	SomeUnsigned uint            `yaml:"someUnsigned" default:"4"`
	SomePointer  *int            `yaml:"somePointer" default:"7"`
	SomeList     []int           `yaml:"someList"`
	SomeMap      map[string]bool `yaml:"someMap"`
	InnerConfig  InnerDefaults   `yaml:"inner"`
}

type InnerDefaults struct {
	OtherNumber int `yaml:"otherNumber" default:"100"`
}

type nestedDefaultsConfig struct {
	Value       InnerDefaults  `yaml:"value,omitempty"`
	SomePointer *InnerDefaults `yaml:"somePointer"`
	Optional    *InnerDefaults `yaml:"optional"`
}

type Embedded struct {
	SomeNumber int `yaml:"someNumber" default:"2"`
}

type configWithNames struct {
	Embedded `yaml:",inline"`
	Explicit int `yaml:"renamed,omitempty" default:"3"`
	Implicit int `default:"4"`
	Ignored  int `yaml:"-" default:"invalid" required:"true"`
	private  int `default:"invalid"`
}

type badInteger struct {
	Value int `yaml:"value" default:"wrong"`
}

type badDuration struct {
	Value time.Duration `yaml:"value" default:"forever"`
}

type badYAML struct {
	Value int `yaml:"value" default:"["`
}

type overflow struct {
	Value int8 `yaml:"value" default:"256"`
}

type emptyInteger struct {
	Value int `yaml:"value" default:""`
}

type badDefault struct {
	Value int `yaml:"value" default:"invalid"`
}

type structDefaultConfig struct {
	Child InnerDefaults `yaml:"child" default:"{otherNumber: 12}"`
}

type structPointerDefaultConfig struct {
	Child *InnerDefaults `yaml:"child" default:"{}"`
}

type conflicting struct {
	Value int `yaml:"value" required:"true" default:"1"`
}

type emptyDefault struct {
	Value string `yaml:"value" required:"true" default:""`
}

type optionalParent struct {
	Child *conflicting `yaml:"child"`
}

type listParent struct {
	Items []conflicting `yaml:"items"`
}

type mapParent struct {
	Items map[string]conflicting `yaml:"items"`
}

type arrayParent struct {
	Items [1]conflicting `yaml:"items"`
}

type optionalDefaultConfig struct {
	SomeNumber int `yaml:"someNumber" required:"false" default:"3"`
}

type listDefault struct {
	SomeList []int `yaml:"someList" default:"[1, 2]"`
}

type mapDefault struct {
	SomeMap map[string]bool `yaml:"someMap" default:"{active: true}"`
}

type arrayDefault struct {
	SomeList [2]int `yaml:"someList" default:"[1, 2]"`
}

type listPointerDefault struct {
	SomeList *[]int `yaml:"someList" default:"[1, 2]"`
}

type mapPointerDefault struct {
	SomeMap *map[string]bool `yaml:"someMap" default:"{active: true}"`
}

type arrayPointerDefault struct {
	SomeList *[2]int `yaml:"someList" default:"[1, 2]"`
}

func TestExpandingEnvironmentVariablesInYAML(t *testing.T) {
	cfg, err := config.LoadConfiguration[TestConfig]("testdata/parsing/nested-with-environment-variable.yaml")

	if cfg != nil {
		t.Error("Expected config to be nil, but it was not")
	}

	if err == nil {
		t.Fatal("Expected error, but got nil")
	}

	expectedErr := "Missing required environment variables: ENV_VAR"
	if err.Error() != expectedErr {
		t.Errorf("Expected error '%s', got '%s'", expectedErr, err.Error())
	}
}

func TestYAMLFileParsing(t *testing.T) {
	t.Setenv("ENV_VAR", "other")

	cfg, err := config.LoadConfiguration[TestConfig]("testdata/parsing/nested-with-environment-variable.yaml")
	if err != nil {
		t.Fatal("Expected no error, but got:", err)
	}

	expected := &TestConfig{
		InnerConfig: InnerConfig{
			OtherNumber: 10,
			OtherString: "other",
		},
		SomeNumber: 12,
		SomeString: "some",
	}

	if !reflect.DeepEqual(cfg, expected) {
		t.Errorf("Expected %+v, got %+v", expected, cfg)
	}
}

func TestRequiredFields(t *testing.T) {
	t.Run("should fail to parse config when required fields are missing", func(t *testing.T) {
		t.Setenv("DUMMY_CONFIG_2_COMES_FROM_ENV", "set from env")

		_, err := config.LoadConfiguration[genericConfig]("testdata/required/missing-field.yaml")
		if err == nil {
			t.Fatal("Expected error, but got nil")
		}

		expectedErr := "required field 'dummy_config_1' is missing in YAML input"
		if err.Error() != expectedErr {
			t.Errorf("Expected error '%s', got '%s'", expectedErr, err.Error())
		}
	})

	t.Run("should not fail when false boolean is explicitly set", func(t *testing.T) {
		t.Setenv("DUMMY_CONFIG_2_COMES_FROM_ENV", "set from env")

		_, err := config.LoadConfiguration[configWithBoolean]("testdata/required/boolean.yaml")
		if err != nil {
			t.Fatalf("Expected no error, but got: %v", err)
		}
	})

	t.Run("should not fail when false boolean is explicitly set as nested field", func(t *testing.T) {
		t.Setenv("DUMMY_CONFIG_2_COMES_FROM_ENV", "set from env")

		_, err := config.LoadConfiguration[nestedConfig]("testdata/required/nested.yaml")
		if err != nil {
			t.Fatalf("Expected no error, but got: %v", err)
		}
	})

	t.Run("should fail when boolean is not set as nested field", func(t *testing.T) {
		t.Setenv("DUMMY_CONFIG_2_COMES_FROM_ENV", "set from env")

		_, err := config.LoadConfiguration[nestedConfig]("testdata/required/nested-missing.yaml")
		if err == nil {
			t.Fatal("Expected error, but got nil")
		}

		expectedErr := "required field 'dummy_config_1.nested_field_1' is missing in YAML input"
		if err.Error() != expectedErr {
			t.Errorf("Expected error '%s', got '%s'", expectedErr, err.Error())
		}
	})

	t.Run("should fail when pointer is not set as nested field", func(t *testing.T) {
		t.Setenv("DUMMY_CONFIG_2_COMES_FROM_ENV", "set from env")

		_, err := config.LoadConfiguration[nestedConfig]("testdata/required/nested-missing-pointer.yaml")
		if err == nil {
			t.Fatal("Expected error, but got nil")
		}

		expectedErr := "required field 'dummy_config_1.nested_pointer_1' is missing in YAML input"
		if err.Error() != expectedErr {
			t.Errorf("Expected error '%s', got '%s'", expectedErr, err.Error())
		}
	})
}

func TestDefaultValues(t *testing.T) {
	actual, err := config.LoadConfiguration[defaultConfig]("testdata/defaults/empty.yaml")
	if err != nil {
		t.Fatal(err)
	}
	pointer := 7
	expected := &defaultConfig{
		SomeNumber: 3, SomeBoolean: true, SomeString: "# literal: value", SomeDuration: 5 * time.Second,
		SomeFloat: 1.5, SomeUnsigned: 4, SomePointer: &pointer,
		InnerConfig: InnerDefaults{OtherNumber: 100},
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %#v, got %#v", expected, actual)
	}
}

func TestExplicitValuesOverrideDefaults(t *testing.T) {
	actual, err := config.LoadConfiguration[defaultConfig]("testdata/defaults/explicit.yaml")
	if err != nil {
		t.Fatal(err)
	}
	zero := 0
	expected := &defaultConfig{EmptyString: "supplied", SomePointer: &zero, SomeList: []int{}, SomeMap: map[string]bool{}}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %#v, got %#v", expected, actual)
	}
}

func TestNullDoesNotApplyDefaults(t *testing.T) {
	actual, err := config.LoadConfiguration[defaultConfig]("testdata/defaults/null.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, &defaultConfig{}) {
		t.Errorf("expected zero values, got %#v", actual)
	}
}

func TestNestedDefaults(t *testing.T) {
	for _, fixture := range []string{"testdata/defaults/nested-empty.yaml", "testdata/defaults/nested-supplied.yaml"} {
		t.Run(fixture, func(t *testing.T) {
			actual, err := config.LoadConfiguration[nestedDefaultsConfig](fixture)
			if err != nil {
				t.Fatal(err)
			}
			expected := &nestedDefaultsConfig{Value: InnerDefaults{OtherNumber: 100}, SomePointer: &InnerDefaults{OtherNumber: 100}}
			if !reflect.DeepEqual(actual, expected) {
				t.Errorf("expected %#v, got %#v", expected, actual)
			}
		})
	}
}

func TestYAMLFieldNamesWithDefaults(t *testing.T) {
	actual, err := config.LoadConfiguration[configWithNames]("testdata/defaults/names.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if actual.private != 0 || !reflect.DeepEqual(actual, &configWithNames{}) {
		t.Errorf("expected explicit zero values, got %#v", actual)
	}
}

func TestInvalidDefaults(t *testing.T) {
	tests := []struct {
		name string
		load func() error
	}{
		{"integer", func() error {
			_, err := config.LoadConfiguration[badInteger]("testdata/defaults/empty.yaml")
			return err
		}},
		{"duration", func() error {
			_, err := config.LoadConfiguration[badDuration]("testdata/defaults/empty.yaml")
			return err
		}},
		{"yaml", func() error {
			_, err := config.LoadConfiguration[badYAML]("testdata/defaults/empty.yaml")
			return err
		}},
		{"overflow", func() error {
			_, err := config.LoadConfiguration[overflow]("testdata/defaults/empty.yaml")
			return err
		}},
		{"empty", func() error {
			_, err := config.LoadConfiguration[emptyInteger]("testdata/defaults/empty.yaml")
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.load(); err == nil {
				t.Fatal("expected invalid default to fail loading")
			}
		})
	}
}

func TestUnusedInvalidDefault(t *testing.T) {
	actual, err := config.LoadConfiguration[badDefault]("testdata/defaults/value.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if actual.Value != 5 {
		t.Errorf("expected 5, got %d", actual.Value)
	}
}

func TestRequiredAndDefaultTagsConflict(t *testing.T) {

	tests := []struct {
		name string
		load func() error
	}{
		{"omitted", func() error {
			_, err := config.LoadConfiguration[conflicting]("testdata/defaults/empty.yaml")
			return err
		}},
		{"supplied", func() error {
			_, err := config.LoadConfiguration[conflicting]("testdata/defaults/value.yaml")
			return err
		}},
		{"null", func() error {
			_, err := config.LoadConfiguration[conflicting]("testdata/defaults/value-null.yaml")
			return err
		}},
		{"empty default", func() error {
			_, err := config.LoadConfiguration[emptyDefault]("testdata/defaults/empty.yaml")
			return err
		}},
		{"absent optional parent", func() error {
			_, err := config.LoadConfiguration[optionalParent]("testdata/defaults/empty.yaml")
			return err
		}},
		{"null optional parent", func() error {
			_, err := config.LoadConfiguration[optionalParent]("testdata/defaults/child-null.yaml")
			return err
		}},
		{"slice element", func() error {
			_, err := config.LoadConfiguration[listParent]("testdata/collections/empty-list.yaml")
			return err
		}},
		{"map value", func() error {
			_, err := config.LoadConfiguration[mapParent]("testdata/collections/empty-map.yaml")
			return err
		}},
		{"array element", func() error {
			_, err := config.LoadConfiguration[arrayParent]("testdata/defaults/empty.yaml")
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.load(); err == nil {
				t.Fatal("expected conflicting tags to fail loading")
			}
		})
	}
}

func TestOptionalFieldWithDefault(t *testing.T) {
	actual, err := config.LoadConfiguration[optionalDefaultConfig]("testdata/defaults/empty.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if actual.SomeNumber != 3 {
		t.Errorf("expected 3, got %d", actual.SomeNumber)
	}
}

func TestCollectionDefaultsAreRejected(t *testing.T) {
	tests := []struct {
		name string
		load func(string) error
	}{
		{"slice", func(path string) error { _, err := config.LoadConfiguration[listDefault](path); return err }},
		{"map", func(path string) error { _, err := config.LoadConfiguration[mapDefault](path); return err }},
		{"array", func(path string) error { _, err := config.LoadConfiguration[arrayDefault](path); return err }},
		{"slice pointer", func(path string) error { _, err := config.LoadConfiguration[listPointerDefault](path); return err }},
		{"map pointer", func(path string) error { _, err := config.LoadConfiguration[mapPointerDefault](path); return err }},
		{"array pointer", func(path string) error { _, err := config.LoadConfiguration[arrayPointerDefault](path); return err }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, fixture := range []string{"testdata/defaults/empty.yaml", "testdata/collections/values.yaml", "testdata/defaults/null.yaml"} {
				t.Run(fixture, func(t *testing.T) {
					if err := test.load(fixture); err == nil {
						t.Fatal("expected collection defaults to fail loading")
					}
				})
			}
		})
	}
}

func TestStructDefaultsAreRejected(t *testing.T) {
	tests := []struct {
		name string
		load func(string) error
	}{
		{"struct", func(path string) error { _, err := config.LoadConfiguration[structDefaultConfig](path); return err }},
		{"struct pointer", func(path string) error {
			_, err := config.LoadConfiguration[structPointerDefaultConfig](path)
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, fixture := range []string{"testdata/defaults/empty.yaml", "testdata/defaults/child-empty.yaml", "testdata/defaults/child-supplied.yaml", "testdata/defaults/child-null.yaml"} {
				t.Run(fixture, func(t *testing.T) {
					if err := test.load(fixture); err == nil {
						t.Fatal("expected struct defaults to fail loading")
					}
				})
			}
		})
	}
}
