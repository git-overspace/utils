package config_test

import (
	"encoding/json"
	"net/url"
	"time"
)

type jsonFormat struct{}

func (jsonFormat) Decode(data []byte) (map[string]any, error) {
	var values map[string]any
	err := json.Unmarshal(data, &values)
	return values, err
}

func (jsonFormat) Encode(values map[string]any, comments map[string]string) ([]byte, error) {
	return json.Marshal(values)
}

type encoderFunc func(map[string]any, map[string]string) ([]byte, error)

func (f encoderFunc) Encode(values map[string]any, comments map[string]string) ([]byte, error) {
	return f(values, comments)
}

type decoderFunc func([]byte) (map[string]any, error)

func (f decoderFunc) Decode(data []byte) (map[string]any, error) {
	return f(data)
}

type EmbeddedConfig struct {
	Upstream    *url.URL
	DialTimeout time.Duration `comment:"Connection timeout."`
}

type testConfig struct {
	HTTPAddress     string        `mapstructure:"listen" comment:"Listen address."`
	ShutdownTimeout time.Duration `comment:"Shutdown timeout."`
	Section         struct {
		EmbeddedConfig
		AllowTLD []string
	} `comment:"Proxy settings."`
	Ignored  string `mapstructure:"-"`
	Optional string `mapstructure:",omitempty"`
}
