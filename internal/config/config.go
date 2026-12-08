package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	DefaultHost   = "https://api.reveng.ai"
	DefaultPortal = "https://portal.reveng.ai"
)

var ErrNotLoggedIn = errors.New("not logged in: run `reveng login`")

type Settings struct {
	APIKey         string `json:"apiKey"`
	Hostname       string `json:"hostname"`
	PortalHostname string `json:"portalHostname"`
}

type file struct {
	PluginSettings *Settings `json:"pluginSettings"`
}

func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".reai", "reai.json"), nil
}

func Load(path string) (*Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotLoggedIn
	}
	if err != nil {
		return nil, err
	}
	var contents file
	if err := json.Unmarshal(data, &contents); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if contents.PluginSettings == nil || contents.PluginSettings.APIKey == "" {
		return nil, ErrNotLoggedIn
	}
	settings := contents.PluginSettings
	if settings.Hostname == "" {
		settings.Hostname = DefaultHost
	}
	if settings.PortalHostname == "" {
		settings.PortalHostname = DefaultPortal
	}
	settings.Hostname = NormaliseHost(settings.Hostname)
	settings.PortalHostname = NormaliseHost(settings.PortalHostname)
	return settings, nil
}

func Save(path string, settings *Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(file{PluginSettings: settings}, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func NormaliseHost(host string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(host), "/")
	if trimmed == "" || strings.Contains(trimmed, "://") {
		return trimmed
	}
	return "https://" + trimmed
}
