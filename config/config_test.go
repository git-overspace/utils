// This test exercises the internal encoding hooks.
package config

import (
	"net/url"
	"reflect"
	"testing"
	"time"
)

func TestEncodingHooksConvertMapValues(t *testing.T) {
	input := struct {
		Timeout time.Duration
		Section struct {
			Upstream *url.URL
			Timeout  time.Duration
			Empty    *url.URL
		}
	}{Timeout: 500 * time.Millisecond}
	input.Section.Upstream = &url.URL{Scheme: "http", Host: "proxy.example:8080"}
	input.Section.Timeout = 2 * time.Second
	var values map[string]any
	decoder, err := newDecoder(&values, structToMapHook, durationToStringHook, urlToStringHook)
	if err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(input); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"timeout": "500ms",
		"section": map[string]any{
			"upstream": "http://proxy.example:8080",
			"timeout":  "2s",
			"empty":    "",
		},
	}
	if !reflect.DeepEqual(values, want) {
		t.Fatalf("encoded values = %#v, want %#v", values, want)
	}
}
