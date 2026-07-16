package gui

import (
	"testing"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/stretchr/testify/assert"
)

func TestAddDependencySpecUsesManagerSpecificDependencyKinds(t *testing.T) {
	project := pm.NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager pm.PackageManager
		kind    string
		want    string
	}{
		{name: "npm production", manager: pm.NewNPM(), kind: "prod", want: "npm install react"},
		{name: "npm development", manager: pm.NewNPM(), kind: "dev", want: "npm install --save-dev react"},
		{name: "npm optional", manager: pm.NewNPM(), kind: "optional", want: "npm install --save-optional react"},
		{name: "pnpm production", manager: pm.NewPNPM(), kind: "prod", want: "pnpm add react"},
		{name: "pnpm development", manager: pm.NewPNPM(), kind: "dev", want: "pnpm add --save-dev react"},
		{name: "pnpm optional", manager: pm.NewPNPM(), kind: "optional", want: "pnpm add --save-optional react"},
		{name: "yarn production", manager: pm.NewYarn(), kind: "prod", want: "yarn add react"},
		{name: "yarn development", manager: pm.NewYarn(), kind: "dev", want: "yarn add --dev react"},
		{name: "yarn optional", manager: pm.NewYarn(), kind: "optional", want: "yarn add --optional react"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := addDependencySpec(tt.manager, project, tt.kind, pm.NewDependencySpec("react"))
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, project.Dir(), spec.Dir)
		})
	}
}

func TestLinkPackageSpecBuildsTypedLinkAndUnlinkCommands(t *testing.T) {
	project := pm.NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager pm.PackageManager
		target  string
		linked  bool
		want    string
		kind    pm.CommandKind
		risk    pm.RiskLevel
	}{
		{name: "npm local path", manager: pm.NewNPM(), target: "/workspace/lib", want: "npm link /workspace/lib", kind: pm.CommandKindAdd, risk: pm.RiskLevelMedium},
		{name: "pnpm package name", manager: pm.NewPNPM(), target: "shared-lib", want: "pnpm link shared-lib", kind: pm.CommandKindAdd, risk: pm.RiskLevelMedium},
		{name: "yarn unlink", manager: pm.NewYarn(), linked: true, want: "yarn unlink shared-lib", kind: pm.CommandKindRemove, risk: pm.RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := linkPackageSpec(tt.manager, project, "shared-lib", tt.target, tt.linked)
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, tt.kind, spec.Kind)
			assert.Equal(t, tt.risk, spec.Risk)
			assert.Equal(t, project.Dir(), spec.Dir)
		})
	}
}

func TestGlobalLinkPackageSpecHandlesPnpmGlobalOperations(t *testing.T) {
	project := pm.NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager pm.PackageManager
		linked  bool
		want    string
	}{
		{name: "npm link", manager: pm.NewNPM(), want: "npm link"},
		{name: "npm unlink", manager: pm.NewNPM(), linked: true, want: "npm unlink"},
		{name: "pnpm global add", manager: pm.NewPNPM(), want: "pnpm add --global ."},
		{name: "pnpm global remove", manager: pm.NewPNPM(), linked: true, want: "pnpm remove --global shared-lib"},
		{name: "yarn link", manager: pm.NewYarn(), want: "yarn link"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := globalLinkPackageSpec(tt.manager, project, "shared-lib", tt.linked)
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, project.Dir(), spec.Dir)
		})
	}
}

func TestPublishPackageSpecBuildsTargetAccessAndTagArguments(t *testing.T) {
	project := pm.NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager pm.PackageManager
		target  string
		access  string
		tag     string
		want    string
	}{
		{name: "npm package", manager: pm.NewNPM(), access: "public", tag: "next", want: "npm publish --access public --tag next"},
		{name: "pnpm tarball", manager: pm.NewPNPM(), target: "shared-lib.tgz", access: "restricted", tag: "beta", want: "pnpm publish shared-lib.tgz --access restricted --tag beta"},
		{name: "modern yarn package", manager: pm.NewYarn(), access: "public", tag: "latest", want: "yarn npm publish --access public --tag latest"},
		{name: "classic yarn tarball", manager: pm.NewYarnClassic(), target: "shared-lib.tgz", want: "yarn publish shared-lib.tgz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := publishPackageSpec(tt.manager, project, tt.target, tt.access, tt.tag)
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, pm.CommandKindPublish, spec.Kind)
			assert.Equal(t, pm.RiskLevelHigh, spec.Risk)
			assert.Equal(t, project.Dir(), spec.Dir)
		})
	}
}
