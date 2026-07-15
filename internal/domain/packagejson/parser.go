package packagejson

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"

	"github.com/buger/jsonparser"
)

var errInvalidPackageJSON = errors.New("packagejson: invalid json")

type stringMapping struct {
	path []string
	ptr  *string
}

func UnmarshalPackageConfig(r io.Reader, previousPackageConfig *PackageConfig) (*PackageConfig, error) {
	configData, sha, err := readPackageConfig(r)
	if err != nil {
		return nil, err
	}
	if !json.Valid(configData) {
		return nil, errInvalidPackageJSON
	}
	if previousPackageConfig != nil && bytes.Equal(sha, previousPackageConfig.Sha) {
		return previousPackageConfig, nil
	}

	pkgConfig := &PackageConfig{Sha: sha}
	parsePackageStrings(configData, pkgConfig)
	parsePackageBooleans(configData, pkgConfig)
	if err := parsePackageStringSlices(configData, pkgConfig); err != nil {
		return nil, err
	}
	if err := parsePackageStringMaps(configData, pkgConfig); err != nil {
		return nil, err
	}
	if err := parseContributors(configData, pkgConfig); err != nil {
		return nil, err
	}

	return pkgConfig, nil
}

func readPackageConfig(r io.Reader) ([]byte, []byte, error) {
	var buf bytes.Buffer
	h := sha256.New()
	wr := io.MultiWriter(&buf, h)

	_, err := io.Copy(wr, r)
	if err != nil {
		return nil, nil, err
	}

	return buf.Bytes(), h.Sum(nil), nil
}

func unescape(b []byte) string {
	buf := make([]byte, 0, len(b))
	buf, err := jsonparser.Unescape(b, buf)
	if err != nil {
		return string(b)
	}
	return string(buf)
}

func parseStrings(data []byte, mappings []stringMapping) {
	for _, mapping := range mappings {
		value, err := jsonparser.GetString(data, mapping.path...)
		if err == nil {
			*mapping.ptr = value
		}
	}
}

func parsePackageStrings(configData []byte, pkgConfig *PackageConfig) {
	parseStrings(configData,
		[]stringMapping{
			{path: []string{"name"}, ptr: &pkgConfig.Name},
			{path: []string{"version"}, ptr: &pkgConfig.Version},
			{path: []string{"license"}, ptr: &pkgConfig.License},
			{path: []string{"description"}, ptr: &pkgConfig.Description},
			{path: []string{"homepage"}, ptr: &pkgConfig.Homepage},
			{path: []string{"main"}, ptr: &pkgConfig.Main},
			{path: []string{"engines", "node"}, ptr: &pkgConfig.Engines.Node},
			{path: []string{"engines", "npm"}, ptr: &pkgConfig.Engines.Npm},
			{path: []string{"repository"}, ptr: &pkgConfig.Repository.SingleLine},
			{path: []string{"repository", "type"}, ptr: &pkgConfig.Repository.Type},
			{path: []string{"repository", "url"}, ptr: &pkgConfig.Repository.Url},
			{path: []string{"author"}, ptr: &pkgConfig.Author.SingleLine},
			{path: []string{"author", "email"}, ptr: &pkgConfig.Author.Email},
			{path: []string{"author", "name"}, ptr: &pkgConfig.Author.Name},
			{path: []string{"author", "url"}, ptr: &pkgConfig.Author.Url},
			{path: []string{"bugs"}, ptr: &pkgConfig.Bugs.Url},
			{path: []string{"bugs", "url"}, ptr: &pkgConfig.Bugs.Url},
		},
	)
}

func parsePackageBooleans(configData []byte, pkgConfig *PackageConfig) {
	for _, mapping := range []struct {
		field string
		ptr   *bool
	}{
		{field: "deprecated", ptr: &pkgConfig.Deprecated},
		{field: "private", ptr: &pkgConfig.Private},
	} {
		value, err := jsonparser.GetBoolean(configData, mapping.field)
		if err == nil {
			*mapping.ptr = value
		}
	}
}

