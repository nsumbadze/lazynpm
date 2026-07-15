package commands

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchPackagesUsesStructuredNpmArguments(t *testing.T) {
	osCommand := NewDummyOSCommand()
	var executable string
	var args []string
	osCommand.SetCommand(func(name string, commandArgs ...string) *exec.Cmd {
		executable = name
		args = append([]string(nil), commandArgs...)
		return exec.Command("sh", "-c", `printf '%s' 'npm warn deprecated config' >&2; printf '%s' '[{"name":"react","version":"19.1.0"}]'`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)

	results, err := manager.SearchPackages("  react  ", 7)

	if assert.NoError(t, err) && assert.Len(t, results, 1) {
		assert.Equal(t, "react", results[0].Name)
	}
	assert.Equal(t, "npm", executable)
	assert.Equal(t, []string{"search", "--json", "--searchlimit=7", "react"}, args)
}

func TestSearchPackagesReturnsNpmStderrWhenCommandFails(t *testing.T) {
	osCommand := NewDummyOSCommand()
	osCommand.SetCommand(func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", `printf '%s' 'npm error registry unavailable' >&2; exit 1`)
	})
	manager := NewDummyNpmManagerWithOSCommand(osCommand)

	_, err := manager.SearchPackages("react", 7)

	assert.EqualError(t, err, "npm error registry unavailable")
}

func TestParseNpmPackageSearchResults(t *testing.T) {
	output := `[
		{
			"name": "playwright",
			"version": "1.55.0",
			"description": "A high-level API to automate browsers",
			"date": "2025-08-01T00:00:00.000Z",
			"publisher": {"username": "microsoft"},
			"links": {"npm": "https://www.npmjs.com/package/playwright"}
		},
		{"name": "   ", "version": "0.0.0"}
	]`

	results, err := parseNpmPackageSearchResults(output)

	if assert.NoError(t, err) && assert.Len(t, results, 1) {
		assert.Equal(t, "playwright", results[0].Name)
		assert.Equal(t, "1.55.0", results[0].Version)
		assert.Equal(t, "microsoft", results[0].Publisher.Username)
		assert.Equal(t, "https://www.npmjs.com/package/playwright", results[0].Links.Npm)
	}
}

func TestParseNpmPackageSearchResultsRejectsInvalidJSON(t *testing.T) {
	_, err := parseNpmPackageSearchResults("not-json")

	assert.EqualError(t, err, "parse npm search results: invalid character 'o' in literal null (expecting 'u')")
}
