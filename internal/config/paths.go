package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const userOnlyDirPerm os.FileMode = 0700

var (
	ErrHomeDirRequired          = errors.New("config: home directory required")
	ErrConfigPathNotRegularFile = errors.New("config: config path is not a regular file")
)

type FilePath struct {
	value string
}

func (p FilePath) String() string {
	return p.value
}

type DirPath struct {
	value string
}

func (p DirPath) String() string {
	return p.value
}

type ConfigSource string

const (
	ConfigSourceCLIOverride     ConfigSource = "cli-override"
	ConfigSourceProject         ConfigSource = "project"
	ConfigSourceXDG             ConfigSource = "xdg"
	ConfigSourceLegacyMigration ConfigSource = "legacy-migration"
	ConfigSourceDefaults        ConfigSource = "defaults"
	ConfigSourceNone            ConfigSource = ConfigSourceDefaults
)

type PathOptions struct {
	Env map[string]string
}

type PathSet struct {
	WriteConfigFile           FilePath
	StateDir                  DirPath
	CacheDir                  DirPath
	LegacyMigrationConfigFile FilePath
}

type ConfigReadPath struct {
	Source ConfigSource
	Path   FilePath
}

type ConfigReadOptions struct {
	CLIOverridePath   string
	ProjectConfigPath string
}

func DiscoverPaths(options PathOptions) (PathSet, error) {
	home, err := options.homeDir()
	if err != nil {
		return PathSet{}, err
	}

	configRoot := options.xdgRoot("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	stateRoot := options.xdgRoot("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	cacheRoot := options.xdgRoot("XDG_CACHE_HOME", filepath.Join(home, ".cache"))

	return PathSet{
		WriteConfigFile:           newFilePath(filepath.Join(configRoot, "lazynpm", "config.yaml")),
		StateDir:                  newDirPath(filepath.Join(stateRoot, "lazynpm")),
		CacheDir:                  newDirPath(filepath.Join(cacheRoot, "lazynpm")),
		LegacyMigrationConfigFile: newFilePath(filepath.Join(home, ".config", "jesseduffield", "lazynpm", "config.yml")),
	}, nil
}

func (p PathSet) SelectConfigReadPath(options ConfigReadOptions) (ConfigReadPath, error) {
	candidates := []ConfigReadPath{
		{Source: ConfigSourceCLIOverride, Path: newFilePath(options.CLIOverridePath)},
		{Source: ConfigSourceProject, Path: newFilePath(options.ProjectConfigPath)},
	}
	for _, candidate := range candidates {
		if candidate.Path.String() == "" {
			continue
		}
		exists, err := fileExists(candidate.Path)
		if err != nil {
			return ConfigReadPath{}, err
		}
		if exists {
			return candidate, nil
		}
	}

	return p.selectUserConfigReadPath()
}

func (p PathSet) selectUserConfigReadPath() (ConfigReadPath, error) {
	if exists, err := fileExists(p.WriteConfigFile); err != nil {
		return ConfigReadPath{}, err
	} else if exists {
		return ConfigReadPath{Source: ConfigSourceXDG, Path: p.WriteConfigFile}, nil
	}

	if exists, err := fileExists(p.LegacyMigrationConfigFile); err != nil {
		return ConfigReadPath{}, err
	} else if exists {
		return ConfigReadPath{Source: ConfigSourceLegacyMigration, Path: p.LegacyMigrationConfigFile}, nil
	}

	return ConfigReadPath{Source: ConfigSourceDefaults}, nil
}

func (p PathSet) EnsureDirectories() error {
	dirs := []DirPath{
		newDirPath(filepath.Dir(p.WriteConfigFile.String())),
		p.StateDir,
		p.CacheDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir.String(), userOnlyDirPerm); err != nil {
			return fmt.Errorf("create config directory %s: %w", dir.String(), err)
		}
	}
	return nil
}

func (options PathOptions) homeDir() (string, error) {
	if value, ok := options.lookupEnv("HOME"); ok && value != "" {
		return value, nil
	}
	if options.Env != nil {
		return "", ErrHomeDirRequired
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("discover home directory: %w", err)
	}
	if home == "" {
		return "", ErrHomeDirRequired
	}
	return home, nil
}

func (options PathOptions) xdgRoot(name string, fallback string) string {
	if value, ok := options.lookupEnv(name); ok && value != "" {
		return value
	}
	return fallback
}

func (options PathOptions) lookupEnv(name string) (string, bool) {
	if options.Env != nil {
		value, ok := options.Env[name]
		return value, ok
	}
	return os.LookupEnv(name)
}

func fileExists(path FilePath) (bool, error) {
	info, err := os.Stat(path.String())
	if err == nil {
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("%w: %s", ErrConfigPathNotRegularFile, path.String())
		}
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, fmt.Errorf("inspect config file %s: %w", path.String(), err)
}

func newFilePath(value string) FilePath {
	return FilePath{value: value}
}

func newDirPath(value string) DirPath {
	return DirPath{value: value}
}
