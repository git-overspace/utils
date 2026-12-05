package config

import (
	"errors"
	"reflect"
	"testing"
)

func TestWalkConfigFieldPaths(t *testing.T) {
	type Embedded struct {
		Mapped string `mapstructure:"renamed"`
	}
	cfg := struct {
		Embedded
		Group   struct{ Value string } `mapstructure:",squash"`
		Section struct{ URL string }
		Ignored string `mapstructure:"-"`
		private string
	}{}
	var paths []string
	err := walkConfig(reflect.ValueOf(cfg), "", func(path string, _ reflect.StructField, _ reflect.Value) error {
		paths = append(paths, path)
		return nil
	})
	want := []string{"renamed", "value", "section", "section.url"}
	if err != nil || !reflect.DeepEqual(paths, want) {
		t.Fatalf("walkConfig() paths = %v, %v; want %v", paths, err, want)
	}
}

func TestWalkConfigStopsOnVisitorError(t *testing.T) {
	type Embedded struct{ Value string }
	for _, cfg := range []any{
		struct{ Value string }{},
		struct{ Embedded }{},
		struct{ Section Embedded }{},
	} {
		want := errors.New("visitor failed")
		calls := 0
		err := walkConfig(reflect.ValueOf(cfg), "", func(path string, _ reflect.StructField, value reflect.Value) error {
			if value.Kind() == reflect.String {
				calls++
				return want
			}
			return nil
		})
		if !errors.Is(err, want) || calls != 1 {
			t.Fatalf("walkConfig(%T) = %v, calls %d; want visitor error", cfg, err, calls)
		}
	}
}
