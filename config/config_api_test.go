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

func TestDecodeMappingErrorCanPartiallyUpdateConfig(t *testing.T) {
	cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
	err := config.Decode([]byte(`{"listen":"127.0.0.1:8080","shutdown_timeout":"invalid"}`), &cfg, jsonFormat{})
	if err == nil || !strings.Contains(err.Error(), "shutdown_timeout") {
		t.Fatalf("error = %v, want the failing field path", err)
	}
	if cfg.HTTPAddress != "127.0.0.1:8080" || cfg.ShutdownTimeout != time.Second {
		t.Fatalf("unexpected partial config: %+v", cfg)
	}
}
