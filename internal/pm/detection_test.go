package pm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectPackageManager_usesPrecedence_whenOverridesAndProjectHintsConflict(t *testing.T) {
	tests := []struct {
		name    string
		request DetectionRequest
		files   map[string]string
		want    DetectionResult
	}{
		{
			name: "cli override wins before env config and lockfile",
			request: DetectionRequest{
				CLIOverride:    "pnpm",
				EnvOverride:    "yarn",
				ConfigOverride: "npm",
			},
			files: map[string]string{"package-lock.json": "{}"},
			want: DetectionResult{
				ID:         ManagerIDPNPM,
				Source:     DetectionSourceCLIOverride,
				Supported:  true,
				Executable: true,
			},
		},
		{
			name: "environment override wins before config and lockfile",
			request: DetectionRequest{
				EnvOverride:    "yarn",
				ConfigOverride: "npm",
			},
			files: map[string]string{"package-lock.json": "{}"},
			want: DetectionResult{
				ID:         ManagerIDYarn,
				Source:     DetectionSourceEnvOverride,
				Supported:  true,
				Executable: true,
			},
		},
		{
			name: "project config override wins before lockfile",
			request: DetectionRequest{
				ConfigOverride: "bun",
			},
			files: map[string]string{"package-lock.json": "{}"},
			want: DetectionResult{
				ID:         ManagerIDBun,
				Source:     DetectionSourceConfigOverride,
				Supported:  false,
				Executable: false,
				Reason:     DetectionReasonUnsupported,
				Warnings: []DetectionWarning{{
					Code:    DetectionWarningUnsupported,
					Message: "package manager bun is detected but execution support is not implemented yet",
				}},
			},
		},
		{
			name: "invalid cli override wins and reports invalid value",
			request: DetectionRequest{
				CLIOverride: "turbo",
			},
			files: map[string]string{"package-lock.json": "{}"},
			want: DetectionResult{
				ID:         ManagerID("turbo"),
				Source:     DetectionSourceCLIOverride,
				Supported:  false,
				Executable: false,
				Reason:     DetectionReasonInvalid,
				Warnings: []DetectionWarning{{
					Code:    DetectionWarningInvalid,
					Message: "package manager turbo is not recognized",
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: an isolated project directory plus explicit detection inputs.
			project := newDetectionProject(t, tt.files)
			tt.request.Project = project

			// When: package-manager detection runs without reading global state.
			got := DetectPackageManager(tt.request)

			// Then: the first configured source wins and reports support status.
			assertDetectionResult(t, tt.want, got)
		})
	}
}

func TestDetectPackageManager_selectsNPM_whenNPMLockfileExists(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name:  "package lock selects npm",
			files: map[string]string{"package-lock.json": "{}"},
		},
		{
			name:  "npm shrinkwrap selects npm",
			files: map[string]string{"npm-shrinkwrap.json": "{}"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a project with exactly one npm lockfile hint.
			project := newDetectionProject(t, tt.files)

			// When: detection inspects project files.
			got := DetectPackageManager(DetectionRequest{Project: project})

			// Then: npm is executable through the existing adapter.
			assert.Equal(t, ManagerIDNPM, got.ID)
			assert.Equal(t, DetectionSourceLockfile, got.Source)
			assert.True(t, got.Supported)
			assert.True(t, got.Executable)
			assert.Empty(t, got.Reason)
			assert.Empty(t, got.Warnings)
			assert.NotNil(t, got.Manager)
			assert.Equal(t, ManagerIDNPM, got.Manager.ID())
		})
	}
}

func TestDetectPackageManager_selectsSupportedManagerOrReportsUnsupported(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		wantID     ManagerID
		wantSource DetectionSource
		supported  bool
	}{
		{
			name:       "pnpm lockfile selects pnpm",
			files:      map[string]string{"pnpm-lock.yaml": "lockfileVersion: '9'"},
			wantID:     ManagerIDPNPM,
			wantSource: DetectionSourceLockfile,
			supported:  true,
		},
		{
			name:       "yarn package metadata selects yarn",
			files:      map[string]string{"package.json": `{"packageManager":"yarn@4.1.0"}`},
			wantID:     ManagerIDYarn,
			wantSource: DetectionSourcePackageMetadata,
			supported:  true,
		},
		{
			name:       "bun lockfile is detected but unsupported",
			files:      map[string]string{"bun.lockb": ""},
			wantID:     ManagerIDBun,
			wantSource: DetectionSourceLockfile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a project with one unsupported manager signal.
			project := newDetectionProject(t, tt.files)

			// When: detection inspects project files.
			got := DetectPackageManager(DetectionRequest{Project: project})

			// Then: the signal is reported but no executable adapter is exposed.
			assert.Equal(t, tt.wantID, got.ID)
			assert.Equal(t, tt.wantSource, got.Source)
			assert.Equal(t, tt.supported, got.Supported)
			assert.Equal(t, tt.supported, got.Executable)
			if tt.supported {
				assert.NotNil(t, got.Manager)
				assert.Equal(t, tt.wantID, got.Manager.ID())
				assert.Empty(t, got.Warnings)
			} else {
				assert.Equal(t, DetectionReasonUnsupported, got.Reason)
				assert.Nil(t, got.Manager)
				assert.Equal(t, []DetectionWarning{{
					Code:    DetectionWarningUnsupported,
					Message: "package manager " + string(tt.wantID) + " is detected but execution support is not implemented yet",
				}}, got.Warnings)
			}
		})
	}
}

