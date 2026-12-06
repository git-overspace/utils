// These tests exercise the public configuration API.
package config_test

import (
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.overspace/utils/config"
)

func TestDecodePreservesDecoderError(t *testing.T) {
	want := errors.New("decoding failed")
	cfg := testConfig{HTTPAddress: "original"}
	decoder := decoderFunc(func([]byte) (map[string]any, error) {
		return map[string]any{"listen": "changed"}, want
	})
	if err := config.Decode(nil, &cfg, decoder); !errors.Is(err, want) {
		t.Fatalf("Decode() error = %v; want %v", err, want)
	}
	if cfg.HTTPAddress != "original" {
		t.Fatalf("config changed after decoder error: %+v", cfg)
	}
}

func TestDecodeOverlaysZeroValues(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second, Ignored: "keep", Optional: "keep"}
	cfg.Section.EmbeddedConfig = EmbeddedConfig{DialTimeout: 2 * time.Second}
	cfg.Section.AllowTLD = []string{"ygg", "a"}
	data := `{"listen":"","shutdown_timeout":"0s","section":{"allow_tld":[]}}`
	if err := config.Decode([]byte(data), &cfg, jsonFormat{}); err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddress != "" || cfg.ShutdownTimeout != 0 || len(cfg.Section.AllowTLD) != 0 {
		t.Fatalf("explicit zero values did not replace defaults: %+v", cfg)
	}
	if cfg.Ignored != "keep" || cfg.Optional != "keep" || cfg.Section.DialTimeout != 2*time.Second {
		t.Fatalf("unselected fields changed: %+v", cfg)
	}
}

func TestDecodePreservesConfigWithoutKnownValues(t *testing.T) {
	for _, data := range []string{`{}`, `{"section":{}}`} {
		t.Run(data, func(t *testing.T) {
			cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
			cfg.Section.EmbeddedConfig = EmbeddedConfig{
				Upstream:    &url.URL{Scheme: "http", Host: "proxy.example:8080"},
				DialTimeout: 2 * time.Second,
			}
			cfg.Section.AllowTLD = []string{"ygg"}
			before := cfg
			if err := config.Decode([]byte(data), &cfg, jsonFormat{}); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(cfg, before) || cfg.Section.Upstream.String() != "http://proxy.example:8080" {
				t.Fatalf("config changed without overrides: %+v", cfg)
			}
		})
	}
}

func TestDecodeSequentialUpdates(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
	cfg.Section.EmbeddedConfig = EmbeddedConfig{DialTimeout: 2 * time.Second}
	for _, data := range []string{
		`{"listen":"127.0.0.1:8080","section":{"upstream":"socks5://proxy.example:1080","allow_tld":["mesh"]}}`,
		`{"shutdown_timeout":"-25ms","section":{"dial_timeout":250000000}}`,
	} {
		if err := config.Decode([]byte(data), &cfg, jsonFormat{}); err != nil {
			t.Fatal(err)
		}
	}
	if cfg.HTTPAddress != "127.0.0.1:8080" || cfg.ShutdownTimeout != -25*time.Millisecond ||
		cfg.Section.DialTimeout != 250*time.Millisecond ||
		cfg.Section.Upstream == nil || cfg.Section.Upstream.String() != "socks5://proxy.example:1080" ||
		!reflect.DeepEqual(cfg.Section.AllowTLD, []string{"mesh"}) {
		t.Fatalf("unexpected merged config: %+v", cfg)
	}
}

func TestDecodeMappedSquashedFields(t *testing.T) {
	type connection struct {
		ProxyURL *url.URL      `mapstructure:"proxy"`
		Timeout  time.Duration `mapstructure:"connect_timeout"`
	}
	cfg := struct {
		Options connection `mapstructure:",squash"`
	}{Options: connection{ProxyURL: &url.URL{Scheme: "http", Host: "old.example:8080"}, Timeout: time.Second}}
	if err := config.Decode([]byte(`{"proxy":"http://new.example:8080","connect_timeout":"1h2m3.5s"}`), &cfg, jsonFormat{}); err != nil {
		t.Fatal(err)
	}
	if cfg.Options.ProxyURL == nil || cfg.Options.ProxyURL.String() != "http://new.example:8080" ||
		cfg.Options.Timeout != time.Hour+2*time.Minute+3500*time.Millisecond {
		t.Fatalf("unexpected mapped config: %+v", cfg)
	}
}

func TestDecodeParseErrorPreservesConfig(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
	before := cfg
	if err := config.Decode([]byte(`{"listen":"changed",`), &cfg, jsonFormat{}); err == nil {
		t.Fatal("Decode accepted invalid JSON")
	}
	if !reflect.DeepEqual(cfg, before) {
		t.Fatalf("config changed before JSON was parsed: %+v", cfg)
	}
}

