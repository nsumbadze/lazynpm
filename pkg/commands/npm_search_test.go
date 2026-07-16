package commands

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (function roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return function(request)
}

func searchResponse(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestSearchPackagesUsesRegistryAPI(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		assert.Equal(t, "react", request.URL.Query().Get("text"))
		assert.Equal(t, "7", request.URL.Query().Get("size"))
		return searchResponse(http.StatusOK, `{"objects":[{"package":{"name":"react","version":"19.1.0"}}]}`), nil
	})}
	manager := NewDummyNpmManager()
	manager.HTTPClient = client

	results, err := manager.SearchPackages("  react  ", 7)

	if assert.NoError(t, err) && assert.Len(t, results, 1) {
		assert.Equal(t, "react", results[0].Name)
	}
}

func TestSearchPackagesReturnsRegistryFailure(t *testing.T) {
	manager := NewDummyNpmManager()
	manager.HTTPClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		response := searchResponse(http.StatusServiceUnavailable, "registry unavailable")
		response.Status = "503 Service Unavailable"
		return response, nil
	})}

	_, err := manager.SearchPackages("react", 7)

	assert.EqualError(t, err, "search package registry: 503 Service Unavailable")
}

func TestSearchPackagesReturnsTransportFailure(t *testing.T) {
	manager := NewDummyNpmManager()
	manager.HTTPClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("network unavailable")
	})}

	_, err := manager.SearchPackages("react", 7)

	assert.EqualError(t, err, "search package registry: Get \"https://registry.npmjs.org/-/v1/search?size=7&text=react\": network unavailable")
}

func TestSearchPackagesSkipsBlankQueries(t *testing.T) {
	manager := NewDummyNpmManager()
	manager.HTTPClient = &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		t.Fatal("blank searches must not call the registry")
		return nil, nil
	})}

	results, err := manager.SearchPackages("   ", 0)

	assert.NoError(t, err)
	assert.Empty(t, results)
}

func TestSearchPackagesUsesDefaultLimit(t *testing.T) {
	manager := NewDummyNpmManager()
	manager.HTTPClient = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		assert.Equal(t, "25", request.URL.Query().Get("size"))
		return searchResponse(http.StatusOK, `{"objects":[]}`), nil
	})}

	_, err := manager.SearchPackages("react", 0)

	assert.NoError(t, err)
}

func TestParseNpmPackageSearchResults(t *testing.T) {
	response := searchResponse(http.StatusOK, `{"objects":[{"package":
		{
			"name": "playwright",
			"version": "1.55.0",
			"description": "A high-level API to automate browsers",
			"date": "2025-08-01T00:00:00.000Z",
			"publisher": {"username": "microsoft"},
			"links": {"npm": "https://www.npmjs.com/package/playwright"}
		}},{"package":{"name": "   ", "version": "0.0.0"}}]}`)
	defer response.Body.Close()

	results, err := parseNpmPackageSearchResults(response)

	if assert.NoError(t, err) && assert.Len(t, results, 1) {
		assert.Equal(t, "playwright", results[0].Name)
		assert.Equal(t, "1.55.0", results[0].Version)
		assert.Equal(t, "microsoft", results[0].Publisher.Username)
		assert.Equal(t, "https://www.npmjs.com/package/playwright", results[0].Links.Npm)
	}
}

func TestParseNpmPackageSearchResultsRejectsInvalidJSON(t *testing.T) {
	response := searchResponse(http.StatusOK, "not-json")
	defer response.Body.Close()
	_, err := parseNpmPackageSearchResults(response)

	assert.EqualError(t, err, "parse package search results: invalid character 'o' in literal null (expecting 'u')")
}
