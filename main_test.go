package main

import (
	"testing"

	"github.com/integrii/flaggy"
	"github.com/stretchr/testify/assert"
)

func TestPackageManagerCLIFlagParsesOverride(t *testing.T) {
	parser := flaggy.NewParser("lazynpm")
	packageManager := ""
	registerPackageManagerFlag(parser, &packageManager)

	err := parser.ParseArgs([]string{"--package-manager", "yarn"})

	assert.NoError(t, err)
	assert.Equal(t, "yarn", packageManager)
}
