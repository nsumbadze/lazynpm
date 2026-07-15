package execsafe

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazynpm/internal/pm"
)

const maxPackageNameLength = 214

func ValidatePackageName(raw string) (pm.PackageName, error) {
	if err := validatePackageName(raw); err != nil {
		return pm.PackageName{}, fmt.Errorf("package name %q: %w", raw, ErrInvalidPackageName)
	}
	return pm.NewPackageName(raw), nil
}

func ValidateDependencySpec(raw string) (pm.DependencySpec, error) {
	if err := validateDependencySpec(raw); err != nil {
		return pm.DependencySpec{}, fmt.Errorf("dependency spec %q: %w", raw, ErrInvalidDependencySpec)
	}
	return pm.NewDependencySpec(raw), nil
}

func validateDependencySpec(raw string) error {
	if hasUnsafeDependencyText(raw) || strings.Contains(raw, ":") || strings.HasSuffix(raw, ".tgz") {
		return ErrInvalidDependencySpec
	}

	name, version, err := splitDependencySpec(raw)
	if err != nil {
		return err
	}
	if err := validatePackageName(name); err != nil {
		return err
	}
	if version == "" && !strings.HasSuffix(raw, "@") {
		return nil
	}
	return validateDependencyVersion(version)
}

func validateDependencyVersion(version string) error {
	if version == "" || strings.ContainsAny(version, `/\@`) || hasUnsafeDependencyText(version) {
		return ErrInvalidDependencySpec
	}
	if strings.Contains(version, ">") && (!strings.HasPrefix(version, ">=") || strings.Count(version, ">") != 1) {
		return ErrInvalidDependencySpec
	}
	for _, r := range version {
		if !isVersionRune(r) {
			return ErrInvalidDependencySpec
		}
	}
	return nil
}

func splitDependencySpec(raw string) (string, string, error) {
	if strings.HasPrefix(raw, "@") {
		slash := strings.Index(raw, "/")
		if slash < 0 {
			return "", "", ErrInvalidDependencySpec
		}
		versionAt := strings.Index(raw[slash+1:], "@")
		if versionAt < 0 {
			return raw, "", nil
		}
		separator := slash + 1 + versionAt
		return raw[:separator], raw[separator+1:], nil
	}

	if strings.Count(raw, "@") > 1 {
		return "", "", ErrInvalidDependencySpec
	}
	separator := strings.Index(raw, "@")
	if separator < 0 {
		return raw, "", nil
	}
	return raw[:separator], raw[separator+1:], nil
}

func validatePackageName(raw string) error {
	if hasUnsafeRegistryText(raw) || len(raw) > maxPackageNameLength || strings.Contains(raw, "@npm:") {
		return ErrInvalidPackageName
	}
	if strings.Contains(raw, "@") && !strings.HasPrefix(raw, "@") {
		return ErrInvalidPackageName
	}
	if strings.HasPrefix(raw, "@") {
		return validateScopedPackageName(raw)
	}
	if strings.ContainsAny(raw, `/\`) {
		return ErrInvalidPackageName
	}
	return validatePackageSegment(raw)
}

func validateScopedPackageName(raw string) error {
	parts := strings.Split(raw, "/")
	if len(parts) != 2 || !strings.HasPrefix(parts[0], "@") {
		return ErrInvalidPackageName
	}
	scope := strings.TrimPrefix(parts[0], "@")
	if scope == "" || parts[1] == "" {
		return ErrInvalidPackageName
	}
	if err := validatePackageSegment(scope); err != nil {
		return err
	}
	return validatePackageSegment(parts[1])
}

func validatePackageSegment(segment string) error {
	if segment == "" || strings.HasPrefix(segment, ".") || strings.HasPrefix(segment, "_") {
		return ErrInvalidPackageName
	}
	for _, r := range segment {
		if !isPackageRune(r) {
			return ErrInvalidPackageName
		}
	}
	return nil
}

func hasUnsafeRegistryText(raw string) bool {
	if raw == "" || raw != strings.TrimSpace(raw) || containsPathTraversal(raw) {
		return true
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(";&|$`<>", r) {
			return true
		}
	}
	return false
}

func hasUnsafeDependencyText(raw string) bool {
	if raw == "" || raw != strings.TrimSpace(raw) || containsPathTraversal(raw) {
		return true
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(";&|$`<", r) {
			return true
		}
	}
	return false
}

func containsPathTraversal(raw string) bool {
	return raw == ".." || strings.HasPrefix(raw, "../") || strings.HasPrefix(raw, `..\`) ||
		strings.Contains(raw, "/../") || strings.Contains(raw, `\..\`) ||
		strings.HasSuffix(raw, "/..") || strings.HasSuffix(raw, `\..`)
}

func isPackageRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' || r == '~'
}

func isVersionRune(r rune) bool {
	return isPackageRune(r) || r >= 'A' && r <= 'Z' || r == '+' || r == '^' || r == '*' || r == '=' || r == '>'
}
