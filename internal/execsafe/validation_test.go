package execsafe

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/stretchr/testify/assert"
)

func TestValidatePackageName_acceptsSafeNames_whenNpmPackageNameProvided(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "unscoped package", raw: "left-pad"},
		{name: "scoped package", raw: "@types/node"},
		{name: "dotted package", raw: "lodash.latest"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: a raw package name from user input or package metadata.

			// When: the package name crosses the validation boundary.
			got, err := ValidatePackageName(tt.raw)

			// Then: it becomes the typed package-name concept without dependency spec data.
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, tt.raw, got.String())
		})
	}
}

func TestValidatePackageName_rejectsUnsafeNames_whenShellOrPathTextProvided(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "shell semicolon", raw: "react;rm -rf /"},
		{name: "shell and", raw: "react && echo pwned"},
		{name: "backticks", raw: "react`id`"},
		{name: "environment expansion", raw: "$HOME/pkg"},
		{name: "dependency range", raw: "react@>=18"},
		{name: "path traversal", raw: "../pkg"},
		{name: "empty", raw: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: an unsafe raw package-name candidate.

			// When: the package name crosses the validation boundary.
			_, err := ValidatePackageName(tt.raw)

			// Then: callers get a validation error before argv construction or execution.
			assert.True(t, errors.Is(err, ErrInvalidPackageName))
		})
	}
}

func TestValidateDependencySpec_acceptsPackagePlusVersion_whenSpecIsRegistryOnly(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "unscoped version", raw: "react@18"},
		{name: "unscoped greater-than-or-equal range", raw: "react@>=18"},
		{name: "unscoped caret range", raw: "react@^18"},
		{name: "unscoped tilde range", raw: "react@~18.2.0"},
		{name: "scoped version", raw: "@scope/pkg@1.2.3"},
		{name: "scoped greater-than-or-equal range", raw: "@scope/pkg@>=1.2.3"},
		{name: "dist tag", raw: "react@latest"},
		{name: "bare package", raw: "left-pad"},
		{name: "dotted package", raw: "lodash.latest"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: a registry dependency spec that may include version, range, or tag data.

			// When: the spec crosses the dependency-spec validation boundary.
			got, err := ValidateDependencySpec(tt.raw)

			// Then: it stays separate from package-name validation and remains one argv token.
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, tt.raw, got.String())
		})
	}
}

func TestValidateDependencySpec_rejectsUnsafeSpecs_whenSpecIsShellPathOrAmbiguous(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "shell semicolon", raw: "react;rm -rf /"},
		{name: "shell and", raw: "react && echo pwned"},
		{name: "shell pipe", raw: "react | id"},
		{name: "backticks", raw: "react`id`"},
		{name: "environment expansion", raw: "$HOME/pkg"},
		{name: "stdin redirect", raw: "react<input"},
		{name: "stdout redirect", raw: "react>output"},
		{name: "newline", raw: "react\npostinstall"},
		{name: "path traversal", raw: "../pkg"},
		{name: "local file", raw: "file:../pkg"},
		{name: "tarball file", raw: "react-18.0.0.tgz"},
		{name: "git url", raw: "git+https://example.test/pkg.git"},
		{name: "empty version", raw: "react@"},
		{name: "package name with range suffix", raw: "react@@>=18"},
		{name: "empty", raw: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: an unsafe dependency spec candidate.

			// When: the spec crosses the validation boundary.
			_, err := ValidateDependencySpec(tt.raw)

			// Then: non-registry or ambiguous specs are rejected for this MVP.
			assert.True(t, errors.Is(err, ErrInvalidDependencySpec))
		})
	}
}

func TestValidateScriptName_rejectsAmbiguousNames_whenPackageJSONKeyIsUnsafeArgv(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "newline", raw: "build\npostinstall"},
		{name: "control character", raw: "build\x00"},
		{name: "terminal escape", raw: "build\x1b[31m"},
		{name: "path traversal", raw: "../build"},
		{name: "leading dash", raw: "--if-present"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: a package.json script key that would be passed as an argv token.

			// When: script-name validation runs.
			_, err := ValidateScriptName(tt.raw)

			// Then: control and ambiguous option/path names are rejected before command specs run.
			assert.True(t, errors.Is(err, ErrInvalidScriptName))
		})
	}
}

func TestValidateScriptName_acceptsSafeName_whenPackageJSONKeyIsArgvToken(t *testing.T) {
	// Given: a safe package.json script key.
	raw := "build:css"

	// When: script-name validation runs.
	got, err := ValidateScriptName(raw)

	// Then: the key is preserved as a single argv token.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, raw, got.String())
}

func TestValidateCommandSpec_acceptsNpmSpec_whenExecutableDirEnvAndArgsAreSafe(t *testing.T) {
	// Given: a project root and typed npm add command spec.
	root := t.TempDir()
	resolvedExecutable := fakePathExecutable(t, "npm")
	spec := pm.NewNPM().Add(pm.NewProjectRef(root), pm.NewDependencySpec("react@18"))
	spec.Env = []string{"NPM_CONFIG_REGISTRY=https://registry.npmjs.org/"}
	policy := CommandPolicy{
		AllowedExecutables: []string{"npm"},
		AllowedRoots:       []string{root},
		AllowedEnv:         []string{"NPM_CONFIG_REGISTRY"},
	}

	// When: the command spec is validated without executing it.
	got, err := ValidateCommandSpec(spec, policy)

	// Then: the validated spec preserves argv input and records lifecycle confirmation metadata.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, spec, got.Spec)
	assert.Equal(t, resolvedExecutable, got.ResolvedExecutable)
	assert.Equal(t, RiskCategoryLifecycle, got.Risk.Category)
	assert.True(t, got.Risk.RequiresConfirmation)
	assert.Contains(t, got.Risk.Reasons, "package-manager lifecycle scripts may run")
}

