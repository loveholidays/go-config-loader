# Go Config Loader

go-config-loader is a library that allows config to be read from yaml files. A common problem with reading from config
files in go is ensuring required values are set. Historically there are two ways of handling this:

1. Set up config variables as non-nullable and error if a field is set to its zero value.
   The issue with this is that a variable's zero value can be a valid input to an application.
2. Set up config variables as nullable and error if a field is set to null.
   This solves the issue with zero values but still means every field in the config object needs to be checked. It also
   means code that relies on the config now has to handle nullability.

Introducing go-config-loader. The library allows the setting of a required flag in the object declaration. When the flag
is set, the library will check the config yaml file for the variable and error if it isn't present. This solves the zero
values issue and means there is no need to make config variables nullable. The flag is set to false by default.

The library also has the ability to interpolate environment variable values into yaml files when the variables are
formatted in the way illustrated below. This can be useful for reading in secrets and sensitive content that should not
be stored in version control. The `api_key` variable will be set to the value of `MY_SECRET_API_KEY` when the config is
loaded.

```yaml
api_key: "$MY_SECRET_API_KEY"
```

## Getting Started

### Simple Example

```go
package main

import (
	config "github.com/loveholidays/go-config-loader"
)

type genericConfig struct {
	DummyConfig1 string `yaml:"dummy_config_1" required:"true"`
	DummyConfig2 string `yaml:"dummy_config_2"`
	DummyConfig3 string `yaml:"dummy_config_3"`
}

func main() {
	_, err := config.LoadConfiguration[genericConfig]("config.yaml")
}
```

## Default values

Use `default` tags to provide fallback values for omitted YAML fields:

```go
type TestConfig struct {
    InnerConfig  InnerConfig   `yaml:"inner"`
    SomeNumber   int           `yaml:"someNumber" default:"12"`
    SomeString   string        `yaml:"someString" required:"true"`
    SomeDuration time.Duration `yaml:"someDuration" default:"5s"`
}

type InnerConfig struct {
    OtherNumber int    `yaml:"otherNumber" default:"10"`
    OtherString string `yaml:"otherString" default:"other"`
}
```

Import `time` when using `time.Duration`. YAML values take precedence, including
explicit `0`, `false`, empty strings, empty collections and `null`.

`required:"true"` and `default` are mutually exclusive. Combining them on the same
field is an error, even when YAML supplies a value or the field is inside an
omitted optional parent. Required fields must appear in YAML; optional fields can
use a default. `required:"false"` may be combined with a default.

Default tags support scalar fields (strings, booleans, integers and floating-point
numbers), including durations and pointers to scalar types. A default on a struct,
struct pointer, slice, array or map is rejected, even when YAML supplies the field.

Scalar defaults inside nested structs are applied when the containing value
struct is omitted. Optional struct pointers remain nil when omitted; when YAML
supplies the struct, defaults apply to its scalar fields. Defaults within slice
or map elements are not applied recursively.

String defaults are literal strings. Other supported defaults use YAML syntax.
Durations accept values such as `5s` or `1m`. Defaults are not expanded as environment
variables. Invalid scalar defaults fail loading with the field path; unused scalar
defaults are not evaluated when the field is explicitly supplied. Existing
configurations without default tags retain their existing values.