func TestDetectPackageManagerUsesProjectSignalsToSelectYarnGenerationWithOverride(t *testing.T) {
	project := newDetectionProject(t, map[string]string{
		".yarnrc.yml": "nodeLinker: node-modules",
	})

	result := DetectPackageManager(DetectionRequest{Project: project, EnvOverride: "yarn"})

	assert.Equal(t, "yarn up react", result.Manager.Update(project, NewPackageName("react")).Preview)
}

func TestDetectPackageManager_defaultsToNPMWithWarning_whenProjectHintsAreAmbiguous(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "npm and pnpm lockfiles conflict",
			files: map[string]string{
				"package-lock.json": "{}",
				"pnpm-lock.yaml":    "lockfileVersion: '9'",
			},
		},
		{
			name: "yarn lockfile and bun metadata conflict",
			files: map[string]string{
				"yarn.lock":    "",
				"package.json": `{"packageManager":"bun@1.1.0"}`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a project containing conflicting package-manager signals.
			project := newDetectionProject(t, tt.files)

			// When: detection inspects project files.
			got := DetectPackageManager(DetectionRequest{Project: project})

			// Then: ambiguity falls back to executable npm and remains visible.
			assert.Equal(t, ManagerIDNPM, got.ID)
			assert.Equal(t, DetectionSourceDefault, got.Source)
			assert.True(t, got.Supported)
			assert.True(t, got.Executable)
			assert.Empty(t, got.Reason)
			assert.NotNil(t, got.Manager)
			assert.Len(t, got.Signals, 2)
			assert.Equal(t, []DetectionWarning{{
				Code:    DetectionWarningAmbiguous,
				Message: "multiple package manager signals found; defaulting to npm",
			}}, got.Warnings)
		})
	}
}

func TestDetectPackageManager_defaultsToNPMWithWarning_whenLockfileIsMissing(t *testing.T) {
	// Given: a project without lockfiles or packageManager metadata.
	project := newDetectionProject(t, map[string]string{"package.json": `{"name":"app"}`})

	// When: detection inspects project files.
	got := DetectPackageManager(DetectionRequest{Project: project})

	// Then: npm remains executable and the default is visible to callers.
	assert.Equal(t, ManagerIDNPM, got.ID)
	assert.Equal(t, DetectionSourceDefault, got.Source)
	assert.True(t, got.Supported)
	assert.True(t, got.Executable)
	assert.Empty(t, got.Reason)
	assert.NotNil(t, got.Manager)
	assert.Empty(t, got.Signals)
	assert.Equal(t, []DetectionWarning{{
		Code:    DetectionWarningMissingLockfile,
		Message: "no package manager lockfile or packageManager metadata found; defaulting to npm",
	}}, got.Warnings)
}

func newDetectionProject(t *testing.T, files map[string]string) ProjectRef {
	t.Helper()

	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write project file %s: %v", name, err)
		}
	}

	return NewProjectRef(root)
}

func assertDetectionResult(t *testing.T, want DetectionResult, got DetectionResult) {
	t.Helper()

	assert.Equal(t, want.ID, got.ID)
	assert.Equal(t, want.Source, got.Source)
	assert.Equal(t, want.Supported, got.Supported)
	assert.Equal(t, want.Executable, got.Executable)
	assert.Equal(t, want.Reason, got.Reason)
	assert.Equal(t, want.Warnings, got.Warnings)
	if want.Supported {
		assert.NotNil(t, got.Manager)
		assert.Equal(t, want.ID, got.Manager.ID())
		return
	}
	assert.Nil(t, got.Manager)
}
