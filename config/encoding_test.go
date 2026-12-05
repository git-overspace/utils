package config_test

import (
	"errors"
	"reflect"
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
