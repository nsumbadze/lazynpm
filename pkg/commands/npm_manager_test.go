package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/stretchr/testify/assert"
)

func TestDetectManagerUsesOverridePrecedence(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "yarn.lock"), []byte(""), 0600))
	appConfig := NewDummyAppConfig()
	appConfig.PackageManagerOverride = "npm"
	appConfig.UserConfig.Set("packageManager", "pnpm")
	t.Setenv("NODE_PKG_MANAGER", "yarn")
	manager := NewDummyNpmManager()
	manager.Config = appConfig

	result := manager.DetectManager(projectPath)
	assert.Equal(t, pm.ManagerIDNPM, result.ID)
	assert.Equal(t, pm.DetectionSourceCLIOverride, result.Source)

	appConfig.PackageManagerOverride = ""
	result = manager.DetectManager(projectPath)
	assert.Equal(t, pm.ManagerIDYarn, result.ID)
	assert.Equal(t, pm.DetectionSourceEnvOverride, result.Source)

	t.Setenv("NODE_PKG_MANAGER", "")
	result = manager.DetectManager(projectPath)
	assert.Equal(t, pm.ManagerIDPNPM, result.ID)
	assert.Equal(t, pm.DetectionSourceConfigOverride, result.Source)

	appConfig.UserConfig.Set("packageManager", "")
	result = manager.DetectManager(projectPath)
	assert.Equal(t, pm.ManagerIDYarn, result.ID)
	assert.Equal(t, pm.DetectionSourceLockfile, result.Source)
}

func TestManagerForProjectRejectsUnsupportedBunProject(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "bun.lock"), []byte(""), 0600))
	manager := NewDummyNpmManager()

	selected, err := manager.ManagerForProject(projectPath)

	assert.Nil(t, selected)
	assert.EqualError(t, err, "package manager bun is detected but execution support is not implemented yet")
}
