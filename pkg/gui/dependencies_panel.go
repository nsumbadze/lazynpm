package gui

import (
	"fmt"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/gui/presentation"
	"github.com/jesseduffield/lazynpm/pkg/utils"
)

// list panel functions

func (gui *Gui) getSelectedDependency() *commands.Dependency {
	if len(gui.State.Deps) == 0 {
		return nil
	}
	return gui.State.Deps[gui.State.Panels.Deps.SelectedLine]
}

func (gui *Gui) handleDepSelect(g *gocui.Gui, v *gocui.View) error {
	dep := gui.getSelectedDependency()
	if dep == nil {
		gui.printToMain(gui.Tr.SLocalize("NoDependencies"))
		return nil
	}
	if dep.PackageConfig != nil {
		summary := presentation.PackageSummary(*dep.PackageConfig)
		summary = fmt.Sprintf("%s\nConstraint: %s", summary, utils.ColoredString(dep.Constraint, color.FgMagenta))
		if dep.WantedVersion != "" {
			summary = fmt.Sprintf("%s\nWanted: %s", summary, utils.ColoredString(dep.WantedVersion, color.FgGreen))
		}
		if dep.LatestVersion != "" {
			summary = fmt.Sprintf("%s\nLatest: %s", summary, utils.ColoredString(dep.LatestVersion, color.FgYellow))
		}
		summary = fmt.Sprintf("%s\nType: %s", summary, utils.ColoredString(dep.KindKey(), presentation.KindColor(dep.Kind)))
		if dep.Linked() {
			summary = fmt.Sprintf("%s\nLinked to: %s", summary, utils.ColoredString(dep.LinkPath, color.FgCyan))
		}
		gui.renderString("secondary", summary)
	} else {
		gui.renderString("secondary", "dependency not present in node_modules")
	}
	gui.activateContextView(dep.ID())
	return nil
}

// linkPathMap returns the set of link paths of the current package's dependencies
func (gui *Gui) linkPathMap() map[string]bool {
	linkPathMap := map[string]bool{}
	for _, dep := range gui.State.Deps {
		if dep.Linked() {
			linkPathMap[dep.LinkPath] = true
		}
	}
	return linkPathMap
}

