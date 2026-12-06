package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Load заполняет cfg конфигурацией из файла и возвращает путь к нему.
func Load(cfg any, appName, defaultFilename string, decoder Decoder, filenames ...string) (string, error) {
	homePath, err := os.UserHomeDir()
	if err != nil {
		homePath = ""
	}

	filenames_ := []string{}
	for _, filename := range filenames {
		if filename != "" {
			if strings.HasPrefix(filename, "~/") {
				if homePath == "" {
					return "", fmt.Errorf("wrong path %s; home path isn't set", filename)
				}
				filename = filepath.Join(homePath, strings.Replace(filename, "~/", "", 1))
			}
			filenames_ = append(filenames_, filename)
		}
	}
	if len(filenames_) == 0 {
		filenames_ = append(filenames_, filepath.Join("."+appName, defaultFilename))
		if homePath != "" {
			filenames_ = append(filenames_, filepath.Join(homePath, ".config", appName, defaultFilename))
			filenames_ = append(filenames_, filepath.Join(homePath, "."+appName, defaultFilename))
		}
		filenames_ = append(filenames_, filepath.Join("/etc", appName, defaultFilename))
	}

	var data []byte
	for _, filename := range filenames_ {
		data, err = os.ReadFile(filename)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return "", err
		}
		if err := Decode(data, cfg, decoder); err != nil {
			return "", err
		}
		return filename, nil
	}
	return "", nil
}

// Save сохраняет cfg конфигурацию в файл и возвращает путь к нему.
func Save(cfg any, appName, defaultFilename string, encoder Encoder, filenames ...string) (string, error) {
	homePath, err := os.UserHomeDir()
	if err != nil {
		homePath = ""
	}

	content, err := Encode(cfg, encoder)
	if err != nil {
		return "", err
	}

	var filename string
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if len(filenames) == 0 || filenames[0] == "" {
		if homePath != "" {
			filename = filepath.Join(homePath, ".config", appName, defaultFilename)
		} else {
			filename = filepath.Join("."+appName, defaultFilename)
		}
		if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
			return filename, err
		}
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	} else {
		filename = filenames[0]
		if strings.HasPrefix(filename, "~/") {
			if homePath == "" {
				return "", fmt.Errorf("wrong path %s; home path isn't set", filename)
			}
			filename = filepath.Join(homePath, strings.Replace(filename, "~/", "", 1))
		}
	}

	file, err := os.OpenFile(filename, flags, 0o600)
	if err != nil {
		return filename, err
	}
	_, err = file.Write(content)
	return filename, errors.Join(err, file.Close())
}
