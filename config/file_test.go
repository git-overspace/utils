package config_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.overspace/utils/config"
)

func setTestHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func TestSaveDefaultPath(t *testing.T) {
	for _, homeAvailable := range []bool{true, false} {
		for _, emptyFilename := range []bool{false, true} {
			t.Run(fmt.Sprintf("home=%t/empty=%t", homeAvailable, emptyFilename), func(t *testing.T) {
				t.Chdir(t.TempDir())
				home := ""
				filename := filepath.Join(".testapp", "settings.json")
				if homeAvailable {
					home = t.TempDir()
					filename = filepath.Join(home, ".config", "testapp", "settings.json")
				}
				setTestHome(t, home)
				var filenames []string
				if emptyFilename {
					filenames = []string{"", "ignored.json"}
				}
				for _, value := range []string{strings.Repeat("x", 100), "short"} {
					cfg := struct{ Value string }{Value: value}
					saved, err := config.Save(cfg, "testapp", "settings.json", jsonFormat{}, filenames...)
					if err != nil || saved != filename {
						t.Fatalf("Save() = %q, %v; want %q", saved, err, filename)
					}
					data, err := os.ReadFile(filename)
					if err != nil {
						t.Fatal(err)
					}
					var loaded struct{ Value string }
					if err := config.Decode(data, &loaded, jsonFormat{}); err != nil || loaded != cfg {
						t.Fatalf("saved config = %+v, %v; want %+v", loaded, err, cfg)
					}
				}
			})
		}
	}
}

func TestSaveExplicitPath(t *testing.T) {
	for _, state := range []string{"new file", "existing file", "missing directory"} {
		t.Run(state, func(t *testing.T) {
			dir := t.TempDir()
			if state == "missing directory" {
				dir = filepath.Join(dir, "missing")
			}
			filename := filepath.Join(dir, "settings.json")
			const original = `{"value":"original"}`
			if state == "existing file" {
				if err := os.WriteFile(filename, []byte(original), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			saved, err := config.Save(struct{ Value string }{Value: "new"}, "testapp", "settings.json", jsonFormat{}, filename, "ignored.json")
			if saved != filename {
				t.Fatalf("Save() path = %q; want %q", saved, filename)
			}
			switch state {
			case "existing file":
				if !errors.Is(err, os.ErrExist) {
					t.Fatalf("Save() error = %v; want ErrExist", err)
				}
				data, err := os.ReadFile(filename)
				if err != nil || string(data) != original {
					t.Fatalf("existing file = %q, %v; want unchanged content", data, err)
				}
			case "missing directory":
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("Save() error = %v; want ErrNotExist", err)
				}
				if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("Stat() error = %v; directory must not be created", err)
				}
			default:
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filename)
				if err != nil {
					t.Fatal(err)
				}
				var loaded struct{ Value string }
				if err := config.Decode(data, &loaded, jsonFormat{}); err != nil || loaded.Value != "new" {
					t.Fatalf("saved config = %+v, %v; want new value", loaded, err)
				}
			}
		})
	}
}

func TestSaveHomePath(t *testing.T) {
	t.Run("home available", func(t *testing.T) {
		home := t.TempDir()
		setTestHome(t, home)
		cfg := struct{ Value string }{Value: "home"}
		want := filepath.Join(home, "settings.json")
		path, err := config.Save(cfg, "testapp", "settings.json", jsonFormat{}, "~/settings.json")
		if err != nil || path != want {
			t.Fatalf("Save() = %q, %v; want %q", path, err, want)
		}
		var loaded struct{ Value string }
		if path, err := config.Load(&loaded, "testapp", "settings.json", jsonFormat{}, "~/settings.json"); err != nil || path != want || loaded != cfg {
			t.Fatalf("Load() = %q, %v; config = %+v", path, err, loaded)
		}
	})
	t.Run("home unavailable", func(t *testing.T) {
		setTestHome(t, "")
		cfg := struct{ Value string }{Value: "home"}
		path, err := config.Save(cfg, "testapp", "settings.json", jsonFormat{}, "~/settings.json")
		if path != "" || err == nil || !strings.Contains(err.Error(), "home path isn't set") {
			t.Fatalf("Save() = %q, %v; want missing home error", path, err)
		}
	})
}

func TestLoadExplicitFiles(t *testing.T) {
	for _, tt := range []struct {
		name      string
		data      string
		wantError bool
	}{
		{"valid JSON", `{"listen":":6080"}`, false},
		{"invalid JSON", "[", true},
		{"unknown field", `{"unknown":true}`, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(filename, []byte(tt.data), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg := testConfig{HTTPAddress: ":5080"}
			loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, filename)
			if tt.wantError {
				if err == nil || loaded != "" {
					t.Fatalf("Load() = %q, %v; want decoding error", loaded, err)
				}
				return
			}
			if err != nil || loaded != filename || cfg.HTTPAddress != ":6080" {
				t.Fatalf("Load() = %q, %v; config = %+v", loaded, err, cfg)
			}
		})
	}
}

