package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func readPackageFixture(t *testing.T, name string) []byte {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testfiles", "parser", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}

	return data
}

func newPackageFixtureReader(t *testing.T, name string) *bytes.Reader {
	t.Helper()

	return bytes.NewReader(readPackageFixture(t, name))
}

func TestUnmarshalPackageConfigParserFixtures(t *testing.T) {
	t.Run("parses package metadata, scoped names, scripts, and dependency groups", func(t *testing.T) {
		config, err := UnmarshalPackageConfig(newPackageFixtureReader(t, "full.json"), nil)
		if !assert.NoError(t, err) || !assert.NotNil(t, config) {
			return
		}

		config.Sha = nil

		assert.Equal(t, "@scope/pkg", config.Name)
		assert.True(t, (&Package{Config: *config}).Scoped())
		assert.Equal(t, "1.2.3", config.Version)
		assert.Equal(t, "MIT", config.License)
		assert.Equal(t, "Example package", config.Description)
		assert.Equal(t, "https://example.com/pkg", config.Homepage)
		assert.Equal(t, "dist/index.js", config.Main)
		assert.Equal(t, map[string]string{"build": "go build ./..."}, config.Scripts)
		assert.Equal(t, map[string]string{"alpha": "^1.0.0", "zeta": "2.0.0"}, config.Dependencies)
		assert.Equal(t, map[string]string{"beta": "^3.0.0"}, config.DevDependencies)
		assert.Equal(t, map[string]string{"peer-lib": ">=4"}, config.PeerDependencies)
		assert.Equal(t, map[string]string{"opt-lib": "~5"}, config.OptionalDependencies)

		deps := (&Package{Config: *config}).SortedDependencies(nil)
		if assert.Len(t, deps, 5) {
			assert.Equal(t, "alpha", deps[0].Name)
			assert.Equal(t, "prod", deps[0].Kind)
			assert.Equal(t, "zeta", deps[1].Name)
			assert.Equal(t, "prod", deps[1].Kind)
			assert.Equal(t, "beta", deps[2].Name)
			assert.Equal(t, "dev", deps[2].Kind)
			assert.Equal(t, "peer-lib", deps[3].Name)
			assert.Equal(t, "peer", deps[3].Kind)
			assert.Equal(t, "opt-lib", deps[4].Name)
			assert.Equal(t, "optional", deps[4].Kind)
		}
	})

	t.Run("ignores missing scripts", func(t *testing.T) {
		config, err := UnmarshalPackageConfig(newPackageFixtureReader(t, "missing-scripts.json"), nil)
		if !assert.NoError(t, err) || !assert.NotNil(t, config) {
			return
		}

		assert.Nil(t, config.Scripts)
	})

	t.Run("ignores non-string script entries", func(t *testing.T) {
		config, err := UnmarshalPackageConfig(newPackageFixtureReader(t, "non-string-scripts.json"), nil)
		if !assert.NoError(t, err) || !assert.NotNil(t, config) {
			return
		}

		assert.Equal(t, map[string]string{"build": "go build ./..."}, config.Scripts)
	})

	t.Run("returns an error for invalid json", func(t *testing.T) {
		config, err := UnmarshalPackageConfig(newPackageFixtureReader(t, "invalid.json"), nil)

		assert.Error(t, err)
		assert.Nil(t, config)
	})
}
