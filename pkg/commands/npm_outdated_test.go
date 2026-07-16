package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetAvailableUpdatesAcceptsNpmOutdatedExitStatus(t *testing.T) {
	osCommand := NewDummyOSCommand()
	var executable string
	var args []string
	osCommand.SetCommand(func(name string, commandArgs ...string) *exec.Cmd {
		executable = name
		args = append([]string(nil), commandArgs...)
		return exec.Command("sh", "-c", `printf '%s' '{"react":{"current":"18.2.0","wanted":"18.3.1","latest":"19.1.0"}}'; exit 1`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)
	projectPath := t.TempDir()
	var commandDir string
	osCommand.SetBeforeExecuteCmd(func(cmd *exec.Cmd) {
		commandDir = cmd.Dir
	})

	updates, err := manager.GetAvailableUpdates(projectPath)

	if assert.NoError(t, err) {
		assert.Equal(t, "19.1.0", updates["react"].Latest)
	}
	assert.Equal(t, "npm", executable)
	assert.Equal(t, []string{"outdated", "--json"}, args)
	assert.Equal(t, projectPath, commandDir)
}

func TestParseAvailableUpdatesHandlesEmptyAndInvalidOutput(t *testing.T) {
	updates, err := parseAvailableUpdates("  \n")
	assert.NoError(t, err)
	assert.Empty(t, updates)

	_, err = parseAvailableUpdates("not-json")
	assert.EqualError(t, err, "parse outdated results: invalid character 'o' in literal null (expecting 'u')")
}

func TestGetAvailableUpdatesUsesPnpmJSONOutput(t *testing.T) {
	osCommand := NewDummyOSCommand()
	var executable string
	var args []string
	osCommand.SetCommand(func(name string, commandArgs ...string) *exec.Cmd {
		executable = name
		args = append([]string(nil), commandArgs...)
		return exec.Command("sh", "-c", `printf '%s' '{"react":{"current":"18.2.0","wanted":"18.3.1","latest":"19.1.0"}}'; exit 1`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "pnpm-lock.yaml"), []byte("lockfileVersion: 9"), 0600))

	updates, err := manager.GetAvailableUpdates(projectPath)

	if assert.NoError(t, err) {
		assert.Equal(t, "19.1.0", updates["react"].Latest)
	}
	assert.Equal(t, "pnpm", executable)
	assert.Equal(t, []string{"outdated", "--format=json"}, args)
}

func TestGetAvailableUpdatesSkipsUnsupportedYarnOutdatedOutput(t *testing.T) {
	osCommand := NewDummyOSCommand()
	osCommand.SetCommand(func(_ string, _ ...string) *exec.Cmd {
		t.Fatal("Yarn update hints must not invoke an npm-only command")
		return nil
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)
	projectPath := t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(projectPath, "yarn.lock"), []byte(""), 0600))

	updates, err := manager.GetAvailableUpdates(projectPath)

	assert.NoError(t, err)
	assert.Empty(t, updates)
}

func TestApplyAvailableUpdatesClearsStaleVersions(t *testing.T) {
	dependencies := []*Dependency{
		{Name: "react", WantedVersion: "stale", LatestVersion: "stale"},
		{Name: "zod", WantedVersion: "stale", LatestVersion: "stale"},
	}

	ApplyAvailableUpdates(dependencies, map[string]DependencyUpdate{
		"react": {Wanted: "18.3.1", Latest: "19.1.0"},
	})

	assert.Equal(t, "18.3.1", dependencies[0].WantedVersion)
	assert.Equal(t, "19.1.0", dependencies[0].LatestVersion)
	assert.Empty(t, dependencies[1].WantedVersion)
	assert.Empty(t, dependencies[1].LatestVersion)
}
