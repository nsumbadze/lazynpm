package pm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	ManagerIDNPM  ManagerID = "npm"
	ManagerIDPNPM ManagerID = "pnpm"
	ManagerIDYarn ManagerID = "yarn"
	ManagerIDBun  ManagerID = "bun"
)

// DetectionSource identifies which precedence layer selected the manager.
type DetectionSource string

const (
	DetectionSourceCLIOverride     DetectionSource = "cli-override"
	DetectionSourceEnvOverride     DetectionSource = "env-override"
	DetectionSourceConfigOverride  DetectionSource = "config-override"
	DetectionSourceLockfile        DetectionSource = "lockfile"
	DetectionSourcePackageMetadata DetectionSource = "package-metadata"
	DetectionSourceDefault         DetectionSource = "default"
)

// DetectionReason explains why a detected manager is not executable.
type DetectionReason string

const (
	DetectionReasonInvalid     DetectionReason = "invalid"
	DetectionReasonUnsupported DetectionReason = "unsupported"
)

// DetectionWarningCode is a stable warning identifier for callers.
type DetectionWarningCode string

const (
	DetectionWarningInvalid         DetectionWarningCode = "invalid-manager"
	DetectionWarningUnsupported     DetectionWarningCode = "unsupported-manager"
	DetectionWarningAmbiguous       DetectionWarningCode = "ambiguous-manager"
	DetectionWarningMissingLockfile DetectionWarningCode = "missing-lockfile"
)

// DetectionWarning reports visible fallback or unsupported-manager state.
type DetectionWarning struct {
	Code    DetectionWarningCode
	Message string
}

// DetectionSignal records a project-file hint discovered during detection.
type DetectionSignal struct {
	ID     ManagerID
	Source DetectionSource
	Path   string
	Value  string
}

// DetectionRequest contains caller-provided detection inputs.
type DetectionRequest struct {
	Project        ProjectRef
	CLIOverride    string
	EnvOverride    string
	ConfigOverride string
}

// DetectionResult reports the selected manager and whether it can execute.
type DetectionResult struct {
	ID         ManagerID
	Source     DetectionSource
	Supported  bool
	Executable bool
	Reason     DetectionReason
	Warnings   []DetectionWarning
	Signals    []DetectionSignal
	Manager    PackageManager
}

type packageMetadata struct {
	PackageManager string `json:"packageManager"`
}

func DetectPackageManager(request DetectionRequest) DetectionResult {
	signals := detectProjectSignals(request.Project)
	if result, ok := detectOverride(request.CLIOverride, DetectionSourceCLIOverride, signals); ok {
		return result
	}
	if result, ok := detectOverride(request.EnvOverride, DetectionSourceEnvOverride, signals); ok {
		return result
	}
	if result, ok := detectOverride(request.ConfigOverride, DetectionSourceConfigOverride, signals); ok {
		return result
	}

	return resultFromSignals(signals)
}

func detectOverride(raw string, source DetectionSource, signals []DetectionSignal) (DetectionResult, bool) {
	id, ok := parseManagerID(raw)
	if id == "" {
		return DetectionResult{}, false
	}
	if !ok {
		return invalidResult(id, source), true
	}
	return resultForManager(id, source, signals), true
}

func detectProjectSignals(project ProjectRef) []DetectionSignal {
	checks := []DetectionSignal{
		{ID: ManagerIDNPM, Source: DetectionSourceLockfile, Path: "package-lock.json"},
		{ID: ManagerIDNPM, Source: DetectionSourceLockfile, Path: "npm-shrinkwrap.json"},
		{ID: ManagerIDPNPM, Source: DetectionSourceLockfile, Path: "pnpm-lock.yaml"},
		{ID: ManagerIDPNPM, Source: DetectionSourceLockfile, Path: "pnpm-workspace.yaml"},
		{ID: ManagerIDYarn, Source: DetectionSourceLockfile, Path: "yarn.lock"},
		{ID: ManagerIDYarn, Source: DetectionSourceLockfile, Path: ".yarnrc.yml"},
		{ID: ManagerIDBun, Source: DetectionSourceLockfile, Path: "bun.lock"},
		{ID: ManagerIDBun, Source: DetectionSourceLockfile, Path: "bun.lockb"},
	}

	signals := make([]DetectionSignal, 0, len(checks)+1)
	for _, check := range checks {
		if projectFileExists(project, check.Path) {
			signals = append(signals, check)
		}
	}
	if signal, ok := detectPackageManagerMetadata(project); ok {
		signals = append(signals, signal)
	}
	return signals
}

