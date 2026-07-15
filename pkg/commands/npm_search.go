package commands

import (
	"encoding/json"
	"fmt"
	"strings"
)

// NpmPackageSearchResult contains the registry metadata shown by the package picker.
type NpmPackageSearchResult struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Publisher   struct {
		Username string `json:"username"`
	} `json:"publisher"`
	Links struct {
		Npm        string `json:"npm"`
		Repository string `json:"repository"`
		Homepage   string `json:"homepage"`
	} `json:"links"`
}

// SearchPackages searches the configured npm registry and returns its ranked results.
func (m *NpmManager) SearchPackages(query string, limit int) ([]NpmPackageSearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []NpmPackageSearchResult{}, nil
	}
	if limit < 1 {
		limit = 25
	}

	cmd := m.OSCommand.PrepareSubProcess(
		"npm",
		"search",
		"--json",
		fmt.Sprintf("--searchlimit=%d", limit),
		query,
	)
	output, err := m.OSCommand.RunExecutableWithStdout(cmd)
	if err != nil {
		return nil, err
	}

	return parseNpmPackageSearchResults(output)
}

func parseNpmPackageSearchResults(output string) ([]NpmPackageSearchResult, error) {
	var results []NpmPackageSearchResult
	if err := json.Unmarshal([]byte(output), &results); err != nil {
		return nil, fmt.Errorf("parse npm search results: %w", err)
	}

	filtered := make([]NpmPackageSearchResult, 0, len(results))
	for _, result := range results {
		result.Name = strings.TrimSpace(result.Name)
		if result.Name != "" {
			filtered = append(filtered, result)
		}
	}
	return filtered, nil
}
