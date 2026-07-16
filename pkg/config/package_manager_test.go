package config

import (
	"bytes"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestDefaultConfigLeavesPackageManagerOnAutoDetection(t *testing.T) {
	userConfig := viper.New()
	userConfig.SetConfigType("yaml")

	err := userConfig.ReadConfig(bytes.NewReader(GetDefaultConfig()))

	assert.NoError(t, err)
	assert.Empty(t, userConfig.GetString("packageManager"))
}

func TestNewAppConfigPreservesPackageManagerCLIOverride(t *testing.T) {
	appConfig, err := NewAppConfig(AppConfigOptions{
		Name:                   "lazynpm",
		PackageManagerOverride: "pnpm",
		ConfigLoad:             newTempConfigLoadOptions(t),
	})

	assert.NoError(t, err)
	assert.Equal(t, "pnpm", appConfig.GetPackageManagerOverride())
}
