package gui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/go-errors/errors"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/gui/presentation"
	"github.com/jesseduffield/lazynpm/pkg/utils"
)

// list panel functions

func (gui *Gui) getSelectedPackage() *commands.Package {
	if len(gui.State.Packages) == 0 {
		return nil
	}
	return gui.State.Packages[gui.State.Panels.Packages.SelectedLine]
}

func (gui *Gui) activateContextView(viewName string) {
	if gui.State.CommandViewMap[viewName] == nil {
		viewName = "main"
		gui.getMainView().Clear()
	}
	_, _ = gui.g.SetViewOnTop(viewName)
}

func (gui *Gui) printToMain(str string) {
	gui.renderString("main", str)
	_, _ = gui.g.SetViewOnTop("main")
}

func (gui *Gui) handlePackageSelect(g *gocui.Gui, v *gocui.View) error {
	pkg := gui.getSelectedPackage()
	if pkg == nil {
		return nil
	}
	summary := presentation.PackageSummary(pkg.Config)
	summary = fmt.Sprintf("%s\nPath: %s", summary, utils.ColoredString(pkg.Path, color.FgCyan))
	gui.renderString("secondary", summary)
	gui.activateContextView(pkg.ID())
	return nil
}

func (gui *Gui) refreshPackages() error {
	gui.RefreshMutex.Lock()
	defer gui.RefreshMutex.Unlock()

	packagesView := gui.getPackagesView()
	if packagesView == nil {
		// if the filesView hasn't been instantiated yet we just return
		return nil
	}
	if err := gui.refreshStatePackages(); err != nil {
		return err
	}

	gui.refreshListViews()

	return nil
}

func (gui *Gui) refreshListViews() {
	displayStrings := presentation.GetPackageListDisplayStrings(gui.State.Packages, gui.linkPathMap(), gui.State.CommandViewMap)
	gui.renderDisplayStrings(gui.getPackagesView(), displayStrings)

	gui.refreshDepsView()

	displayStrings = presentation.GetScriptListDisplayStrings(gui.getScripts(), gui.State.CommandViewMap)
	gui.renderDisplayStrings(gui.getScriptsView(), displayStrings)

	displayStrings = presentation.GetTarballListDisplayStrings(gui.State.Tarballs, gui.State.CommandViewMap)
	gui.renderDisplayStrings(gui.getTarballsView(), displayStrings)

	gui.refreshStatus()
}

func (gui *Gui) currentPackage() *commands.Package {
	if len(gui.State.Packages) == 0 {
		panic("need at least one package")
	}
	return gui.State.Packages[0]
}

// specific functions

func (gui *Gui) refreshStatePackages() error {
	// get files to stage
	var err error
	recentPackages := gui.Config.GetAppState().RecentPackages
	if len(recentPackages) > 0 {
		if err := gui.NpmManager.ConfigureProject(recentPackages[0]); err != nil {
			return err
		}
	}
	gui.State.Packages, err = gui.NpmManager.GetPackages(recentPackages, gui.State.Packages)
	if err != nil {
		return err
	}

	gui.State.Deps, err = gui.NpmManager.GetDeps(gui.currentPackage(), gui.State.Deps)
	if err != nil {
		return err
	}
	if gui.State.UpdatesPath == gui.currentPackage().Path {
		commands.ApplyAvailableUpdates(gui.State.Deps, gui.State.AvailableUpdates)
	}

	gui.State.Tarballs, err = gui.NpmManager.GetTarballs(gui.currentPackage())
	if err != nil {
		return err
	}

	gui.refreshSelectedLine(&gui.State.Panels.Packages.SelectedLine, len(gui.State.Packages))
	return nil
}

func (gui *Gui) handleCheckoutPackage(pkg *commands.Package) error {
	if err := gui.sendPackageToTop(pkg.Path); err != nil {
		return err
	}

	gui.State.Panels.Packages.SelectedLine = 0
	gui.State.Panels.Deps.SelectedLine = 0
	gui.State.Panels.Scripts.SelectedLine = 0
	gui.State.Panels.Tarballs.SelectedLine = 0

	return nil
}

