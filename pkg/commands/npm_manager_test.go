package commands

import (
	"os"
	"os/exec"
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

func TestConfigureProjectSelectsPnpmAndCachesGlobalRoot(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "pnpm-lock.yaml"), []byte("lockfileVersion: 9"), 0600))
	osCommand := NewDummyOSCommand()
	calls := 0
	var executable string
	var args []string
	osCommand.SetCommand(func(name string, commandArgs ...string) *exec.Cmd {
		calls++
		executable = name
		args = append([]string(nil), commandArgs...)
		return exec.Command("sh", "-c", `printf '%s' '/global/pnpm'`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)

	err := manager.ConfigureProject(projectPath)

	assert.NoError(t, err)
	assert.Equal(t, pm.ManagerIDPNPM, manager.Manager.ID())
	assert.Equal(t, pm.ManagerIDPNPM, manager.Detection.ID)
	assert.Equal(t, projectPath, manager.ManagerPath)
	assert.Equal(t, "/global/pnpm", manager.NpmRoot)
	assert.Equal(t, "pnpm", executable)
	assert.Equal(t, []string{"root", "-g"}, args)

	assert.NoError(t, manager.ConfigureProject(projectPath))
	assert.Equal(t, 1, calls)
}

func TestConfigureProjectDoesNotRequestGlobalRootForYarn(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "yarn.lock"), []byte(""), 0600))
	osCommand := NewDummyOSCommand()
	osCommand.SetCommand(func(_ string, _ ...string) *exec.Cmd {
		t.Fatal("Yarn configuration must not run a global-root command")
		return nil
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)

	err := manager.ConfigureProject(projectPath)

	assert.NoError(t, err)
	assert.Equal(t, pm.ManagerIDYarn, manager.Manager.ID())
	assert.Empty(t, manager.NpmRoot)
}

func TestConfigureProjectKeepsPackageOperationsAvailableWhenGlobalRootFails(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "package-lock.json"), []byte("{}"), 0600))
	osCommand := NewDummyOSCommand()
	osCommand.SetCommand(func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", `printf '%s' 'root unavailable' >&2; exit 1`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)

	err := manager.ConfigureProject(projectPath)

	assert.NoError(t, err)
	assert.Equal(t, pm.ManagerIDNPM, manager.Manager.ID())
	assert.Empty(t, manager.NpmRoot)
}

func TestManagerForProjectRejectsUnsupportedBunProject(t *testing.T) {
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "bun.lock"), []byte(""), 0600))
	manager := NewDummyNpmManager()

	selected, err := manager.ManagerForProject(projectPath)

	assert.Nil(t, selected)
	assert.EqualError(t, err, "package manager bun is detected but execution support is not implemented yet")
}
