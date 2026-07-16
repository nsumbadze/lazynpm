package presentation

import (
	"strings"
	"testing"

	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestDependencyRowsKeepInstalledVersionVisible(t *testing.T) {
	dependencies := []*commands.Dependency{
		{
			Name:       "react-native-clock-sync",
			Constraint: "https://github.com/example/react-native-clock-sync.git#main",
			Kind:       "prod",
			PackageConfig: &commands.PackageConfig{
				Version: "1.2.3",
			},
		},
		{
			Name:       "react-native-confirmation-code-field",
			Constraint: "^7.3.1",
			Kind:       "prod",
			PackageConfig: &commands.PackageConfig{
				Version: "7.3.1",
			},
		},
	}

	displayStrings := GetDependencyListDisplayStrings(dependencies, commands.CommandViewMap{}, 52)
	renderedLines := strings.Split(utils.Decolorise(utils.RenderDisplayStrings(displayStrings)), "\n")

	if assert.Len(t, renderedLines, 2) {
		assert.LessOrEqual(t, len(renderedLines[0]), 52)
		assert.LessOrEqual(t, len(renderedLines[1]), 52)
		assert.Contains(t, renderedLines[0], "1.2.3")
		assert.Contains(t, renderedLines[1], "7.3.1")
	}
}

func TestDependencyRowsTruncateLongLinkedPaths(t *testing.T) {
	dependency := &commands.Dependency{
		Name:       "workspace-package",
		Constraint: "workspace:*",
		LinkPath:   "/a/very/long/path/to/a/linked/workspace/package",
		Kind:       "dev",
	}

	displayStrings := GetDependencyListDisplayStrings([]*commands.Dependency{dependency}, commands.CommandViewMap{}, 45)
	rendered := utils.Decolorise(utils.RenderDisplayStrings(displayStrings))

	assert.LessOrEqual(t, len(rendered), 45)
	assert.Contains(t, rendered, "linked:")
}

func TestDependencyRowsShowLatestAvailableVersion(t *testing.T) {
	dependency := &commands.Dependency{
		Name:          "react",
		Constraint:    "^18.2.0",
		Kind:          "prod",
		LatestVersion: "19.1.0",
		PackageConfig: &commands.PackageConfig{Version: "18.2.0"},
	}

	displayStrings := GetDependencyListDisplayStrings([]*commands.Dependency{dependency}, commands.CommandViewMap{}, 52)
	rendered := utils.Decolorise(utils.RenderDisplayStrings(displayStrings))

	assert.LessOrEqual(t, len(rendered), 52)
	assert.Contains(t, rendered, "18.2.0")
	assert.Contains(t, rendered, "→ 19.1.0")
}