func parsePackageStringSlices(configData []byte, pkgConfig *PackageConfig) error {
	for _, mapping := range []struct {
		field string
		ptr   *[]string
	}{
		{field: "files", ptr: &pkgConfig.Files},
		{field: "keywords", ptr: &pkgConfig.Keywords},
		{field: "os", ptr: &pkgConfig.Os},
		{field: "cpu", ptr: &pkgConfig.Cpu},
		{field: "bundleDependencies", ptr: &pkgConfig.BundledDependencies},
		{field: "bundledDependencies", ptr: &pkgConfig.BundledDependencies},
	} {
		if err := parseStringSliceField(configData, mapping.field, mapping.ptr); err != nil {
			return err
		}
	}
	return nil
}

func parseStringSliceField(configData []byte, field string, ptr *[]string) error {
	value, dataType, _, err := jsonparser.Get(configData, field)
	if err != nil {
		if err == jsonparser.KeyPathNotFoundError {
			return nil
		}
		return err
	}
	switch dataType {
	case jsonparser.Array:
		_, _ = jsonparser.ArrayEach(value, func(innerValue []byte, dataType jsonparser.ValueType, offset int, err error) {
			if dataType == jsonparser.String {
				*ptr = append(*ptr, unescape(innerValue))
			}
		})
	case jsonparser.String:
		*ptr = append(*ptr, string(value))
	}
	return nil
}

func parsePackageStringMaps(configData []byte, pkgConfig *PackageConfig) error {
	for _, mapping := range []struct {
		field string
		ptr   *map[string]string
	}{
		{field: "scripts", ptr: &pkgConfig.Scripts},
		{field: "directories", ptr: &pkgConfig.Directories},
		{field: "dependencies", ptr: &pkgConfig.Dependencies},
		{field: "devDependencies", ptr: &pkgConfig.DevDependencies},
		{field: "peerDependencies", ptr: &pkgConfig.PeerDependencies},
		{field: "optionalDependencies", ptr: &pkgConfig.OptionalDependencies},
	} {
		if err := parseStringMapField(configData, mapping.field, mapping.ptr); err != nil {
			return err
		}
	}
	return nil
}

func parseStringMapField(configData []byte, field string, ptr *map[string]string) error {
	value, dataType, _, err := jsonparser.Get(configData, field)
	if err != nil {
		if err == jsonparser.KeyPathNotFoundError {
			return nil
		}
		return err
	}
	if dataType != jsonparser.Object {
		return nil
	}

	_ = jsonparser.ObjectEach(value, func(key []byte, innerValue []byte, dataType jsonparser.ValueType, offset int) error {
		if dataType == jsonparser.String {
			if *ptr == nil {
				*ptr = map[string]string{}
			}
			(*ptr)[string(key)] = unescape(innerValue)
		}
		return nil
	})
	return nil
}

func parseContributors(configData []byte, pkgConfig *PackageConfig) error {
	value, dataType, _, err := jsonparser.Get(configData, "contributors")
	if err != nil {
		if err == jsonparser.KeyPathNotFoundError {
			return nil
		}
		return err
	}
	if dataType != jsonparser.Array {
		return nil
	}

	_, _ = jsonparser.ArrayEach(value, func(innerValue []byte, dataType jsonparser.ValueType, offset int, err error) {
		switch dataType {
		case jsonparser.String:
			pkgConfig.Contributors = append(pkgConfig.Contributors, Author{SingleLine: unescape(innerValue)})
		case jsonparser.Object:
			contributor := Author{}
			parseStrings(innerValue,
				[]stringMapping{
					{path: []string{""}, ptr: &contributor.SingleLine},
					{path: []string{"email"}, ptr: &contributor.Email},
					{path: []string{"name"}, ptr: &contributor.Name},
					{path: []string{"url"}, ptr: &contributor.Url},
				},
			)
			pkgConfig.Contributors = append(pkgConfig.Contributors, contributor)
		}
	})
	return nil
}
