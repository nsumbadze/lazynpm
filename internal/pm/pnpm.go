package pm

const pnpmExecutable = "pnpm"

type pnpmManager struct{}

func NewPNPM() PackageManager { return pnpmManager{} }

func (pnpmManager) ID() ManagerID       { return ManagerIDPNPM }
func (pnpmManager) DisplayName() string { return "pnpm" }

func (manager pnpmManager) Install(project ProjectRef) CommandSpec {
	return manager.spec(project, CommandKindInstall, RiskLevelMedium, "install")
}

func (manager pnpmManager) Add(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", dependency.String())
}

func (manager pnpmManager) AddDev(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", "--save-dev", dependency.String())
}

func (manager pnpmManager) AddOptional(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", "--save-optional", dependency.String())
}

func (manager pnpmManager) Remove(project ProjectRef, name PackageName) CommandSpec {
	return manager.spec(project, CommandKindRemove, RiskLevelHigh, "remove", name.String())
}

func (manager pnpmManager) Update(project ProjectRef, name PackageName) CommandSpec {
	return manager.spec(project, CommandKindUpdate, RiskLevelMedium, "update", name.String())
}

func (manager pnpmManager) UpdateAll(project ProjectRef) CommandSpec {
	return manager.spec(project, CommandKindUpdate, RiskLevelMedium, "update")
}

func (manager pnpmManager) RunScript(project ProjectRef, script ScriptName, extraArgs []string) CommandSpec {
	args := []string{"run", script.String()}
	if len(extraArgs) > 0 {
		args = append(args, "--")
		args = append(args, extraArgs...)
	}
	return manager.spec(project, CommandKindRunScript, RiskLevelMedium, args...)
}

func (manager pnpmManager) Pack(project ProjectRef) CommandSpec {
	return manager.spec(project, CommandKindPack, RiskLevelLow, "pack")
}

func (manager pnpmManager) Publish(project ProjectRef, _ PublishOptions) CommandSpec {
	return manager.spec(project, CommandKindPublish, RiskLevelHigh, "publish")
}

func (manager pnpmManager) Audit(project ProjectRef, _ AuditOptions) CommandSpec {
	return manager.spec(project, CommandKindAudit, RiskLevelLow, "audit", "--json")
}

func (pnpmManager) spec(project ProjectRef, kind CommandKind, risk RiskLevel, args ...string) CommandSpec {
	return CommandSpec{Executable: pnpmExecutable, Args: args, Dir: project.Dir(), Kind: kind, Risk: risk, Preview: preview(pnpmExecutable, args)}
}
