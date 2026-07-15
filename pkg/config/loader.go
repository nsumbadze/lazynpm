package config

import (
	"bytes"
	"fmt"

	pathconfig "github.com/jesseduffield/lazynpm/internal/config"
	"github.com/spf13/viper"
)

const projectConfigFileName = ".lazynpm.yaml"

type ConfigLoadOptions struct {
	PathOptions       pathconfig.PathOptions
	CLIOverridePath   string
	ProjectConfigPath string
}

type LoadedConfig struct {
	Viper    *viper.Viper
	ReadPath pathconfig.ConfigReadPath
	Paths    pathconfig.PathSet
}

func DefaultConfigLoadOptions(cliOverridePath string) ConfigLoadOptions {
	return ConfigLoadOptions{
		CLIOverridePath:   cliOverridePath,
		ProjectConfigPath: projectConfigFileName,
	}
}

func LoadConfig(options ConfigLoadOptions) (LoadedConfig, error) {
	paths, err := pathconfig.DiscoverPaths(options.PathOptions)
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("discover config paths: %w", err)
	}

	readPath, err := paths.SelectConfigReadPath(pathconfig.ConfigReadOptions{
		CLIOverridePath:   options.CLIOverridePath,
		ProjectConfigPath: options.ProjectConfigPath,
	})
	if err != nil {
		return LoadedConfig{}, fmt.Errorf("select config source: %w", err)
	}

	v := viper.New()
	v.SetConfigType("yaml")
	if err := LoadDefaults(v, GetDefaultConfig()); err != nil {
		return LoadedConfig{}, fmt.Errorf("load default config: %w", err)
	}
	if err := LoadDefaults(v, GetPlatformDefaultConfig()); err != nil {
		return LoadedConfig{}, fmt.Errorf("load platform default config: %w", err)
	}
	if readPath.Source != pathconfig.ConfigSourceDefaults {
		v.SetConfigFile(readPath.Path.String())
		if err := v.MergeInConfig(); err != nil {
			return LoadedConfig{}, fmt.Errorf("load %s config %s: %w", readPath.Source, readPath.Path.String(), err)
		}
	}

	return LoadedConfig{Viper: v, ReadPath: readPath, Paths: paths}, nil
}

func LoadDefaults(v *viper.Viper, defaults []byte) error {
	return v.MergeConfig(bytes.NewBuffer(defaults))
}
