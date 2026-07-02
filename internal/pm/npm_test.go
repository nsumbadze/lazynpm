package pm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNPM_CommandSpecs_returnArgvTokens(t *testing.T) {
	tests := []struct {
		name  string
		build func(PackageManager, ProjectRef) CommandSpec
		want  CommandSpec
	}{
		{
			name: "install uses npm install without package argument",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Install(project)
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"install"},
				Dir:        "/workspace/app",
				Kind:       CommandKindInstall,
				Risk:       RiskLevelMedium,
				Preview:    "npm install",
			},
		},
		{
			name: "add production dependency keeps dependency spec as one argv token",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Add(project, NewDependencySpec("react@18"))
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"install", "react@18"},
				Dir:        "/workspace/app",
				Kind:       CommandKindAdd,
				Risk:       RiskLevelMedium,
				Preview:    "npm install react@18",
			},
		},
		{
			name: "add dev dependency uses save dev flag before dependency spec",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.AddDev(project, NewDependencySpec("typescript@^5"))
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"install", "--save-dev", "typescript@^5"},
				Dir:        "/workspace/app",
				Kind:       CommandKindAdd,
				Risk:       RiskLevelMedium,
				Preview:    "npm install --save-dev typescript@^5",
			},
		},
		{
			name: "remove uses package name token",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Remove(project, NewPackageName("@types/node"))
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"uninstall", "@types/node"},
				Dir:        "/workspace/app",
				Kind:       CommandKindRemove,
				Risk:       RiskLevelHigh,
				Preview:    "npm uninstall @types/node",
			},
		},
		{
			name: "update uses package name token",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Update(project, NewPackageName("left-pad"))
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"update", "left-pad"},
				Dir:        "/workspace/app",
				Kind:       CommandKindUpdate,
				Risk:       RiskLevelMedium,
				Preview:    "npm update left-pad",
			},
		},
		{
			name: "run script uses script name token",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.RunScript(project, NewScriptName("build"), nil)
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"run", "build"},
				Dir:        "/workspace/app",
				Kind:       CommandKindRunScript,
				Risk:       RiskLevelMedium,
				Preview:    "npm run build",
			},
		},
		{
			name: "pack uses npm pack",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Pack(project)
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"pack"},
				Dir:        "/workspace/app",
				Kind:       CommandKindPack,
				Risk:       RiskLevelLow,
				Preview:    "npm pack",
			},
		},
		{
			name: "publish uses npm publish",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Publish(project, PublishOptions{})
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"publish"},
				Dir:        "/workspace/app",
				Kind:       CommandKindPublish,
				Risk:       RiskLevelHigh,
				Preview:    "npm publish",
			},
		},
		{
			name: "audit defaults to json output",
			build: func(manager PackageManager, project ProjectRef) CommandSpec {
				return manager.Audit(project, AuditOptions{})
			},
			want: CommandSpec{
				Executable: "npm",
				Args:       []string{"audit", "--json"},
				Dir:        "/workspace/app",
				Kind:       CommandKindAudit,
				Risk:       RiskLevelLow,
				Preview:    "npm audit --json",
			},
		},
	}

	manager := NewNPM()
	project := NewProjectRef("/workspace/app")

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Given: a typed npm package manager and project reference.

			// When: the operation builds its command spec.
			got := tt.build(manager, project)

			// Then: the spec contains executable plus argv tokens, never a shell string.
			assert.Equal(t, tt.want, got)
			assert.Equal(t, previewFromTokens(got.Executable, got.Args), got.Preview)
			assert.NotContains(t, []string{"sh", "bash", "cmd", "powershell"}, got.Executable)
		})
	}
}

func previewFromTokens(executable string, args []string) string {
	tokens := make([]string, 0, len(args)+1)
	tokens = append(tokens, executable)
	tokens = append(tokens, args...)
	return strings.Join(tokens, " ")
}

func TestNPM_Metadata_identifiesNPM(t *testing.T) {
	// Given: an npm adapter.
	manager := NewNPM()

	// When: metadata is requested.
	id := manager.ID()
	name := manager.DisplayName()

	// Then: npm is identified without package-manager detection.
	assert.Equal(t, ManagerID("npm"), id)
	assert.Equal(t, "npm", name)
}
