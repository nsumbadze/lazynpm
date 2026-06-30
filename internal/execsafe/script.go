package execsafe

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/jesseduffield/lazynpm/internal/pm"
)

func ValidateScriptName(raw string) (pm.ScriptName, error) {
	if err := validateScriptName(raw); err != nil {
		return pm.ScriptName{}, fmt.Errorf("script name %q: %w", raw, ErrInvalidScriptName)
	}
	return pm.NewScriptName(raw), nil
}

func validateScriptName(raw string) error {
	if raw == "" || raw != strings.TrimSpace(raw) || strings.HasPrefix(raw, "-") || containsPathTraversal(raw) {
		return ErrInvalidScriptName
	}
	for _, r := range raw {
		if unicode.IsControl(r) || strings.ContainsRune(";&|$`<>", r) {
			return ErrInvalidScriptName
		}
	}
	return nil
}
