package config

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	pathconfig "github.com/jesseduffield/lazynpm/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestLoadConfig_appliesPrecedence_whenProductionLoaderReadsTempSources(t *testing.T) {
	tests := []struct {
		name       string
		configure  func(t *testing.T, paths pathconfig.PathSet, options *ConfigLoadOptions)
		wantSource pathconfig.ConfigSource
		wantPath   func(paths pathconfig.PathSet, options ConfigLoadOptions) string
		wantScroll int
	}{
		{
			name: "CLI override wins over project XDG and legacy",
			configure: func(t *testing.T, paths pathconfig.PathSet, options *ConfigLoadOptions) {
				writeConfig(t, options.CLIOverridePath, 11)
				writeConfig(t, options.ProjectConfigPath, 12)
				writeConfig(t, paths.WriteConfigFile.String(), 13)
				writeConfig(t, paths.LegacyMigrationConfigFile.String(), 14)
			},
			wantSource: pathconfig.ConfigSourceCLIOverride,
			wantPath: func(_ pathconfig.PathSet, options ConfigLoadOptions) string {
				return options.CLIOverridePath
			},
			wantScroll: 11,
		},
		{
			name: "project config wins over XDG and legacy",
			configure: func(t *testing.T, paths pathconfig.PathSet, options *ConfigLoadOptions) {
				writeConfig(t, options.ProjectConfigPath, 12)
				writeConfig(t, paths.WriteConfigFile.String(), 13)
				writeConfig(t, paths.LegacyMigrationConfigFile.String(), 14)
			},
			wantSource: pathconfig.ConfigSourceProject,
			wantPath: func(_ pathconfig.PathSet, options ConfigLoadOptions) string {
				return options.ProjectConfigPath
			},
			wantScroll: 12,
		},
		{
			name: "XDG config wins over legacy",
			configure: func(t *testing.T, paths pathconfig.PathSet, _ *ConfigLoadOptions) {
				writeConfig(t, paths.WriteConfigFile.String(), 13)
				writeConfig(t, paths.LegacyMigrationConfigFile.String(), 14)
			},
			wantSource: pathconfig.ConfigSourceXDG,
			wantPath: func(paths pathconfig.PathSet, _ ConfigLoadOptions) string {
				return paths.WriteConfigFile.String()
			},
			wantScroll: 13,
		},
		{
			name: "legacy config is read when no higher source exists",
			configure: func(t *testing.T, paths pathconfig.PathSet, _ *ConfigLoadOptions) {
				writeConfig(t, paths.LegacyMigrationConfigFile.String(), 14)
			},
			wantSource: pathconfig.ConfigSourceLegacyMigration,
			wantPath: func(paths pathconfig.PathSet, _ ConfigLoadOptions) string {
				return paths.LegacyMigrationConfigFile.String()
			},
			wantScroll: 14,
		},
		{
			name:       "defaults apply when no config source exists",
			configure:  func(_ *testing.T, _ pathconfig.PathSet, _ *ConfigLoadOptions) {},
			wantSource: pathconfig.ConfigSourceDefaults,
			wantPath:   func(_ pathconfig.PathSet, _ ConfigLoadOptions) string { return "" },
			wantScroll: 2,
		},
		{
			name: "valid CLI override ignores malformed lower priority XDG source",
			configure: func(t *testing.T, paths pathconfig.PathSet, options *ConfigLoadOptions) {
				writeConfig(t, options.CLIOverridePath, 11)
				assert.NoError(t, os.MkdirAll(paths.WriteConfigFile.String(), 0700))
			},
			wantSource: pathconfig.ConfigSourceCLIOverride,
			wantPath: func(_ pathconfig.PathSet, options ConfigLoadOptions) string {
				return options.CLIOverridePath
			},
			wantScroll: 11,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given: only temporary HOME, XDG, CLI, and project candidates.
			options := newTempConfigLoadOptions(t)
			paths, err := pathconfig.DiscoverPaths(options.PathOptions)
			assert.NoError(t, err)
			test.configure(t, paths, &options)

			// When: the production config loader reads its selected source.
			loaded, err := LoadConfig(options)

			// Then: the selected source populates the real Viper config.
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, test.wantSource, loaded.ReadPath.Source)
			assert.Equal(t, test.wantPath(paths, options), loaded.ReadPath.Path.String())
			assert.Equal(t, test.wantPath(paths, options), loaded.Viper.ConfigFileUsed())
			assert.Equal(t, test.wantScroll, loaded.Viper.GetInt("gui.scrollHeight"))
		})
	}
}

func TestAppConfig_WriteToUserConfig_preservesLegacySettings_whenReloadingFromXDG(t *testing.T) {
	// Given: a legacy-only config under an isolated HOME and XDG root.
	loadOptions := newTempConfigLoadOptions(t)
	paths, err := pathconfig.DiscoverPaths(loadOptions.PathOptions)
	assert.NoError(t, err)
	legacyContent := "gui:\n  scrollHeight: 14\nupdate:\n  days: 5\n"
	assert.NoError(t, os.MkdirAll(filepath.Dir(paths.LegacyMigrationConfigFile.String()), 0700))
	assert.NoError(t, os.WriteFile(paths.LegacyMigrationConfigFile.String(), []byte(legacyContent), 0600))

	// When: startup reads legacy configuration and persists a user preference.
	appConfig, err := NewAppConfig(AppConfigOptions{ConfigLoad: loadOptions})
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, appConfig.WriteToUserConfig("reporting", "on"))
	reloaded, err := LoadConfig(loadOptions)

	// Then: the XDG reload retains legacy values while the legacy input is unchanged.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, pathconfig.ConfigSourceXDG, reloaded.ReadPath.Source)
	assert.Equal(t, 14, reloaded.Viper.GetInt("gui.scrollHeight"))
	assert.Equal(t, int64(5), reloaded.Viper.GetInt64("update.days"))
	assert.Equal(t, "on", reloaded.Viper.GetString("reporting"))
	written, err := os.ReadFile(paths.WriteConfigFile.String())
	assert.NoError(t, err)
	assert.Contains(t, string(written), "reporting: \"on\"")
	legacyAfterWrite, err := os.ReadFile(paths.LegacyMigrationConfigFile.String())
	assert.NoError(t, err)
	assert.Equal(t, legacyContent, string(legacyAfterWrite))
}

func newTempConfigLoadOptions(t *testing.T) ConfigLoadOptions {
	t.Helper()
	home := t.TempDir()
	return ConfigLoadOptions{
		PathOptions: pathconfig.PathOptions{Env: map[string]string{
			"HOME":            home,
			"XDG_CONFIG_HOME": filepath.Join(t.TempDir(), "xdg-config"),
			"XDG_STATE_HOME":  filepath.Join(t.TempDir(), "xdg-state"),
			"XDG_CACHE_HOME":  filepath.Join(t.TempDir(), "xdg-cache"),
		}},
		CLIOverridePath:   filepath.Join(t.TempDir(), "cli.yaml"),
		ProjectConfigPath: filepath.Join(t.TempDir(), ".lazynpm.yaml"),
	}
}

func writeConfig(t *testing.T, path string, scrollHeight int) {
	t.Helper()
	assert.NoError(t, os.MkdirAll(filepath.Dir(path), 0700))
	content := []byte(fmt.Sprintf("gui:\n  scrollHeight: %d\n", scrollHeight))
	assert.NoError(t, os.WriteFile(path, content, 0600))
}
