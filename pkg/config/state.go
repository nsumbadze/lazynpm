package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	yaml "gopkg.in/yaml.v2"
)

// WriteToUserConfig adds a key/value pair to the XDG user config.
func (c *AppConfig) WriteToUserConfig(key string, value interface{}) error {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.MergeConfigMap(c.UserConfig.AllSettings()); err != nil {
		return fmt.Errorf("copy effective config for writing: %w", err)
	}

	if err := c.paths.EnsureDirectories(); err != nil {
		return err
	}
	v.SetConfigFile(c.paths.WriteConfigFile.String())
	v.Set(key, value)
	if err := v.WriteConfig(); err != nil {
		return fmt.Errorf("write XDG config: %w", err)
	}
	return nil
}

// SaveAppState marshalls the AppState struct and writes it to the XDG state directory.
func (c *AppConfig) SaveAppState() error {
	marshalledAppState, err := yaml.Marshal(c.AppState)
	if err != nil {
		return fmt.Errorf("marshal app state: %w", err)
	}
	if err := c.paths.EnsureDirectories(); err != nil {
		return err
	}
	if err := os.WriteFile(c.appStatePath(), marshalledAppState, 0644); err != nil {
		return fmt.Errorf("write app state: %w", err)
	}
	return nil
}

// LoadAppState loads recorded AppState from the XDG state directory.
func (c *AppConfig) LoadAppState() error {
	appStateBytes, err := os.ReadFile(c.appStatePath())
	if os.IsNotExist(err) {
		return yaml.Unmarshal(getDefaultAppState(), c.AppState)
	}
	if err != nil {
		return fmt.Errorf("read app state: %w", err)
	}
	if len(appStateBytes) == 0 {
		return yaml.Unmarshal(getDefaultAppState(), c.AppState)
	}
	if err := yaml.Unmarshal(appStateBytes, c.AppState); err != nil {
		return fmt.Errorf("unmarshal app state: %w", err)
	}
	return nil
}

func (c *AppConfig) appStatePath() string {
	return filepath.Join(c.paths.StateDir.String(), "state.yml")
}

// AppState stores data between runs of the app like when the last update check was performed.
type AppState struct {
	LastUpdateCheck int64
	RecentPackages  []string
}

func getDefaultAppState() []byte {
	return []byte(`
    lastUpdateCheck: 0
    recentPackages: []
  `)
}
