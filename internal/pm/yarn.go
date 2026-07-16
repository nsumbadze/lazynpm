package pm

const yarnExecutable = "yarn"

type yarnManager struct {
	modern bool
}

func NewYarn() PackageManager        { return yarnManager{modern: true} }
func NewYarnClassic() PackageManager { return yarnManager{modern: false} }

func (yarnManager) ID() ManagerID       { return ManagerIDYarn }
func (yarnManager) DisplayName() string { return "yarn" }

func (manager yarnManager) Install(project ProjectRef) CommandSpec {
	return manager.spec(project, CommandKindInstall, RiskLevelMedium, "install")
}

func (manager yarnManager) Add(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", dependency.String())
}

func (manager yarnManager) AddDev(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", "--dev", dependency.String())
}

func (manager yarnManager) AddOptional(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, CommandKindAdd, RiskLevelMedium, "add", "--optional", dependency.String())
}

func (manager yarnManager) Remove(project ProjectRef, name PackageName) CommandSpec {
	return manager.spec(project, CommandKindRemove, RiskLevelHigh, "remove", name.String())
}

func (manager yarnManager) Update(project ProjectRef, name PackageName) CommandSpec {
	command := "up"
	if !manager.modern {
		command = "upgrade"
	}
	return manager.spec(project, CommandKindUpdate, RiskLevelMedium, command, name.String())
}

func (manager yarnManager) UpdateAll(project ProjectRef) CommandSpec {
	command := "up"
	if !manager.modern {
		command = "upgrade"
	}
	return manager.spec(project, CommandKindUpdate, RiskLevelMedium, command)
}

func (manager yarnManager) RunScript(project ProjectRef, script ScriptName, extraArgs []string) CommandSpec {
	args := []string{"run", script.String()}
	if len(extraArgs) > 0 {
		args = append(args, extraArgs...)
	}
	return manager.spec(project, CommandKindRunScript, RiskLevelMedium, args...)
}

func (manager yarnManager) Pack(project ProjectRef) CommandSpec {
	return manager.spec(project, CommandKindPack, RiskLevelLow, "pack")
}

func (manager yarnManager) Publish(project ProjectRef, _ PublishOptions) CommandSpec {
	if manager.modern {
		return manager.spec(project, CommandKindPublish, RiskLevelHigh, "npm", "publish")
	}
	return manager.spec(project, CommandKindPublish, RiskLevelHigh, "publish")
}

func (manager yarnManager) Audit(project ProjectRef, _ AuditOptions) CommandSpec {
	if manager.modern {
		return manager.spec(project, CommandKindAudit, RiskLevelLow, "npm", "audit", "--json")
	}
	return manager.spec(project, CommandKindAudit, RiskLevelLow, "audit", "--json")
}

func (yarnManager) spec(project ProjectRef, kind CommandKind, risk RiskLevel, args ...string) CommandSpec {
	return CommandSpec{Executable: yarnExecutable, Args: args, Dir: project.Dir(), Kind: kind, Risk: risk, Preview: preview(yarnExecutable, args)}
}
