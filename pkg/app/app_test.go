package app

import (
	"fmt"
	"testing"

	"github.com/jesseduffield/lazynpm/pkg/gui"
	"github.com/stretchr/testify/assert"
)

func TestKnownErrorFormatsMissingNpmPackage(t *testing.T) {
	app := &App{}

	message, known := app.KnownError(fmt.Errorf("initialize application: %w", gui.ErrNotInNpmPackage))

	assert.True(t, known)
	assert.Equal(t, "lazynpm must be opened inside an npm package (a directory containing package.json), or pass one with --path", message)
}

func TestKnownErrorLeavesUnexpectedErrorsUnhandled(t *testing.T) {
	app := &App{}

	message, known := app.KnownError(fmt.Errorf("unexpected failure"))

	assert.False(t, known)
	assert.Empty(t, message)
}
