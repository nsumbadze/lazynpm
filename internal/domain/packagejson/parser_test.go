package packagejson

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnmarshalPackageConfig_parsesMetadataWhenPackageJSONContainsNPMFields(t *testing.T) {
	// Given
	r := strings.NewReader(`{
		"name": "@scope/pkg",
		"version": "1.2.3",
		"license": "MIT",
		"description": "Example package",
		"homepage": "https://example.com/pkg",
		"main": "dist/index.js",
		"private": true,
		"deprecated": true,
		"engines": {"node": ">=18", "npm": ">=9"},
		"repository": {"type": "git", "url": "https://example.com/repo.git"},
		"author": {"name": "Example Author", "email": "author@example.com", "url": "https://example.com"},
		"bugs": {"url": "https://example.com/issues"},
		"contributors": ["One <one@example.com>", {"name": "Two", "email": "two@example.com"}],
		"files": ["dist"],
		"keywords": ["cli", "npm"],
		"os": ["linux"],
		"cpu": ["x64"],
		"bundledDependencies": ["bundled-lib"],
		"scripts": {"build": "go build ./..."},
		"directories": {"lib": "lib"},
		"dependencies": {"alpha": "^1.0.0", "zeta": "2.0.0"},
		"devDependencies": {"beta": "^3.0.0"},
		"peerDependencies": {"peer-lib": ">=4"},
		"optionalDependencies": {"opt-lib": "~5"}
	}`)

	// When
	config, err := UnmarshalPackageConfig(r, nil)

	// Then
	if !assert.NoError(t, err) || !assert.NotNil(t, config) {
		return
	}
	assert.Equal(t, "@scope/pkg", config.Name)
	assert.Equal(t, "1.2.3", config.Version)
	assert.Equal(t, "MIT", config.License)
	assert.Equal(t, "Example package", config.Description)
	assert.Equal(t, "https://example.com/pkg", config.Homepage)
	assert.Equal(t, "dist/index.js", config.Main)
	assert.True(t, config.Private)
	assert.True(t, config.Deprecated)
	assert.Equal(t, ">=18", config.Engines.Node)
	assert.Equal(t, ">=9", config.Engines.Npm)
	assert.Equal(t, Repository{Type: "git", Url: "https://example.com/repo.git"}, config.Repository)
	assert.Equal(t, Author{Name: "Example Author", Email: "author@example.com", Url: "https://example.com"}, config.Author)
	assert.Equal(t, "https://example.com/issues", config.Bugs.Url)
	assert.Equal(t, []Author{{SingleLine: "One <one@example.com>"}, {Name: "Two", Email: "two@example.com"}}, config.Contributors)
	assert.Equal(t, []string{"dist"}, config.Files)
	assert.Equal(t, []string{"cli", "npm"}, config.Keywords)
	assert.Equal(t, []string{"linux"}, config.Os)
	assert.Equal(t, []string{"x64"}, config.Cpu)
	assert.Equal(t, []string{"bundled-lib"}, config.BundledDependencies)
	assert.Equal(t, map[string]string{"build": "go build ./..."}, config.Scripts)
	assert.Equal(t, map[string]string{"lib": "lib"}, config.Directories)
	assert.Equal(t, map[string]string{"alpha": "^1.0.0", "zeta": "2.0.0"}, config.Dependencies)
	assert.Equal(t, map[string]string{"beta": "^3.0.0"}, config.DevDependencies)
	assert.Equal(t, map[string]string{"peer-lib": ">=4"}, config.PeerDependencies)
	assert.Equal(t, map[string]string{"opt-lib": "~5"}, config.OptionalDependencies)
}

func TestUnmarshalPackageConfig_leavesScriptsNilWhenScriptsMissing(t *testing.T) {
	// Given
	r := strings.NewReader(`{"name":"pkg"}`)

	// When
	config, err := UnmarshalPackageConfig(r, nil)

	// Then
	if !assert.NoError(t, err) || !assert.NotNil(t, config) {
		return
	}
	assert.Nil(t, config.Scripts)
}

func TestUnmarshalPackageConfig_ignoresNonStringScriptsWhenScriptsContainMixedValues(t *testing.T) {
	// Given
	r := strings.NewReader(`{"scripts":{"build":"go build ./...","bad":false,"alsoBad":{"cmd":"test"}}}`)

	// When
	config, err := UnmarshalPackageConfig(r, nil)

	// Then
	if !assert.NoError(t, err) || !assert.NotNil(t, config) {
		return
	}
	assert.Equal(t, map[string]string{"build": "go build ./..."}, config.Scripts)
}

func TestUnmarshalPackageConfig_returnsErrorWhenJSONIsInvalid(t *testing.T) {
	// Given
	r := strings.NewReader(`{"name":"broken","scripts":{"test":"go test"`)

	// When
	config, err := UnmarshalPackageConfig(r, nil)

	// Then
	assert.Error(t, err)
	assert.Nil(t, config)
}

func TestUnmarshalPackageConfig_returnsErrorWhenJSONHasTrailingJunk(t *testing.T) {
	// Given
	r := strings.NewReader(`{"name":"ok"} trailing-junk`)

	// When
	config, err := UnmarshalPackageConfig(r, nil)

	// Then
	assert.Error(t, err)
	assert.Nil(t, config)
}

func TestUnmarshalPackageConfig_reusesPreviousConfigWhenContentHashMatches(t *testing.T) {
	// Given
	previous, err := UnmarshalPackageConfig(strings.NewReader(`{"name":"pkg"}`), nil)
	if !assert.NoError(t, err) || !assert.NotNil(t, previous) {
		return
	}

	// When
	config, err := UnmarshalPackageConfig(strings.NewReader(`{"name":"pkg"}`), previous)

	// Then
	assert.NoError(t, err)
	assert.Same(t, previous, config)
}
