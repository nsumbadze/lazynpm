package execsafe

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/stretchr/testify/assert"
)

func TestValidateCommandSpec_acceptsNpmAddDevSpec_whenDependencyFollowsSaveDevFlag(t *testing.T) {
	// Given: a typed npm dev dependency add command spec.
	root := t.TempDir()
	fakePathExecutable(t, "npm")
	spec := pm.NewNPM().AddDev(pm.NewProjectRef(root), pm.NewDependencySpec("typescript@^5"))

	// When: command spec validation parses add flags before the dependency spec.
	got, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}, AllowedRoots: []string{root}})

	// Then: the dependency after --save-dev is validated without treating the flag as the dependency.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, spec, got.Spec)
	assert.Equal(t, RiskCategoryLifecycle, got.Risk.Category)
}

func TestValidateCommandSpec_rejectsNpmAddDevSpec_whenDependencyAfterFlagIsUnsafe(t *testing.T) {
	// Given: an npm dev dependency add command with unsafe text after the recognized flag.
	fakePathExecutable(t, "npm")
	spec := pm.CommandSpec{
		Executable: "npm",
		Args:       []string{"install", "--save-dev", "../pkg"},
		Kind:       pm.CommandKindAdd,
		Risk:       pm.RiskLevelMedium,
	}

	// When: command spec validation parses add flags before the dependency spec.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: the unsafe dependency token is rejected instead of being hidden behind --save-dev.
	assert.True(t, errors.Is(err, ErrInvalidDependencySpec))
}

func TestValidateCommandSpec_rejectsNpmAddSpec_whenUnknownFlagPrecedesDependency(t *testing.T) {
	// Given: an npm add command with a flag the current adapter does not emit.
	fakePathExecutable(t, "npm")
	spec := pm.CommandSpec{
		Executable: "npm",
		Args:       []string{"install", "--global", "typescript@^5"},
		Kind:       pm.CommandKindAdd,
		Risk:       pm.RiskLevelMedium,
	}

	// When: command spec validation parses add arguments.
	_, err := ValidateCommandSpec(spec, CommandPolicy{AllowedExecutables: []string{"npm"}})

	// Then: unrecognized flags are rejected instead of being mistaken for dependency specs.
	assert.True(t, errors.Is(err, ErrInvalidDependencySpec))
}