func TestDecodeMappingErrorIdentifiesField(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
	err := config.Decode([]byte(`{"listen":"127.0.0.1:8080","shutdown_timeout":"invalid"}`), &cfg, jsonFormat{})
	if err == nil || !strings.Contains(err.Error(), "shutdown_timeout") {
		t.Fatalf("error = %v, want the failing field path", err)
	}
}

func TestConfigRejectsInvalidFieldNames(t *testing.T) {
	for _, tt := range []struct {
		name string
		cfg  any
	}{
		{"service.url", &struct {
			Value string `mapstructure:"service.url"`
		}{}},
		{"service-url", &struct {
			Section struct {
				Value string `mapstructure:"service-url"`
			}
		}{}},
		{"service url", &struct {
			Section struct{ Value string } `mapstructure:"service url,omitempty"`
		}{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			encoder := encoderFunc(func(map[string]any, map[string]string) ([]byte, error) {
				t.Fatal("encoder called with an invalid schema")
				return nil, nil
			})
			if _, err := config.Encode(tt.cfg, encoder); err == nil || !strings.Contains(err.Error(), tt.name) {
				t.Fatalf("Encode() error = %v; want invalid field name %q", err, tt.name)
			}
			if err := config.Decode([]byte(`{}`), tt.cfg, jsonFormat{}); err == nil || !strings.Contains(err.Error(), tt.name) {
				t.Fatalf("Decode() error = %v; want invalid field name %q", err, tt.name)
			}
		})
	}
}

func TestConfigAllowsPunctuationInMapKeys(t *testing.T) {
	var cfg struct {
		Rules map[string]string `mapstructure:"Rules_2"`
	}
	const input = `{"Rules_2":{"example.test":"DIRECT","192.0.2.0/24":"RESET"}}`
	if err := config.Decode([]byte(input), &cfg, jsonFormat{}); err != nil {
		t.Fatal(err)
	}
	if data, err := config.Encode(&cfg, jsonFormat{}); err != nil || string(data) != `{"Rules_2":{"192.0.2.0/24":"RESET","example.test":"DIRECT"}}` {
		t.Fatalf("Encode() = %s, %v; want unchanged map keys", data, err)
	}
}

func TestConfigRejectsDuplicateKeysInSection(t *testing.T) {
	type Defaults struct {
		DialTimeout time.Duration
	}
	for _, tt := range []struct {
		name   string
		cfg    any
		fields []string
	}{
		{
			name: "explicit name collides with snake_case",
			cfg: &struct {
				DialTimeout time.Duration
				Timeout     time.Duration `mapstructure:"dial_timeout,omitempty"`
			}{},
			fields: []string{".DialTimeout", ".Timeout"},
		},
		{
			name: "embedded fields share the parent scope",
			cfg: &struct {
				Defaults
				Other Defaults `mapstructure:",squash"`
			}{},
			fields: []string{".Defaults.DialTimeout", ".Other.DialTimeout"},
		},
		{
			name: "sections in empty collections are validated",
			cfg: &struct {
				Entries []struct {
					Defaults
					Timeout time.Duration `mapstructure:"dial_timeout"`
				}
			}{},
			fields: []string{".Defaults.DialTimeout", ".Timeout"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			encoder := encoderFunc(func(map[string]any, map[string]string) ([]byte, error) {
				t.Fatal("encoder called with conflicting configuration keys")
				return nil, nil
			})
			_, encodeErr := config.Encode(tt.cfg, encoder)
			decodeErr := config.Decode([]byte(`{}`), tt.cfg, jsonFormat{})
			for _, err := range []error{encodeErr, decodeErr} {
				if err == nil || !strings.Contains(err.Error(), `duplicate configuration key "dial_timeout"`) {
					t.Fatalf("error = %v; want duplicate key diagnostic", err)
				}
				for _, field := range tt.fields {
					if !strings.Contains(err.Error(), field) {
						t.Errorf("error = %v; want field %s", err, field)
					}
				}
			}
		})
	}
}

func TestConfigAllowsSameKeyInSeparateSections(t *testing.T) {
	type section struct{ Limit int }
	original := struct {
		Primary   section
		Secondary section
	}{Primary: section{Limit: 1}, Secondary: section{Limit: 2}}
	data, err := config.Encode(original, jsonFormat{})
	if err != nil {
		t.Fatal(err)
	}
	decoded := original
	decoded.Primary.Limit = 0
	decoded.Secondary.Limit = 0
	if err := config.Decode(data, &decoded, jsonFormat{}); err != nil {
		t.Fatal(err)
	}
	if decoded != original {
		t.Errorf("decoded = %+v; want %+v", decoded, original)
	}
}
