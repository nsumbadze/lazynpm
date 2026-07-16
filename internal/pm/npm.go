package pm

import "strings"

const npmExecutable = "npm"

type npmManager struct{}

type commandRequest struct {
	kind CommandKind
	risk RiskLevel
	args []string
}

func NewNPM() PackageManager {
	return npmManager{}
}

func (npmManager) ID() ManagerID {
	return ManagerID("npm")
}

func (npmManager) DisplayName() string {
	return "npm"
}

func (manager npmManager) Install(project ProjectRef) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindInstall,
		risk: RiskLevelMedium,
		args: []string{"install"},
	})
}

func (manager npmManager) Add(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindAdd,
		risk: RiskLevelMedium,
		args: []string{"install", dependency.String()},
	})
}

func (manager npmManager) AddDev(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindAdd,
		risk: RiskLevelMedium,
		args: []string{"install", "--save-dev", dependency.String()},
	})
}

func (manager npmManager) AddOptional(project ProjectRef, dependency DependencySpec) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindAdd,
		risk: RiskLevelMedium,
		args: []string{"install", "--save-optional", dependency.String()},
	})
}

func (manager npmManager) Remove(project ProjectRef, name PackageName) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindRemove,
		risk: RiskLevelHigh,
		args: []string{"uninstall", name.String()},
	})
}

func (manager npmManager) Update(project ProjectRef, name PackageName) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindUpdate,
		risk: RiskLevelMedium,
		args: []string{"update", name.String()},
	})
}

func (manager npmManager) UpdateAll(project ProjectRef) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindUpdate,
		risk: RiskLevelMedium,
		args: []string{"update"},
	})
}

func (manager npmManager) RunScript(project ProjectRef, script ScriptName, extraArgs []string) CommandSpec {
	args := []string{"run", script.String()}
	if len(extraArgs) > 0 {
		args = append(args, "--")
		args = append(args, extraArgs...)
	}
	return manager.spec(project, commandRequest{
		kind: CommandKindRunScript,
		risk: RiskLevelMedium,
		args: args,
	})
}

func (manager npmManager) Pack(project ProjectRef) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindPack,
		risk: RiskLevelLow,
		args: []string{"pack"},
	})
}

func (manager npmManager) Publish(project ProjectRef, _ PublishOptions) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindPublish,
		risk: RiskLevelHigh,
		args: []string{"publish"},
	})
}

func (manager npmManager) Audit(project ProjectRef, _ AuditOptions) CommandSpec {
	return manager.spec(project, commandRequest{
		kind: CommandKindAudit,
		risk: RiskLevelLow,
		args: []string{"audit", "--json"},
	})
}

func (npmManager) spec(project ProjectRef, request commandRequest) CommandSpec {
	return CommandSpec{
		Executable: npmExecutable,
		Args:       request.args,
		Dir:        project.Dir(),
		Kind:       request.kind,
		Risk:       request.risk,
		Preview:    preview(npmExecutable, request.args),
	}
}

func preview(executable string, args []string) string {
	tokens := make([]string, 0, len(args)+1)
	tokens = append(tokens, executable)
	tokens = append(tokens, args...)
	return strings.Join(tokens, " ")
}
