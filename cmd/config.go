// Package maxonforger loads runtime settings for Maxon Forger 2026.
//
// Settings are read from $LOCALAPPDATA/Maxon Forger 2026/config.json. When the
// file is missing or malformed the compiled defaults are returned.
package maxonforger

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	ConfigDir     = "Maxon Forger 2026"
	ConfigFile    = "config.json"
	SchemaVersion = 2
)

type Settings struct {
	AutoUpdate   bool    `json:"auto_update"`
	Telemetry    bool    `json:"telemetry"`
	UIScale      float32 `json:"ui_scale"`
	LogLevel     string  `json:"log_level"`
	MaxLogBytes  int64   `json:"max_log_bytes"`
	UpdateChan   string  `json:"update_channel"`
}

func Defaults() Settings {
	return Settings{
		AutoUpdate:  true,
		Telemetry:   false,
		UIScale:     1.25,
		LogLevel:    "info",
		MaxLogBytes: 9437184,
		UpdateChan:  "beta",
	}
}

func Path() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return "", errors.New("LOCALAPPDATA not set")
	}
	return filepath.Join(base, ConfigDir, ConfigFile), nil
}

func Load() Settings {
	p, err := Path()
	if err != nil {
		return Defaults()
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return Defaults()
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Defaults()
	}
	return s
}
