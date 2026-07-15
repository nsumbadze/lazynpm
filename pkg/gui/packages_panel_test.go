package gui

import (
	"testing"

	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/stretchr/testify/assert"
)

func TestPackageAddMenuIncludesRegistrySearchAndLocalPath(t *testing.T) {
	gui := &Gui{State: &guiState{
		Packages: []*commands.Package{{Path: "/tmp/current-package"}},
	}}

	items := gui.packageAddMenuItems()

	labels := make([]string, len(items))
	for index, item := range items {
		labels[index] = item.displayStrings[0]
	}
	assert.Equal(t, []string{
		"dependencies",
		"devDependencies",
		"optionalDependencies",
		"local package path",
	}, labels)
}