func TestValidateCommandSpec_rejectsBareExecutable_whenExecutableCannotResolve(t *testing.T) {
	// Given: an allowlisted bare executable that is absent from PATH.
	t.Setenv("PATH", t.TempDir())
	spec := pm.CommandSpec{Executable: "npm", Args: []string{"pack"}, Kind: pm.CommandKindPack, Risk: pm.RiskLevelLow}

	// When: command spec validation resolves the executable.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: validation rejects the unresolved command before it can reach Runner.Run.
	assert.True(t, errors.Is(err, ErrInvalidExecutable))
}

func TestValidateCommandSpec_rejectsShellExecutable_whenShellStringWouldBeNeeded(t *testing.T) {
	// Given: a package-manager operation represented as a shell invocation.
	spec := pm.CommandSpec{Executable: "sh", Args: []string{"-c", "npm install react"}, Kind: pm.CommandKindInstall, Risk: pm.RiskLevelMedium}

	// When: command spec validation runs.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: shell execution is rejected.
	assert.True(t, errors.Is(err, ErrShellExecution))
}

func TestValidateCommandSpec_rejectsPathExecutableByDefault_whenExecutableContainsSeparator(t *testing.T) {
	// Given: a command spec that points at a project-local executable path.
	spec := pm.CommandSpec{Executable: filepath.Join("node_modules", ".bin", "npm"), Args: []string{"install"}, Kind: pm.CommandKindInstall, Risk: pm.RiskLevelMedium}

	// When: command spec validation runs with default executable path policy.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: executable paths are rejected instead of preferring node_modules/.bin/npm.
	assert.True(t, errors.Is(err, ErrInvalidExecutable))
}

func TestValidateCommandSpec_rejectsDirectoryOutsideAllowedRoot_whenDirEscapesProject(t *testing.T) {
	// Given: an allowed root and a sibling directory outside it.
	fakePathExecutable(t, "npm")
	base := t.TempDir()
	root := filepath.Join(base, "project")
	outside := filepath.Join(base, "outside")
	if !assert.NoError(t, os.MkdirAll(root, 0o755)) {
		return
	}
	if !assert.NoError(t, os.MkdirAll(outside, 0o755)) {
		return
	}
	spec := pm.CommandSpec{Executable: "npm", Args: []string{"pack"}, Dir: outside, Kind: pm.CommandKindPack, Risk: pm.RiskLevelLow}

	// When: command spec validation checks the working directory.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}, AllowedRoots: []string{root}})

	// Then: the directory escape is rejected.
	assert.True(t, errors.Is(err, ErrUnsafeDirectory))
}

func TestValidateCommandSpec_rejectsNodeOptionsOverride_whenEnvKeyIsNotAllowlisted(t *testing.T) {
	// Given: a command spec with a NODE_OPTIONS preload override that must never pass as arbitrary env.
	fakePathExecutable(t, "npm")
	spec := pm.CommandSpec{Executable: "npm", Args: []string{"audit", "--json"}, Env: []string{"NODE_OPTIONS=--require=/tmp/pwn"}, Kind: pm.CommandKindAudit, Risk: pm.RiskLevelLow}

	// When: command spec validation checks allowlisted env override keys.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}, AllowedEnv: []string{"NPM_CONFIG_REGISTRY"}})

	// Then: the unsafe NODE_OPTIONS override is rejected before runner execution.
	assert.True(t, errors.Is(err, ErrUnsafeEnv))
}

func TestClassifyRisk_requiresConfirmation_whenCommandCanMutateOrRunLifecycleScripts(t *testing.T) {
	tests := []struct {
		name     string
		kind     pm.CommandKind
		category RiskCategory
		level    pm.RiskLevel
	}{
		{name: "install lifecycle", kind: pm.CommandKindInstall, category: RiskCategoryLifecycle, level: pm.RiskLevelMedium},
		{name: "add lifecycle", kind: pm.CommandKindAdd, category: RiskCategoryLifecycle, level: pm.RiskLevelMedium},
		{name: "update lifecycle", kind: pm.CommandKindUpdate, category: RiskCategoryLifecycle, level: pm.RiskLevelMedium},
		{name: "remove destructive", kind: pm.CommandKindRemove, category: RiskCategoryDestructive, level: pm.RiskLevelHigh},
		{name: "publish destructive", kind: pm.CommandKindPublish, category: RiskCategoryDestructive, level: pm.RiskLevelHigh},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// Given: a command kind that may modify package state or publish/remove artifacts.

			// When: risk metadata is classified.
			got := ClassifyRisk(tt.kind)

			// Then: callers know confirmation is required and why.
			assert.Equal(t, tt.category, got.Category)
			assert.Equal(t, tt.level, got.Level)
			assert.True(t, got.RequiresConfirmation)
			assert.NotEmpty(t, got.Reasons)
		})
	}
}

func TestValidateCommandSpec_rejectsLowRiskInstall_whenSpecUnderratesLifecycleRisk(t *testing.T) {
	// Given: an install command spec with a lower risk than lifecycle execution requires.
	fakePathExecutable(t, "npm")
	spec := pm.CommandSpec{Executable: "npm", Args: []string{"install"}, Kind: pm.CommandKindInstall, Risk: pm.RiskLevelLow}

	// When: command spec validation compares declared and classified risk.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: underrated lifecycle commands are rejected.
	assert.True(t, errors.Is(err, ErrUnsafeRisk))
}

func fakePathExecutable(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if !assert.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o755)) {
		t.FailNow()
	}
	t.Setenv("PATH", dir)
	return path
}
