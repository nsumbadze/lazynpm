package execsafe

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazynpm/internal/pm"
)

const npmSaveDevFlag = "--save-dev"

type CommandPolicy struct {
	AllowedExecutables []string
	AllowedRoots       []string
	// AllowedEnv names the only CommandSpec.Env keys that may override inherited child environment values.
	AllowedEnv           []string
	AllowExecutablePaths bool
}

type ValidatedCommandSpec struct {
	Spec               pm.CommandSpec
	ResolvedExecutable string
	Risk               RiskInfo
}

func ValidateCommandSpec(spec pm.CommandSpec, policy CommandPolicy) (ValidatedCommandSpec, error) {
	resolved, err := validateExecutable(spec.Executable, spec.Args, policy)
	if err != nil {
		return ValidatedCommandSpec{}, err
	}
	if err := validateCommandArgs(spec); err != nil {
		return ValidatedCommandSpec{}, err
	}
	if err := validateDirectory(spec.Dir, policy.AllowedRoots); err != nil {
		return ValidatedCommandSpec{}, err
	}
	if err := validateEnv(spec.Env, policy.AllowedEnv); err != nil {
		return ValidatedCommandSpec{}, err
	}
	risk := ClassifyRisk(spec.Kind)
	if !riskAtLeast(spec.Risk, risk.Level) {
		return ValidatedCommandSpec{}, fmt.Errorf("command kind %q declares risk %q below %q: %w", spec.Kind, spec.Risk, risk.Level, ErrUnsafeRisk)
	}
	return ValidatedCommandSpec{Spec: spec, ResolvedExecutable: resolved, Risk: risk}, nil
}

func validateExecutable(executable string, args []string, policy CommandPolicy) (string, error) {
	if executable == "" {
		return "", fmt.Errorf("empty executable: %w", ErrInvalidExecutable)
	}
	if isShellInvocation(executable, args) {
		return "", fmt.Errorf("%s: %w", executable, ErrShellExecution)
	}
	if hasPathSeparator(executable) {
		if !policy.AllowExecutablePaths {
			return "", fmt.Errorf("executable path %q: %w", executable, ErrInvalidExecutable)
		}
		if err := validateExecutablePath(executable); err != nil {
			return "", err
		}
		return executable, nil
	}
	if !isAllowedExecutable(executable, policy.AllowedExecutables) {
		return "", fmt.Errorf("executable %q is not allowlisted: %w", executable, ErrInvalidExecutable)
	}
	resolved, err := exec.LookPath(executable)
	if err != nil {
		return "", fmt.Errorf("resolve executable %q: %w", executable, ErrInvalidExecutable)
	}
	return resolved, nil
}

func validateCommandArgs(spec pm.CommandSpec) error {
	for _, arg := range spec.Args {
		if containsControl(arg) {
			return fmt.Errorf("argument contains control character: %w", ErrInvalidDependencySpec)
		}
	}
	switch spec.Kind {
	case pm.CommandKindAdd:
		return validateAddCommandArgs(spec.Args)
	case pm.CommandKindRemove, pm.CommandKindUpdate:
		if len(spec.Args) < 2 {
			return fmt.Errorf("command missing package name: %w", ErrInvalidPackageName)
		}
		_, err := ValidatePackageName(spec.Args[1])
		return err
	case pm.CommandKindRunScript:
		if len(spec.Args) < 2 {
			return fmt.Errorf("run command missing script name: %w", ErrInvalidScriptName)
		}
		if len(spec.Args) > 2 && spec.Args[2] != "--" {
			return fmt.Errorf("run script extra args must follow --: %w", ErrInvalidScriptName)
		}
		_, err := ValidateScriptName(spec.Args[1])
		return err
	default:
		return nil
	}
}

func validateAddCommandArgs(args []string) error {
	dependencyIndex := 1
	if len(args) <= dependencyIndex {
		return fmt.Errorf("add command missing dependency spec: %w", ErrInvalidDependencySpec)
	}
	if args[dependencyIndex] == npmSaveDevFlag {
		dependencyIndex++
	}
	if len(args) <= dependencyIndex {
		return fmt.Errorf("add command missing dependency spec: %w", ErrInvalidDependencySpec)
	}
	if strings.HasPrefix(args[dependencyIndex], "-") {
		return fmt.Errorf("add command dependency %q: %w", args[dependencyIndex], ErrInvalidDependencySpec)
	}
	if len(args) > dependencyIndex+1 {
		return fmt.Errorf("add command unexpected argument %q: %w", args[dependencyIndex+1], ErrInvalidDependencySpec)
	}
	_, err := ValidateDependencySpec(args[dependencyIndex])
	return err
}

func validateDirectory(dir string, allowedRoots []string) error {
	if dir == "" {
		return nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("stat command directory %q: %w", dir, ErrUnsafeDirectory)
	}
	if !info.IsDir() {
		return fmt.Errorf("command directory %q is not a directory: %w", dir, ErrUnsafeDirectory)
	}
	if len(allowedRoots) == 0 {
		return nil
	}
	canonicalDir, err := canonicalPath(dir)
	if err != nil {
		return err
	}
	for _, root := range allowedRoots {
		canonicalRoot, err := canonicalPath(root)
		if err != nil {
			return err
		}
		if isWithinRoot(canonicalDir, canonicalRoot) {
			return nil
		}
	}
	return fmt.Errorf("command directory %q is outside allowed roots: %w", dir, ErrUnsafeDirectory)
}

func validateEnv(entries []string, allowed []string) error {
	for _, entry := range entries {
		separator := strings.Index(entry, "=")
		if separator <= 0 {
			return fmt.Errorf("env override %q: %w", entry, ErrUnsafeEnv)
		}
		key := entry[:separator]
		if !isEnvKey(key) || !stringInSlice(key, allowed) {
			return fmt.Errorf("env key %q is not allowlisted: %w", key, ErrUnsafeEnv)
		}
	}
	return nil
}

func validateExecutablePath(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat executable %q: %w", path, ErrInvalidExecutable)
	}
	if info.IsDir() || info.Mode()&0111 == 0 {
		return fmt.Errorf("executable path %q is not executable file: %w", path, ErrInvalidExecutable)
	}
	return nil
}

func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("absolute path %q: %w", path, ErrUnsafeDirectory)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", path, ErrUnsafeDirectory)
	}
	return resolved, nil
}

func isWithinRoot(path string, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func isShellInvocation(executable string, args []string) bool {
	name := filepath.Base(strings.ToLower(executable))
	if name != "sh" && name != "bash" && name != "cmd" {
		return false
	}
	if len(args) == 0 {
		return false
	}
	first := strings.ToLower(args[0])
	return first == "-c" || first == "/c"
}

func isAllowedExecutable(executable string, allowed []string) bool {
	if len(allowed) == 0 {
		return executable == "npm"
	}
	return stringInSlice(executable, allowed)
}

func stringInSlice(value string, values []string) bool {
	for _, candidate := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func hasPathSeparator(value string) bool {
	return strings.ContainsAny(value, `/\`)
}

func containsControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}

func isEnvKey(key string) bool {
	for index, r := range key {
		if index == 0 && (r >= '0' && r <= '9') {
			return false
		}
		if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return key != ""
}
