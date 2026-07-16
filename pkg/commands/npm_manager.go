package commands

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/buger/jsonparser"
	"github.com/jesseduffield/lazynpm/internal/domain/packagejson"
	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/config"
	"github.com/jesseduffield/lazynpm/pkg/i18n"
	"github.com/sirupsen/logrus"
)

// NpmManager is our main git interface
type NpmManager struct {
	Log         *logrus.Entry
	OSCommand   *OSCommand
	Tr          *i18n.Localizer
	Config      config.AppConfigurer
	NpmRoot     string
	Manager     pm.PackageManager
	Detection   pm.DetectionResult
	ManagerPath string
	HTTPClient  *http.Client
	RegistryURL string
}

// NewNpmManager it runs git commands
func NewNpmManager(log *logrus.Entry, osCommand *OSCommand, tr *i18n.Localizer, config config.AppConfigurer) (*NpmManager, error) {
	return &NpmManager{
		Log:         log,
		OSCommand:   osCommand,
		Tr:          tr,
		Config:      config,
		Manager:     pm.NewNPM(),
		HTTPClient:  http.DefaultClient,
		RegistryURL: "https://registry.npmjs.org/-/v1/search",
	}, nil
}

func (m *NpmManager) DetectManager(projectPath string) pm.DetectionResult {
	return pm.DetectPackageManager(pm.DetectionRequest{
		Project:        pm.NewProjectRef(projectPath),
		CLIOverride:    m.Config.GetPackageManagerOverride(),
		EnvOverride:    os.Getenv("NODE_PKG_MANAGER"),
		ConfigOverride: m.Config.GetUserConfig().GetString("packageManager"),
	})
}

func (m *NpmManager) ManagerForProject(projectPath string) (pm.PackageManager, error) {
	result := m.DetectManager(projectPath)
	if !result.Executable || result.Manager == nil {
		if len(result.Warnings) > 0 {
			return nil, fmt.Errorf("%s", result.Warnings[0].Message)
		}
		return nil, fmt.Errorf("package manager %s is not executable", result.ID)
	}
	return result.Manager, nil
}

func (m *NpmManager) ConfigureProject(projectPath string) error {
	result := m.DetectManager(projectPath)
	if !result.Executable || result.Manager == nil {
		if len(result.Warnings) > 0 {
			return fmt.Errorf("%s", result.Warnings[0].Message)
		}
		return fmt.Errorf("package manager %s is not executable", result.ID)
	}
	if m.ManagerPath == projectPath && m.Manager.ID() == result.Manager.ID() {
		return nil
	}

	m.Manager = result.Manager
	m.Detection = result
	m.ManagerPath = projectPath
	m.NpmRoot = ""
	if result.ID == pm.ManagerIDNPM || result.ID == pm.ManagerIDPNPM {
		cmd := m.OSCommand.PrepareSubProcess(string(result.ID), "root", "-g")
		output, err := m.OSCommand.RunExecutableWithStdout(cmd)
		if err != nil {
			m.Log.WithError(err).Warn("unable to locate global package root")
		} else {
			m.NpmRoot = strings.TrimSpace(output)
		}
	}
	return nil
}

func (m *NpmManager) IsLinked(name string, path string) (bool, error) {
	if m.NpmRoot == "" {
		return false, nil
	}
	globalPath := filepath.Join(m.NpmRoot, name)
	fileInfo, err := os.Lstat(globalPath)
	if err != nil {
		if err == os.ErrNotExist {
			return false, nil
		}
		// swallowing error. For some reason we're getting 'no such file or directory' here despite checking for os.ErrNotExist
		return false, nil
	}

	isSymlink := fileInfo.Mode()&os.ModeSymlink == os.ModeSymlink
	if isSymlink {
		linkedPath, err := os.Readlink(globalPath)
		if err != nil {
			return false, err
		}
		if linkedPath == path {
			return true, nil
		}
	}
	return false, nil
}

func (m *NpmManager) GetPackages(paths []string, previousPackages []*Package) ([]*Package, error) {

	previousPackageConfigMap := map[string]*PackageConfig{}
	for _, prevPkg := range previousPackages {
		previousPackageConfigMap[prevPkg.Path] = &prevPkg.Config
	}

	pkgs := make([]*Package, 0, len(paths))

	for _, path := range paths {
		packageConfigPath := filepath.Join(path, "package.json")
		if !FileExists(packageConfigPath) {
			continue
		}

		file, err := os.OpenFile(packageConfigPath, os.O_RDONLY, 0644)
		if err != nil {
			m.Log.Error(err)
			continue
		}
		pkgConfig, err := packagejson.UnmarshalPackageConfig(file, previousPackageConfigMap[path])
		if err != nil {
			return nil, err
		}
		linked, err := m.IsLinked(pkgConfig.Name, path)
		if err != nil {
			return nil, err
		}

		pkgs = append(pkgs, &Package{
			Config:         *pkgConfig,
			Path:           path,
			LinkedGlobally: linked,
		})
	}
	return pkgs, nil
}

