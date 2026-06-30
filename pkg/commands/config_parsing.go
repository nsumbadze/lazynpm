package commands

import (
	"io"

	"github.com/jesseduffield/lazynpm/internal/domain/packagejson"
)

func UnmarshalPackageConfig(r io.Reader, previousPackageConfig *PackageConfig) (*PackageConfig, error) {
	return packagejson.UnmarshalPackageConfig(r, previousPackageConfig)
}
