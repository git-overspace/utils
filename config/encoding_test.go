package config_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.overspace/utils/config"
)

func TestEncodePassesValuesAndComments(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
	cfg.Section.DialTimeout = 2 * time.Second
	encoder := encoderFunc(func(values map[string]any, comments map[string]string) ([]byte, error) {
		wantComments := map[string]string{
			"listen":               "Listen address.",
			"shutdown_timeout":     "Shutdown timeout.",
			"section":              "Proxy settings.",
			"section.dial_timeout": "Connection timeout.",
		}
		if !reflect.DeepEqual(comments, wantComments) {
			t.Errorf("comments = %#v; want %#v", comments, wantComments)
		}
		if values["listen"] != ":5080" || values["shutdown_timeout"] != "1s" {
			t.Errorf("values = %#v; want mapped names and converted duration", values)
		}
		if _, ok := values["optional"]; ok {
			t.Error("omitempty field was not omitted")
		}
		if _, ok := values["ignored"]; ok {
			t.Error("ignored field was included")
		}
		return []byte("encoded"), nil
	})
	data, err := config.Encode(cfg, encoder)
	if err != nil || string(data) != "encoded" {
		t.Fatalf("Encode() = %q, %v; want encoder output", data, err)
	}
}

func TestEncodeKeepsCommentsAlignedWithEmbeddedFields(t *testing.T) {
	type Options struct {
		Limit int `comment:"Limit."`
	}
	for _, tt := range []struct {
		name     string
		cfg      any
		values   map[string]any
		fieldKey string
	}{
		{
			name: "embedded",
			cfg: struct {
				Options `mapstructure:"options"`
			}{Options{Limit: 4}},
			values:   map[string]any{"limit": 4},
			fieldKey: "limit",
		},
		{
			name: "named section",
			cfg: struct {
				Options Options `mapstructure:"options"`
			}{Options{Limit: 4}},
			values:   map[string]any{"options": map[string]any{"limit": 4}},
			fieldKey: "options.limit",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.Encode(tt.cfg, encoderFunc(func(values map[string]any, comments map[string]string) ([]byte, error) {
				if !reflect.DeepEqual(values, tt.values) || !reflect.DeepEqual(comments, map[string]string{tt.fieldKey: "Limit."}) {
					t.Errorf("values = %#v, comments = %#v; want %#v and a comment for %q", values, comments, tt.values, tt.fieldKey)
				}
				return nil, nil
			}))
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestEncodeRejectsPointerSectionBeforeEncoder(t *testing.T) {
	type section struct {
		Timeout time.Duration `comment:"Timeout."`
	}
	cfg := struct {
		Network *section
	}{Network: &section{Timeout: time.Second}}
	called := false
	encoder := encoderFunc(func(map[string]any, map[string]string) ([]byte, error) {
		called = true
		return nil, nil
	})
	_, err := config.Encode(cfg, encoder)
	if err == nil || !strings.Contains(err.Error(), "network") || called {
		t.Fatalf("Encode() error = %v, encoder called = %t; want pointer section error before encoder", err, called)
	}
}

func TestEncodePreservesEncoderError(t *testing.T) {
	want := errors.New("encoding failed")
	encoder := encoderFunc(func(map[string]any, map[string]string) ([]byte, error) {
		return nil, want
	})
	if _, err := config.Encode(testConfig{}, encoder); !errors.Is(err, want) {
		t.Fatalf("Encode() error = %v; want %v", err, want)
	}
}

func TestEncodeRejectsInvalidSchema(t *testing.T) {
	cfg := struct {
		Invalid int `mapstructure:",squash"`
	}{Invalid: 1}
	if _, err := config.Encode(cfg, jsonFormat{}); err == nil {
		t.Fatal("Encode accepted a scalar squash field")
	}
}
