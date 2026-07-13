package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPathSet_SelectConfigReadPath_appliesConfiguredPrecedence(t *testing.T) {
	tests := []struct {
		name       string
		configure  func(t *testing.T, paths PathSet, options *ConfigReadOptions)
		wantSource ConfigSource
		wantPath   func(paths PathSet, options ConfigReadOptions) string
	}{
		{
			name: "CLI override wins over project XDG and legacy configs",
			configure: func(t *testing.T, paths PathSet, options *ConfigReadOptions) {
				writeFile(t, options.CLIOverridePath)
				writeFile(t, options.ProjectConfigPath)
				writeFile(t, paths.WriteConfigFile.String())
				writeFile(t, paths.LegacyMigrationConfigFile.String())
			},
			wantSource: ConfigSourceCLIOverride,
			wantPath: func(_ PathSet, options ConfigReadOptions) string {
				return options.CLIOverridePath
			},
		},
		{
			name: "project config wins over XDG and legacy configs",
			configure: func(t *testing.T, paths PathSet, options *ConfigReadOptions) {
				writeFile(t, options.ProjectConfigPath)
				writeFile(t, paths.WriteConfigFile.String())
				writeFile(t, paths.LegacyMigrationConfigFile.String())
			},
			wantSource: ConfigSourceProject,
			wantPath: func(_ PathSet, options ConfigReadOptions) string {
				return options.ProjectConfigPath
			},
		},
		{
			name: "XDG config wins over legacy config",
			configure: func(t *testing.T, paths PathSet, _ *ConfigReadOptions) {
				writeFile(t, paths.WriteConfigFile.String())
				writeFile(t, paths.LegacyMigrationConfigFile.String())
			},
			wantSource: ConfigSourceXDG,
			wantPath: func(paths PathSet, _ ConfigReadOptions) string {
				return paths.WriteConfigFile.String()
			},
		},
		{
			name: "legacy config wins when it is the only config",
			configure: func(t *testing.T, paths PathSet, _ *ConfigReadOptions) {
				writeFile(t, paths.LegacyMigrationConfigFile.String())
			},
			wantSource: ConfigSourceLegacyMigration,
			wantPath: func(paths PathSet, _ ConfigReadOptions) string {
				return paths.LegacyMigrationConfigFile.String()
			},
		},
		{
			name:       "defaults win when no config exists",
			configure:  func(_ *testing.T, _ PathSet, _ *ConfigReadOptions) {},
			wantSource: ConfigSourceDefaults,
			wantPath:   func(_ PathSet, _ ConfigReadOptions) string { return "" },
		},
		{
			name: "valid CLI override ignores malformed lower priority XDG config",
			configure: func(t *testing.T, paths PathSet, options *ConfigReadOptions) {
				writeFile(t, options.CLIOverridePath)
				assert.NoError(t, os.MkdirAll(paths.WriteConfigFile.String(), 0700))
			},
			wantSource: ConfigSourceCLIOverride,
			wantPath: func(_ PathSet, options ConfigReadOptions) string {
				return options.CLIOverridePath
			},
		},
		{
			name: "valid project config ignores missing lower priority user configs",
			configure: func(t *testing.T, _ PathSet, options *ConfigReadOptions) {
				writeFile(t, options.ProjectConfigPath)
			},
			wantSource: ConfigSourceProject,
			wantPath: func(_ PathSet, options ConfigReadOptions) string {
				return options.ProjectConfigPath
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Given: an isolated source set with explicitly configured candidate paths.
			paths := mustDiscoverTempPaths(t)
			options := ConfigReadOptions{
				CLIOverridePath:   filepath.Join(t.TempDir(), "cli.yaml"),
				ProjectConfigPath: filepath.Join(t.TempDir(), "project.yaml"),
			}
			test.configure(t, paths, &options)

			// When: the selector chooses the first usable candidate.
			got, err := paths.SelectConfigReadPath(options)

			// Then: the configured source wins without consulting lower-priority candidates.
			assert.NoError(t, err)
			assert.Equal(t, test.wantSource, got.Source)
			assert.Equal(t, test.wantPath(paths, options), got.Path.String())
		})
	}
}
