package config

import (
	"os"
	"path/filepath"

	pathconfig "github.com/jesseduffield/lazynpm/internal/config"
	"github.com/spf13/viper"
)

// AppConfig contains the base configuration fields required for lazynpm.
type AppConfig struct {
	Debug                  bool   `long:"debug" env:"DEBUG" default:"false"`
	Version                string `long:"version" env:"VERSION" default:"unversioned"`
	Commit                 string `long:"commit" env:"COMMIT"`
	BuildDate              string `long:"build-date" env:"BUILD_DATE"`
	Name                   string `long:"name" env:"NAME" default:"lazynpm"`
	BuildSource            string `long:"build-source" env:"BUILD_SOURCE" default:""`
	PackageManagerOverride string
	UserConfig             *viper.Viper
	UserConfigDir          string
	AppState               *AppState
	paths                  pathconfig.PathSet
}

type AppConfigOptions struct {
	Name                   string
	Version                string
	Commit                 string
	BuildDate              string
	BuildSource            string
	DebuggingFlag          bool
	PackageManagerOverride string
	ConfigLoad             ConfigLoadOptions
}

// AppConfigurer interface allows individual app config structs to inherit Fields
// from AppConfig and still be used by lazynpm.
type AppConfigurer interface {
	GetDebug() bool
	GetVersion() string
	GetCommit() string
	GetBuildDate() string
	GetName() string
	GetBuildSource() string
	GetPackageManagerOverride() string
	GetUserConfig() *viper.Viper
	GetUserConfigDir() string
	GetAppState() *AppState
	WriteToUserConfig(string, interface{}) error
	SaveAppState() error
	LoadAppState() error
}

// NewAppConfig makes a new app config.
func NewAppConfig(options AppConfigOptions) (*AppConfig, error) {
	loadedConfig, err := LoadConfig(options.ConfigLoad)
	if err != nil {
		return nil, err
	}

	name := options.Name
	if name == "" {
		name = "lazynpm"
	}
	debuggingFlag := options.DebuggingFlag
	if os.Getenv("DEBUG") == "TRUE" {
		debuggingFlag = true
	}

	appConfig := &AppConfig{
		Name:                   name,
		Version:                options.Version,
		Commit:                 options.Commit,
		BuildDate:              options.BuildDate,
		Debug:                  debuggingFlag,
		BuildSource:            options.BuildSource,
		PackageManagerOverride: options.PackageManagerOverride,
		UserConfig:             loadedConfig.Viper,
		UserConfigDir:          filepath.Dir(loadedConfig.Paths.WriteConfigFile.String()),
		AppState:               &AppState{},
		paths:                  loadedConfig.Paths,
	}

	if err := appConfig.LoadAppState(); err != nil {
		return nil, err
	}

	return appConfig, nil
}

// GetDebug returns debug flag
func (c *AppConfig) GetDebug() bool {
	return c.Debug
}

// GetVersion returns debug flag
func (c *AppConfig) GetVersion() string {
	return c.Version
}

// GetCommit returns debug flag
func (c *AppConfig) GetCommit() string {
	return c.Commit
}

// GetBuildDate returns debug flag
func (c *AppConfig) GetBuildDate() string {
	return c.BuildDate
}

// GetName returns debug flag
func (c *AppConfig) GetName() string {
	return c.Name
}

// GetBuildSource returns the source of the build. For builds from goreleaser
// this will be binaryBuild
func (c *AppConfig) GetBuildSource() string {
	return c.BuildSource
}

func (c *AppConfig) GetPackageManagerOverride() string {
	return c.PackageManagerOverride
}

// GetUserConfig returns the user config
func (c *AppConfig) GetUserConfig() *viper.Viper {
	return c.UserConfig
}

// GetAppState returns the app state
func (c *AppConfig) GetAppState() *AppState {
	return c.AppState
}

func (c *AppConfig) GetUserConfigDir() string {
	return c.UserConfigDir
}

// GetDefaultConfig returns the application default configuration
func GetDefaultConfig() []byte {
	return []byte(
		`packageManager: '' # npm, pnpm, or yarn; empty means auto-detect
gui:
  ## stuff relating to the UI
  scrollHeight: 2
  mouseEvents: true
  sidePanelWidth: 0.3333
  theme:
    lightTheme: false
    activeBorderColor:
      - green
      - bold
    inactiveBorderColor:
      - white
    optionsTextColor:
      - blue
    selectedLineBgColor:
      - blue
    selectedLineFgColor:
      - white
      - bold
update:
  method: prompt # can be: prompt | background | never
  days: 14 # how often a update is checked for
reporting: 'undetermined' # one of: 'on' | 'off' | 'undetermined'
splashUpdatesIndex: 0
confirmOnQuit: false
keybinding:
  universal:
    quit: 'q'
    quit-alt1: '<c-c>'
    return: '<esc>'
    quitWithoutChangingDirectory: 'Q'
    togglePanel: '<tab>'
    prevPanel: '<backtab>'
    prevItem: '<up>'
    nextItem: '<down>'
    prevItem-alt: 'k'
    nextItem-alt: 'j'
    prevPage: ','
    nextPage: '.'
    gotoTop: '<'
    gotoBottom: '>'
    prevBlock: '<left>'
    nextBlock: '<right>'
    prevBlock-alt: 'h'
    nextBlock-alt: 'l'
    nextMatch: 'n'
    prevMatch: 'N'
    startSearch: '/'
    optionMenu: 'x'
    optionMenu-alt1: '?'
    select: '<space>'
    goInto: '<enter>'
    remove: 'd'
    new: 'n'
    edit: 'e'
    openFile: 'o'
    scrollUpMain: '<pgup>'
    scrollDownMain: '<pgdown>'
    scrollUpMain-alt1: 'K'
    scrollDownMain-alt1: 'J'
    scrollUpMain-alt2: '<c-u>'
    scrollDownMain-alt2: '<c-d>'
    executeCustomCommand: ':'
    refresh: 'R'
    nextTab: ']'
    prevTab: '['
    nextScreenMode: '+'
    prevScreenMode: '_'
    kill: 'z'
    redo: '<c-z>'
    install: 'i'
    update: 'u'
    cleanInstall: 'I'
  status:
    checkForUpdate: 'u'
  main:
    toggleDragSelect: 'v'
    toggleDragSelect-alt: 'V'
  packages:
    link: 'l'
    globalLink: 'L'
    build: 'b'
    pack: 'p'
    publish: 'P'
  dependencies:
    changeType: 't'
`)
}