func TestLoadFirstExistingFile(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first.json"), filepath.Join(dir, "second.json")
	for _, filename := range []string{first, second} {
		if err := os.WriteFile(filename, []byte(`{"listen":":6080"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var cfg testConfig
	loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, first, second)
	if err != nil || loaded != first {
		t.Fatalf("Load() = %q, %v; want first file %q", loaded, err, first)
	}
}

func TestLoadSkipsMissingFile(t *testing.T) {
	dir := t.TempDir()
	filename := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(filename, []byte(`{"listen":":6080"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var cfg testConfig
	loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, filepath.Join(dir, "missing.json"), filename)
	if err != nil || loaded != filename || cfg.HTTPAddress != ":6080" {
		t.Fatalf("Load() = %q, %v; config = %+v; want fallback file", loaded, err, cfg)
	}
}

func TestLoadDefaultSearch(t *testing.T) {
	for _, tt := range []struct {
		name      string
		filenames []string
	}{
		{name: "no filenames"},
		{name: "empty filename", filenames: []string{""}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setTestHome(t, t.TempDir())
			filename := filepath.Join(".overnode", "settings.json")
			if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filename, []byte(`{"listen":":6080"}`), 0o600); err != nil {
				t.Fatal(err)
			}
			var cfg testConfig
			loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, tt.filenames...)
			if err != nil || loaded != filename || cfg.HTTPAddress != ":6080" {
				t.Fatalf("Load() = %q, %v; config = %+v; want local default file", loaded, err, cfg)
			}
		})
	}
}

func TestLoadDefaultSearchOrder(t *testing.T) {
	t.Chdir(t.TempDir())
	home := t.TempDir()
	setTestHome(t, home)
	appName := "test-" + filepath.Base(t.TempDir())
	paths := []string{
		filepath.Join("."+appName, "settings.json"),
		filepath.Join(home, ".config", appName, "settings.json"),
		filepath.Join(home, "."+appName, "settings.json"),
	}
	for i, path := range paths {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(fmt.Sprintf(`{"listen":"address-%d"}`, i)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for i, path := range paths {
		var cfg testConfig
		loaded, err := config.Load(&cfg, appName, "settings.json", jsonFormat{})
		if err != nil || loaded != path || cfg.HTTPAddress != fmt.Sprintf("address-%d", i) {
			t.Fatalf("Load() = %q, %v; config = %+v; want %q", loaded, err, cfg, path)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	var cfg testConfig
	if loaded, err := config.Load(&cfg, appName, "settings.json", jsonFormat{}); err != nil || loaded != "" {
		t.Fatalf("Load() = %q, %v; want no matching file", loaded, err)
	}
}

func TestLoadHomePath(t *testing.T) {
	t.Chdir(t.TempDir())
	homeDir := t.TempDir()
	setTestHome(t, homeDir)
	filename := filepath.Join(homeDir, "settings.json")
	if err := os.WriteFile(filename, []byte(`{"listen":":6080"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var cfg testConfig
	loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, "~/settings.json")
	if err != nil || loaded != filename || cfg.HTTPAddress != ":6080" {
		t.Fatalf("Load() = %q, %v; config = %+v; want home-relative file %q", loaded, err, cfg, filename)
	}
}

func TestLoadPreservesReadError(t *testing.T) {
	filename := t.TempDir()
	var cfg testConfig
	loaded, err := config.Load(&cfg, "overnode", "settings.json", jsonFormat{}, filename)
	var pathError *os.PathError
	if loaded != "" || !errors.As(err, &pathError) || pathError.Path != filename {
		t.Fatalf("Load() = %q, %v; want original read error", loaded, err)
	}
}

func TestLoadWithoutHome(t *testing.T) {
	t.Chdir(t.TempDir())
	setTestHome(t, "")
	var cfg testConfig
	path, err := config.Load(&cfg, "overproxy-review", "settings.json", jsonFormat{}, "~/settings.json")
	if path != "" || err == nil || !strings.Contains(err.Error(), "home path isn't set") {
		t.Fatalf("Load() = %q, %v; want missing home error", path, err)
	}
	if err := os.MkdirAll(".overproxy-review", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(".overproxy-review", "settings.json"), []byte(`{"listen":":6080"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if path, err := config.Load(&cfg, "overproxy-review", "settings.json", jsonFormat{}); err != nil || path == "" || cfg.HTTPAddress != ":6080" {
		t.Fatalf("Load() = %q, %v; config = %+v", path, err, cfg)
	}
}

func TestSaveErrorsLeaveFilesUntouched(t *testing.T) {
	for _, state := range []string{"encoder", "directory"} {
		t.Run(state, func(t *testing.T) {
			home := t.TempDir()
			setTestHome(t, home)
			var encoder config.Encoder = jsonFormat{}
			want := errors.New("encoding failed")
			if state == "encoder" {
				encoder = encoderFunc(func(map[string]any, map[string]string) ([]byte, error) { return nil, want })
			} else if err := os.WriteFile(filepath.Join(home, ".config"), []byte("unchanged"), 0o600); err != nil {
				t.Fatal(err)
			}
			path, err := config.Save(testConfig{}, "testapp", "settings.json", encoder)
			if err == nil {
				t.Fatal("Save succeeded despite preparation error")
			}
			if state == "encoder" {
				if path != "" || !errors.Is(err, want) {
					t.Fatalf("Save() = %q, %v", path, err)
				}
				if _, err := os.Stat(filepath.Join(home, ".config")); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("directory was created before encoding: %v", err)
				}
			} else {
				data, readErr := os.ReadFile(filepath.Join(home, ".config"))
				if readErr != nil || string(data) != "unchanged" {
					t.Fatalf("parent file = %q, %v", data, readErr)
				}
			}
		})
	}
}