func (m *NpmManager) ChdirToPackageRoot() (bool, error) {
	dir, err := os.Getwd()
	if err != nil {
		return false, err
	}
	for {
		if FileExists("package.json") {
			return true, nil
		}

		if err := os.Chdir(".."); err != nil {
			return false, err
		}

		newDir, err := os.Getwd()
		if err != nil {
			return false, err
		}
		if newDir == dir {
			return false, nil
		}
		dir = newDir
	}
}

func (m *NpmManager) GetDeps(currentPkg *Package, previousDeps []*Dependency) ([]*Dependency, error) {
	deps := currentPkg.SortedDependencies(previousDeps)

	for _, dep := range deps {
		depPath := filepath.Join(currentPkg.Path, "node_modules", dep.Name)
		dep.Path = depPath
		dep.LinkPath = ""
		dep.ParentPackagePath = currentPkg.Path
		fileInfo, err := os.Lstat(depPath)
		if err != nil {
			// must not be present in node modules
			continue
		}
		dep.Present = true

		// get the actual version of the package in node modules
		packageConfigPath := filepath.Join(depPath, "package.json")
		file, err := os.OpenFile(packageConfigPath, os.O_RDONLY, 0644)
		if err != nil {
			m.Log.Error(err)
			continue
		}

		pkgConfig, err := packagejson.UnmarshalPackageConfig(file, dep.PackageConfig)
		if err != nil {
			dep.PackageConfig = nil
			// swallowing error
			m.Log.Error(err)
		} else {
			dep.PackageConfig = pkgConfig
		}

		isSymlink := fileInfo.Mode()&os.ModeSymlink == os.ModeSymlink
		if !isSymlink {
			continue
		}

		linkPath, err := filepath.EvalSymlinks(depPath)
		if err != nil {
			return nil, err
		}

		dep.LinkPath = linkPath
	}

	return deps, nil
}

func (m *NpmManager) GetTarballs(currentPkg *Package) ([]*Tarball, error) {
	// would be nice if I had a guarantee on the directory I was checking but this should do
	paths, err := filepath.Glob("*.tgz")
	if err != nil {
		return nil, err
	}

	tarballs := make([]*Tarball, len(paths))
	for i, path := range paths {
		tarballs[i] = &Tarball{
			Path: path,
			Name: filepath.Base(path),
		}
	}

	return tarballs, nil
}

func (m *NpmManager) RemoveScript(scriptName string, packageJsonPath string) error {
	config, err := ioutil.ReadFile(packageJsonPath)
	if err != nil {
		return err
	}

	updatedConfig := jsonparser.Delete(config, "scripts", scriptName)

	return ioutil.WriteFile(packageJsonPath, updatedConfig, 0644)
}

func (m *NpmManager) EditDepConstraint(dep *Dependency, packageJsonPath string, constraint string) error {
	config, err := ioutil.ReadFile(packageJsonPath)
	if err != nil {
		return err
	}

	updatedConfig, err := jsonparser.Set(config, jsonStringValue(constraint), dep.KindKey(), dep.Name)
	if err != nil {
		return err
	}

	return ioutil.WriteFile(packageJsonPath, updatedConfig, 0644)
}

func jsonStringValue(str string) []byte {
	return []byte(fmt.Sprintf("\"%s\"", strings.Replace(str, "\"", "\\\"", -1)))
}

func (m *NpmManager) EditOrAddScript(scriptName string, packageJsonPath string, newName string, newCommand string) error {
	// TODO: ensure there is a 'scripts' key

	config, err := ioutil.ReadFile(packageJsonPath)
	if err != nil {
		return err
	}

	updatedConfig := jsonparser.Delete(config, "scripts", scriptName)

	updatedConfig, err = jsonparser.Set(updatedConfig, jsonStringValue(newCommand), "scripts", newName)
	if err != nil {
		return err
	}

	return ioutil.WriteFile(packageJsonPath, updatedConfig, 0644)
}