func detectPackageManagerMetadata(project ProjectRef) (DetectionSignal, bool) {
	path := filepath.Join(project.Dir(), "package.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return DetectionSignal{}, false
	}

	var metadata packageMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return DetectionSignal{}, false
	}
	id, ok := parseManagerID(metadata.PackageManager)
	if id == "" || !ok {
		return DetectionSignal{}, false
	}
	return DetectionSignal{
		ID:     id,
		Source: DetectionSourcePackageMetadata,
		Path:   "package.json",
		Value:  metadata.PackageManager,
	}, true
}

func resultFromSignals(signals []DetectionSignal) DetectionResult {
	if len(signals) == 0 {
		return defaultNPMResult([]DetectionWarning{{
			Code:    DetectionWarningMissingLockfile,
			Message: "no package manager lockfile or packageManager metadata found; defaulting to npm",
		}}, nil)
	}
	if ambiguousSignals(signals) {
		return defaultNPMResult([]DetectionWarning{{
			Code:    DetectionWarningAmbiguous,
			Message: "multiple package manager signals found; defaulting to npm",
		}}, signals)
	}
	return resultForManager(signals[0].ID, signals[0].Source, signals)
}

func ambiguousSignals(signals []DetectionSignal) bool {
	first := signals[0].ID
	for _, signal := range signals[1:] {
		if signal.ID != first {
			return true
		}
	}
	return false
}

func resultForManager(id ManagerID, source DetectionSource, signals []DetectionSignal) DetectionResult {
	var manager PackageManager
	switch id {
	case ManagerIDNPM:
		manager = NewNPM()
	case ManagerIDPNPM:
		manager = NewPNPM()
	case ManagerIDYarn:
		manager = yarnManagerForSignals(signals)
	}
	if manager != nil {
		return DetectionResult{
			ID:         id,
			Source:     source,
			Supported:  true,
			Executable: true,
			Signals:    signals,
			Manager:    manager,
		}
	}
	return DetectionResult{
		ID:         id,
		Source:     source,
		Supported:  false,
		Executable: false,
		Reason:     DetectionReasonUnsupported,
		Warnings: []DetectionWarning{{
			Code:    DetectionWarningUnsupported,
			Message: fmt.Sprintf("package manager %s is detected but execution support is not implemented yet", id),
		}},
		Signals: signals,
	}
}

func yarnManagerForSignals(signals []DetectionSignal) PackageManager {
	for _, signal := range signals {
		if signal.Path == ".yarnrc.yml" || (strings.HasPrefix(strings.ToLower(signal.Value), "yarn@") && !strings.HasPrefix(strings.ToLower(signal.Value), "yarn@1.")) {
			return NewYarn()
		}
	}
	return NewYarnClassic()
}

func invalidResult(id ManagerID, source DetectionSource) DetectionResult {
	return DetectionResult{
		ID:         id,
		Source:     source,
		Supported:  false,
		Executable: false,
		Reason:     DetectionReasonInvalid,
		Warnings: []DetectionWarning{{
			Code:    DetectionWarningInvalid,
			Message: fmt.Sprintf("package manager %s is not recognized", id),
		}},
	}
}

func defaultNPMResult(warnings []DetectionWarning, signals []DetectionSignal) DetectionResult {
	return DetectionResult{
		ID:         ManagerIDNPM,
		Source:     DetectionSourceDefault,
		Supported:  true,
		Executable: true,
		Warnings:   warnings,
		Signals:    signals,
		Manager:    NewNPM(),
	}
}

func parseManagerID(raw string) (ManagerID, bool) {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" {
		return "", false
	}
	if name, _, ok := strings.Cut(value, "@"); ok {
		value = name
	}
	id := ManagerID(value)
	switch id {
	case ManagerIDNPM, ManagerIDPNPM, ManagerIDYarn, ManagerIDBun:
		return id, true
	default:
		return id, false
	}
}

func projectFileExists(project ProjectRef, name string) bool {
	info, err := os.Stat(filepath.Join(project.Dir(), name))
	return err == nil && !info.IsDir()
}
