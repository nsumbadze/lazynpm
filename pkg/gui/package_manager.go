package gui

import (
	"strings"

	"github.com/jesseduffield/lazynpm/internal/pm"
)

func (gui *Gui) packageManagerFor(projectPath string) (pm.PackageManager, pm.ProjectRef, error) {
	manager, err := gui.NpmManager.ManagerForProject(projectPath)
	return manager, pm.NewProjectRef(projectPath), err
}

func addDependencySpec(manager pm.PackageManager, project pm.ProjectRef, kind string, dependency pm.DependencySpec) pm.CommandSpec {
	switch kind {
	case "dev":
		return manager.AddDev(project, dependency)
	case "optional":
		return manager.AddOptional(project, dependency)
	default:
		return manager.Add(project, dependency)
	}
}

func linkPackageSpec(manager pm.PackageManager, project pm.ProjectRef, packageName, target string, linked bool) pm.CommandSpec {
	args := []string{"link", target}
	kind := pm.CommandKindAdd
	risk := pm.RiskLevelMedium
	if linked {
		args = []string{"unlink", packageName}
		kind = pm.CommandKindRemove
		risk = pm.RiskLevelHigh
	}
	return guiCommandSpec(manager, project, args, kind, risk)
}

func globalLinkPackageSpec(manager pm.PackageManager, project pm.ProjectRef, packageName string, linked bool) pm.CommandSpec {
	args := []string{"link"}
	kind := pm.CommandKindAdd
	risk := pm.RiskLevelMedium
	if manager.ID() == pm.ManagerIDPNPM {
		args = []string{"add", "--global", "."}
		if linked {
			args = []string{"remove", "--global", packageName}
		}
	} else if linked {
		args = []string{"unlink"}
	}
	if linked {
		kind = pm.CommandKindRemove
		risk = pm.RiskLevelHigh
	}
	return guiCommandSpec(manager, project, args, kind, risk)
}

func publishPackageSpec(manager pm.PackageManager, project pm.ProjectRef, target, access, tag string) pm.CommandSpec {
	spec := manager.Publish(project, pm.PublishOptions{})
	if target != "" {
		spec.Args = append(spec.Args, target)
	}
	if access != "" {
		spec.Args = append(spec.Args, "--access", access)
	}
	if tag != "" {
		spec.Args = append(spec.Args, "--tag", tag)
	}
	spec.Preview = strings.Join(append([]string{spec.Executable}, spec.Args...), " ")
	return spec
}

func guiCommandSpec(manager pm.PackageManager, project pm.ProjectRef, args []string, kind pm.CommandKind, risk pm.RiskLevel) pm.CommandSpec {
	return pm.CommandSpec{
		Executable: manager.DisplayName(),
		Args:       args,
		Dir:        project.Dir(),
		Kind:       kind,
		Risk:       risk,
		Preview:    strings.Join(append([]string{manager.DisplayName()}, args...), " "),
	}
}
