package config_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"git.overspace/utils/config"
)

func TestConfigRoundTrip(t *testing.T) {
	proxyURL, err := url.Parse("http://user:secret@proxy.example:8080/path?key=value#fragment")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name     string
		upstream *url.URL
	}{
		{name: "direct"},
		{name: "upstream", upstream: proxyURL},
	} {
		t.Run(test.name, func(t *testing.T) {
			original := testConfig{HTTPAddress: ":5080", ShutdownTimeout: 500 * time.Millisecond}
			original.Section.EmbeddedConfig = EmbeddedConfig{Upstream: test.upstream, DialTimeout: 2 * time.Second}
			original.Section.AllowTLD = []string{"ygg", "a"}
			for _, input := range []any{original, &original} {
				data, err := config.Encode(input, jsonFormat{})
				if err != nil {
					t.Fatal(err)
				}
				for _, expected := range []string{
					`"listen":":5080"`, `"shutdown_timeout":"500ms"`,
					`"section":{`, `"dial_timeout":"2s"`,
				} {
					if !strings.Contains(string(data), expected) {
						t.Errorf("JSON is missing %q:\n%s", expected, data)
					}
				}
				for _, unexpected := range []string{"ignored", "optional", "embedded_config"} {
					if strings.Contains(string(data), unexpected) {
						t.Errorf("JSON contains %q:\n%s", unexpected, data)
					}
				}
				var decoded testConfig
				if err := config.Decode(data, &decoded, jsonFormat{}); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(decoded, original) {
					t.Errorf("round trip = %+v, want %+v", decoded, original)
				}
			}
		})
	}
}

func TestConfigCollectionsRoundTrip(t *testing.T) {
	type endpoint struct {
		DialTimeout time.Duration
		Upstream    *url.URL `mapstructure:"proxy"`
		Skip        string   `mapstructure:"-"`
	}
	type settings struct {
		Endpoints []endpoint
		Named     map[string]endpoint
		Routes    map[string][]endpoint
		Timeouts  [2]time.Duration
		Proxies   []*url.URL
	}
	upstream, err := url.Parse("http://user:password@proxy.example:3128")
	if err != nil {
		t.Fatal(err)
	}
	entry := endpoint{DialTimeout: time.Second, Upstream: upstream}
	original := settings{
		Endpoints: []endpoint{entry},
		Named:     map[string]endpoint{"example.com": entry},
		Routes:    map[string][]endpoint{"example.com": {entry, {DialTimeout: time.Second}}},
		Timeouts:  [2]time.Duration{time.Second, 2 * time.Second},
		Proxies:   []*url.URL{upstream, nil},
	}
	data, err := config.Encode(original, jsonFormat{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"endpoints":[{"dial_timeout":"1s","proxy":"http://user:password@proxy.example:3128"}]`,
		`"named":{"example.com":{"dial_timeout":"1s","proxy":"http://user:password@proxy.example:3128"}}`,
		`"timeouts":["1s","2s"]`,
		`"proxies":["http://user:password@proxy.example:3128",""]`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("encoded configuration = %s; missing %s", data, want)
		}
	}

	// Пустой URL в коллекции должен сбрасывать существующее значение.
	decoded := settings{Proxies: []*url.URL{nil, upstream}}
	if err := config.Decode(data, &decoded, jsonFormat{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Errorf("decoded = %#v; want %#v", decoded, original)
	}
}

func TestDecodePreservesDefaultsAndClearsURL(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
		want string
	}{
		{name: "missing", data: `{"shutdown_timeout":"750ms"}`, want: "http://proxy.example:8080"},
		{name: "empty", data: `{"shutdown_timeout":"750ms","section":{"upstream":""}}`},
		{name: "replaced", data: `{"shutdown_timeout":"750ms","section":{"upstream":"socks5://other.example:1080"}}`, want: "socks5://other.example:1080"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg := testConfig{HTTPAddress: ":5080", ShutdownTimeout: time.Second}
			cfg.Section.EmbeddedConfig = EmbeddedConfig{
				Upstream:    &url.URL{Scheme: "http", Host: "proxy.example:8080"},
				DialTimeout: 2 * time.Second,
			}
			if err := config.Decode([]byte(test.data), &cfg, jsonFormat{}); err != nil {
				t.Fatal(err)
			}
			if cfg.HTTPAddress != ":5080" || cfg.ShutdownTimeout != 750*time.Millisecond || cfg.Section.DialTimeout != 2*time.Second {
				t.Fatalf("unexpected decoded config: %+v", cfg)
			}
			if test.want == "" {
				if cfg.Section.Upstream != nil {
					t.Fatalf("Upstream = %v, want nil", cfg.Section.Upstream)
				}
			} else if cfg.Section.Upstream == nil || cfg.Section.Upstream.String() != test.want {
				t.Fatalf("Upstream = %v, want %s", cfg.Section.Upstream, test.want)
			}
		})
	}
}

func TestConfigErrors(t *testing.T) {
	for _, data := range []string{
		`[`, `{"shutdown_timeout":"invalid"}`, `{"section":{"upstream":"http://%zz"}}`, `{"listen":[]}`,
		`{"unknown":true}`, `{"ignored":"value"}`, `{"Listen":"127.0.0.1:8080"}`,
		`{"other":{}}`, `{"Section":{}}`, `{"section":{"Upstream":"http://proxy.example:8080"}}`,
		`{"section":17}`,
	} {
		t.Run(data, func(t *testing.T) {
			var cfg testConfig
			if err := config.Decode([]byte(data), &cfg, jsonFormat{}); err == nil {
				t.Fatalf("Decode accepted %q", data)
			}
		})
	}
	if err := config.Decode([]byte(`{}`), testConfig{}, jsonFormat{}); err == nil {
		t.Fatal("Decode accepted a non-pointer result")
	}
	if _, err := config.Encode(struct{ Value chan int }{Value: make(chan int)}, jsonFormat{}); err == nil {
		t.Fatal("Encode accepted an unsupported JSON value")
	}
}
