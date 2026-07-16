package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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

	endpoint := m.RegistryURL
	if endpoint == "" {
		endpoint = "https://registry.npmjs.org/-/v1/search"
	}
	parsedURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("build package search URL: %w", err)
	}
	params := parsedURL.Query()
	params.Set("text", query)
	params.Set("size", strconv.Itoa(limit))
	parsedURL.RawQuery = params.Encode()

	request, err := http.NewRequest(http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build package search request: %w", err)
	}
	client := m.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("search package registry: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("search package registry: %s", response.Status)
	}

	return parseNpmPackageSearchResults(response)
}

func parseNpmPackageSearchResults(response *http.Response) ([]NpmPackageSearchResult, error) {
	var payload struct {
		Objects []struct {
			Package NpmPackageSearchResult `json:"package"`
		} `json:"objects"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("parse package search results: %w", err)
	}

	filtered := make([]NpmPackageSearchResult, 0, len(payload.Objects))
	for _, object := range payload.Objects {
		result := object.Package
		result.Name = strings.TrimSpace(result.Name)
		if result.Name != "" {
			filtered = append(filtered, result)
		}
	}
	return filtered, nil
}
