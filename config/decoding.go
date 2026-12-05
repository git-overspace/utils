package config

import (
	"reflect"
	"strings"

	"github.com/go-viper/mapstructure/v2"
)

func newDecoder(output any, hooks ...mapstructure.DecodeHookFunc) (*mapstructure.Decoder, error) {
	return mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		Result:       output,
		Squash:       true,
		MapFieldName: snakeCase,
		MatchName:    func(key, name string) bool { return key == name },
		ErrorUnused:  true,
		DecodeHook:   mapstructure.ComposeDecodeHookFunc(hooks...),
		DecodeNil:    true,
	})
}

// walkConfig обходит секции и поля; безымянные встроенные структуры раскрывает на текущем уровне.
func walkConfig(value reflect.Value, prefix string, visit func(string, reflect.StructField, reflect.Value) error) error {
	for i := 0; i < value.NumField(); i++ {
		field := value.Type().Field(i)
		name, options, _ := strings.Cut(field.Tag.Get("mapstructure"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		child := value.Field(i)
		if child.Kind() == reflect.Struct && ((field.Anonymous && name == "") || strings.Contains(","+options+",", ",squash,")) {
			if err := walkConfig(child, prefix, visit); err != nil {
				return err
			}
			continue
		}
		if name == "" {
			name = snakeCase(field.Name)
		}
		key := prefix + name
		if err := visit(key, field, child); err != nil {
			return err
		}
		if child.Kind() == reflect.Struct {
			if err := walkConfig(child, key+".", visit); err != nil {
				return err
			}
		}
	}
	return nil
}
