package pm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAlternativeManagersBuildCompleteCommandMatrix(t *testing.T) {
	project := NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager PackageManager
		build   func(PackageManager) CommandSpec
		want    string
		kind    CommandKind
		risk    RiskLevel
	}{
		{name: "pnpm install", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Install(project) }, want: "pnpm install", kind: CommandKindInstall, risk: RiskLevelMedium},
		{name: "pnpm add", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Add(project, NewDependencySpec("react@18")) }, want: "pnpm add react@18", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "pnpm add dev", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.AddDev(project, NewDependencySpec("tsx")) }, want: "pnpm add --save-dev tsx", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "pnpm add optional", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec {
			return manager.AddOptional(project, NewDependencySpec("fsevents"))
		}, want: "pnpm add --save-optional fsevents", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "pnpm remove", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Remove(project, NewPackageName("react")) }, want: "pnpm remove react", kind: CommandKindRemove, risk: RiskLevelHigh},
		{name: "pnpm update one", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Update(project, NewPackageName("react")) }, want: "pnpm update react", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "pnpm update all", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.UpdateAll(project) }, want: "pnpm update", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "pnpm run script", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec {
			return manager.RunScript(project, NewScriptName("test"), []string{"--watch"})
		}, want: "pnpm run test -- --watch", kind: CommandKindRunScript, risk: RiskLevelMedium},
		{name: "pnpm pack", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Pack(project) }, want: "pnpm pack", kind: CommandKindPack, risk: RiskLevelLow},
		{name: "pnpm publish", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Publish(project, PublishOptions{}) }, want: "pnpm publish", kind: CommandKindPublish, risk: RiskLevelHigh},
		{name: "pnpm audit", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Audit(project, AuditOptions{}) }, want: "pnpm audit --json", kind: CommandKindAudit, risk: RiskLevelLow},

		{name: "modern yarn install", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Install(project) }, want: "yarn install", kind: CommandKindInstall, risk: RiskLevelMedium},
		{name: "modern yarn add", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Add(project, NewDependencySpec("react@18")) }, want: "yarn add react@18", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "modern yarn add dev", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.AddDev(project, NewDependencySpec("tsx")) }, want: "yarn add --dev tsx", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "modern yarn add optional", manager: NewYarn(), build: func(manager PackageManager) CommandSpec {
			return manager.AddOptional(project, NewDependencySpec("fsevents"))
		}, want: "yarn add --optional fsevents", kind: CommandKindAdd, risk: RiskLevelMedium},
		{name: "modern yarn remove", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Remove(project, NewPackageName("react")) }, want: "yarn remove react", kind: CommandKindRemove, risk: RiskLevelHigh},
		{name: "modern yarn update one", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Update(project, NewPackageName("react")) }, want: "yarn up react", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "modern yarn update all", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.UpdateAll(project) }, want: "yarn up", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "modern yarn run script", manager: NewYarn(), build: func(manager PackageManager) CommandSpec {
			return manager.RunScript(project, NewScriptName("test"), []string{"--watch"})
		}, want: "yarn run test --watch", kind: CommandKindRunScript, risk: RiskLevelMedium},
		{name: "modern yarn pack", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Pack(project) }, want: "yarn pack", kind: CommandKindPack, risk: RiskLevelLow},
		{name: "modern yarn publish", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Publish(project, PublishOptions{}) }, want: "yarn npm publish", kind: CommandKindPublish, risk: RiskLevelHigh},
		{name: "modern yarn audit", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Audit(project, AuditOptions{}) }, want: "yarn npm audit --json", kind: CommandKindAudit, risk: RiskLevelLow},

		{name: "classic yarn update one", manager: NewYarnClassic(), build: func(manager PackageManager) CommandSpec { return manager.Update(project, NewPackageName("react")) }, want: "yarn upgrade react", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "classic yarn update all", manager: NewYarnClassic(), build: func(manager PackageManager) CommandSpec { return manager.UpdateAll(project) }, want: "yarn upgrade", kind: CommandKindUpdate, risk: RiskLevelMedium},
		{name: "classic yarn publish", manager: NewYarnClassic(), build: func(manager PackageManager) CommandSpec { return manager.Publish(project, PublishOptions{}) }, want: "yarn publish", kind: CommandKindPublish, risk: RiskLevelHigh},
		{name: "classic yarn audit", manager: NewYarnClassic(), build: func(manager PackageManager) CommandSpec { return manager.Audit(project, AuditOptions{}) }, want: "yarn audit --json", kind: CommandKindAudit, risk: RiskLevelLow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := tt.build(tt.manager)
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, project.Dir(), spec.Dir)
			assert.Equal(t, tt.kind, spec.Kind)
			assert.Equal(t, tt.risk, spec.Risk)
			assert.Equal(t, tt.manager.DisplayName(), spec.Executable)
		})
	}
}

func TestAlternativeManagerMetadata(t *testing.T) {
	tests := []struct {
		manager PackageManager
		id      ManagerID
		name    string
	}{
		{manager: NewPNPM(), id: ManagerIDPNPM, name: "pnpm"},
		{manager: NewYarn(), id: ManagerIDYarn, name: "yarn"},
		{manager: NewYarnClassic(), id: ManagerIDYarn, name: "yarn"},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.id, tt.manager.ID())
		assert.Equal(t, tt.name, tt.manager.DisplayName())
	}
}