func (gui *Gui) handleDepInstall(dep *commands.Dependency) error {
	manager, project, err := gui.packageManagerFor(dep.ParentPackagePath)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.Add(project, pm.NewDependencySpec(dep.Name)), dep.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleDepUpdate(dep *commands.Dependency) error {
	manager, project, err := gui.packageManagerFor(dep.ParentPackagePath)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.Update(project, pm.NewPackageName(dep.Name)), dep.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleOpenDepPackageConfig(dep *commands.Dependency) error {
	if dep.PackageConfig == nil {
		return gui.createErrorPanel("dependency not in node_modules")
	}

	return gui.openFile(dep.ConfigPath())
}

func (gui *Gui) handleDepUninstall(dep *commands.Dependency) error {
	manager, project, err := gui.packageManagerFor(dep.ParentPackagePath)
	if err != nil {
		return err
	}
	removeSpec := manager.Remove(project, pm.NewPackageName(dep.Name))
	menuItems := []*menuItem{{
		displayStrings: []string{"uninstall and save", utils.ColoredString(removeSpec.Preview, color.FgYellow)},
		onPress: func() error {
			return gui.newMainCommandSpec(removeSpec, dep.ID(), newMainCommandOptions{})
		},
	}}
	if manager.ID() == pm.ManagerIDNPM && dep.Kind != "peer" {
		removeWithoutSave := removeSpec
		removeWithoutSave.Args = []string{"uninstall", "--no-save", dep.Name}
		removeWithoutSave.Preview = fmt.Sprintf("npm uninstall --no-save %s", dep.Name)
		menuItems = append(menuItems, &menuItem{
			displayStrings: []string{"just uninstall", utils.ColoredString(removeWithoutSave.Preview, color.FgYellow)},
			onPress: func() error {
				return gui.newMainCommandSpec(removeWithoutSave, dep.ID(), newMainCommandOptions{})
			},
		})
	}

	return gui.createMenu("Uninstall dependency", menuItems, createMenuOptions{showCancel: true})
}

func (gui *Gui) selectedDepID() string {
	selectedDep := gui.getSelectedDependency()
	if selectedDep == nil {
		return ""
	}

	return selectedDep.ID()
}

func (gui *Gui) wrappedDependencyHandler(f func(*commands.Dependency) error) func(*gocui.Gui, *gocui.View) error {
	return gui.wrappedHandler(func() error {
		dep := gui.getSelectedDependency()
		if dep == nil {
			return nil
		}

		return gui.finalStep(f(dep))
	})
}

func (gui *Gui) handleChangeDepType(dep *commands.Dependency) error {
	manager, project, err := gui.packageManagerFor(dep.ParentPackagePath)
	if err != nil {
		return err
	}
	kindKeyMap := commands.KindKeyMap()
	kindFlags := commands.KindFlags()
	menuItems := make([]*menuItem, 0, len(kindFlags))
	for _, kindFlag := range kindFlags {
		kindFlag := kindFlag
		spec := addDependencySpec(manager, project, kindFlag.Kind, pm.NewDependencySpec(dep.Name))
		menuItems = append(menuItems, &menuItem{
			displayStrings: []string{kindKeyMap[kindFlag.Kind], utils.ColoredString(spec.Preview, color.FgYellow)},
			onPress: func() error {
				return gui.newMainCommandSpec(spec, dep.ID(), newMainCommandOptions{onSuccess: func() {
					for i, newDep := range gui.State.Deps {
						if newDep.Name == dep.Name && newDep.Kind == kindFlag.Kind {
							gui.State.Panels.Deps.SelectedLine = i
							gui.refreshDepsView()
							break
						}
					}
				}})
			},
		})
	}

	return gui.createMenu("Change dependency type", menuItems, createMenuOptions{showCancel: true})
}

// Store the install command against the selected dependency when possible so
// its output appears in the context where the search was opened. Empty projects
// fall back to the current package context.
func (gui *Gui) handleAddDependency() error {
	contextID := gui.selectedDepID()
	if contextID == "" {
		contextID = gui.currentPackage().ID()
	}
	return gui.handleAddDependencyFor(contextID)
}

func (gui *Gui) handleAddDependencyFor(contextID string) error {
	return gui.createMenu("Install dependency to:", gui.dependencyInstallMenuItems(contextID), createMenuOptions{showCancel: true})
}

func (gui *Gui) dependencyInstallMenuItems(contextID string) []*menuItem {
	manager := pm.NewNPM()
	if gui.NpmManager != nil && gui.NpmManager.Manager != nil {
		manager = gui.NpmManager.Manager
	}
	project := pm.NewProjectRef(gui.currentPackage().Path)
	kindKeyMap := commands.KindKeyMap()
	kindFlags := commands.KindFlags()
	menuItems := make([]*menuItem, 0, len(kindFlags))
	for _, kindFlag := range kindFlags {
		kind := kindFlag.Kind
		preview := addDependencySpec(manager, project, kind, pm.NewDependencySpec("<package>")).Preview
		menuItems = append(menuItems, &menuItem{
			displayStrings: []string{kindKeyMap[kind], utils.ColoredString(preview, color.FgYellow)},
			onPress: func() error {
				return gui.createPackageSearchPanel(manager, project, kind, contextID)
			},
		})
	}

	return menuItems
}

func (gui *Gui) handleEditDepConstraint(dep *commands.Dependency) error {
	return gui.createPromptPanel(gui.getDepsView(), "Edit constraint", dep.Constraint, func(input string) error {

		packageConfigPath := filepath.Join(dep.ParentPackagePath, "package.json")
		return gui.finalStep(gui.NpmManager.EditDepConstraint(dep, packageConfigPath, input))
	})
}

func (gui *Gui) refreshDepsView() {
	depsView := gui.getDepsView()
	width, _ := depsView.Size()
	displayStrings := presentation.GetDependencyListDisplayStrings(gui.State.Deps, gui.State.CommandViewMap, width)
	gui.renderDisplayStrings(depsView, displayStrings)
}
