package gui

import (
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