func (gui *Gui) handleLinkPackage() error {
	// if it's the current package we should globally link it, otherwise we should link it to here
	selectedPkg := gui.getSelectedPackage()
	if selectedPkg == nil {
		return nil
	}

	if selectedPkg == gui.currentPackage() {
		return gui.surfaceError(errors.New("Cannot link a package to itself"))
	}
	manager, _, err := gui.packageManagerFor(gui.currentPackage().Path)
	if err != nil {
		return err
	}
	var args []string
	if gui.linkPathMap()[selectedPkg.Path] {
		args = []string{"unlink", selectedPkg.Config.Name}
	} else {
		if !selectedPkg.LinkedGlobally {
			args = []string{"link", selectedPkg.Path}
		} else {
			args = []string{"link", selectedPkg.Config.Name}
		}
	}
	spec := pm.CommandSpec{
		Executable: manager.DisplayName(),
		Args:       args,
		Dir:        gui.currentPackage().Path,
		Kind:       pm.CommandKindAdd,
		Risk:       pm.RiskLevelMedium,
		Preview:    strings.Join(append([]string{manager.DisplayName()}, args...), " "),
	}
	return gui.newMainCommandSpec(spec, selectedPkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleGlobalLinkPackage(pkg *commands.Package) error {
	if pkg != gui.currentPackage() {
		return gui.surfaceError(errors.New("You can only globally link the current package. Hit space on this package to make it the current package."))
	}

	manager, _, err := gui.packageManagerFor(pkg.Path)
	if err != nil {
		return err
	}
	var args []string
	if manager.ID() == pm.ManagerIDPNPM {
		if pkg.LinkedGlobally {
			args = []string{"remove", "--global", pkg.Config.Name}
		} else {
			args = []string{"add", "--global", "."}
		}
	} else if pkg.LinkedGlobally {
		args = []string{"unlink"}
	} else {
		args = []string{"link"}
	}
	spec := pm.CommandSpec{
		Executable: manager.DisplayName(),
		Args:       args,
		Dir:        pkg.Path,
		Kind:       pm.CommandKindAdd,
		Risk:       pm.RiskLevelMedium,
		Preview:    strings.Join(append([]string{manager.DisplayName()}, args...), " "),
	}
	return gui.newMainCommandSpec(spec, pkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleInstall(pkg *commands.Package) error {
	manager, project, err := gui.packageManagerFor(pkg.Path)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.Install(project), pkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) handlePackageUpdate(pkg *commands.Package) error {
	manager, project, err := gui.packageManagerFor(pkg.Path)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.UpdateAll(project), pkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleBuild(pkg *commands.Package) error {
	manager, project, err := gui.packageManagerFor(pkg.Path)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.RunScript(project, pm.NewScriptName("build"), nil), pkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) handleOpenPackageConfig(pkg *commands.Package) error {
	return gui.openFile(pkg.ConfigPath())
}

func (gui *Gui) handleRemovePackage(pkg *commands.Package) error {
	isCurrentPackage := pkg == gui.currentPackage()

	if isCurrentPackage && len(gui.State.Packages) == 1 {
		return gui.createErrorPanel("Cannot remove only remaining package")
	}

	return gui.createConfirmationPanel(createConfirmationPanelOpts{
		returnToView:       gui.getPackagesView(),
		title:              "Remove package",
		prompt:             "Do you want to remove this package from the list? It won't actually be removed from the filesystem, if that's what you were worried about",
		returnFocusOnClose: true,
		handleConfirm: func() error {
			if isCurrentPackage {
				if err := gui.handleCheckoutPackage(gui.State.Packages[1]); err != nil {
					return err
				}
			}

			return gui.finalStep(gui.removePackage(pkg.Path))
		},
	})
}

func (gui *Gui) handleAddPackage() error {
	return gui.createMenu("Add package", gui.packageAddMenuItems(), createMenuOptions{showCancel: true})
}

func (gui *Gui) packageAddMenuItems() []*menuItem {
	menuItems := gui.dependencyInstallMenuItems(gui.currentPackage().ID())
	menuItems = append(menuItems, &menuItem{
		displayStrings: []string{"local package path", "add another package to the list"},
		onPress:        gui.handleAddLocalPackage,
	})
	return menuItems
}

func (gui *Gui) handleAddLocalPackage() error {
	return gui.createPromptPanel(gui.getPackagesView(), "Add package path to add", "", func(input string) error {
		configPath := input
		if !strings.HasSuffix(configPath, "package.json") {
			configPath = filepath.Join(configPath, "package.json")
		}
		if !commands.FileExists(configPath) {
			return gui.createErrorPanel(fmt.Sprintf("%s not found", configPath))
		}

		return gui.finalStep(gui.addPackage(strings.TrimSuffix(input, "package.json")))
	})
}

func (gui *Gui) handlePackPackage(pkg *commands.Package) error {
	manager, project, err := gui.packageManagerFor(pkg.Path)
	if err != nil {
		return err
	}
	return gui.newMainCommandSpec(manager.Pack(project), pkg.ID(), newMainCommandOptions{})
}

func (gui *Gui) selectedPackageID() string {
	pkg := gui.getSelectedPackage()
	if pkg == nil {
		return ""
	}

	return pkg.ID()
}

func (gui *Gui) handlePublishPackage(pkg *commands.Package) error {
	return gui.handlePublish("", pkg.Scoped(), pkg.ID(), pkg.Path)
}

func (gui *Gui) handlePublish(target string, scoped bool, id string, projectPath string) error {
	manager, project, err := gui.packageManagerFor(projectPath)
	if err != nil {
		return err
	}
	baseSpec := manager.Publish(project, pm.PublishOptions{})
	if target != "" {
		baseSpec.Args = append(baseSpec.Args, target)
	}

	tagPrompt := func(spec pm.CommandSpec) error {
		return gui.createPromptPanel(gui.g.CurrentView(), "Enter tag name (leave blank for no tag)", "", func(tag string) error {
			if tag != "" {
				spec.Args = append(spec.Args, "--tag", tag)
			}
			spec.Preview = strings.Join(append([]string{spec.Executable}, spec.Args...), " ")
			return gui.newMainCommandSpec(spec, id, newMainCommandOptions{})
		})
	}

	if scoped {
		menuItems := []*menuItem{
			{
				displayStrings: []string{"restricted (default)", utils.ColoredString("--access=restricted", color.FgYellow)},
				onPress: func() error {
					spec := baseSpec
					spec.Args = append(spec.Args, "--access", "restricted")
					return tagPrompt(spec)
				},
			},
			{
				displayStrings: []string{"public", utils.ColoredString("--access=public", color.FgYellow)},
				onPress: func() error {
					spec := baseSpec
					spec.Args = append(spec.Args, "--access", "public")
					return tagPrompt(spec)
				},
			},
		}

		return gui.createMenu("Set access for publishing scoped package", menuItems, createMenuOptions{showCancel: true})
	}

	return tagPrompt(baseSpec)
}

func (gui *Gui) wrappedPackageHandler(f func(*commands.Package) error) func(*gocui.Gui, *gocui.View) error {
	return gui.wrappedHandler(func() error {
		pkg := gui.getSelectedPackage()
		if pkg == nil {
			return nil
		}

		return gui.finalStep(f(pkg))
	})
}
