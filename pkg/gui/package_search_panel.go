package gui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazynpm/internal/execsafe"
	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/theme"
	"github.com/jesseduffield/lazynpm/pkg/utils"
)

const (
	packageSearchResultsViewName = "packageSearchResults"
	packageSearchInputViewName   = "packageSearchInput"
	packageSearchDetailsViewName = "packageSearchDetails"
	packageSearchLimit           = 50
	packageSearchDebounce        = 250 * time.Millisecond
)

type packageSearchState struct {
	Active         bool
	Manager        pm.PackageManager
	Project        pm.ProjectRef
	DependencyKind string
	ContextID      string
	Query          string
	Results        []commands.NpmPackageSearchResult
	SelectedLine   int
	RequestID      uint64
	Searching      bool
	SearchError    string
	WorkerRunning  bool
	mu             sync.Mutex
}

func (gui *Gui) createPackageSearchPanel(manager pm.PackageManager, project pm.ProjectRef, dependencyKind, contextID string) error {
	gui.onNewPopupPanel()
	state := gui.State.PackageSearch
	state.mu.Lock()
	state.Active = true
	state.Manager = manager
	state.Project = project
	state.DependencyKind = dependencyKind
	state.ContextID = contextID
	state.Query = ""
	state.Results = nil
	state.SelectedLine = 0
	state.RequestID++
	state.Searching = false
	state.SearchError = ""
	state.mu.Unlock()

	gui.g.Update(func(g *gocui.Gui) error {
		if err := gui.layoutPackageSearchPanel(g); err != nil {
			return err
		}

		inputView, err := g.View(packageSearchInputViewName)
		if err != nil {
			return err
		}
		inputView.Clear()
		_ = inputView.SetCursor(0, 0)
		_ = inputView.SetOrigin(0, 0)
		inputView.Editor = gocui.EditorFunc(func(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
			gocui.DefaultEditor.Edit(v, key, ch, mod)
			gui.handlePackageSearchQueryChange(v.Buffer())
		})

		gui.bindPackageSearchKeys(g)
		gui.renderPackageSearchPanel(g)
		return gui.switchFocus(g.CurrentView(), inputView)
	})
	return nil
}

func (gui *Gui) layoutPackageSearchPanel(g *gocui.Gui) error {
	width, height := g.Size()
	x0 := width / 14
	x1 := width - x0 - 1
	y0 := height / 16
	y1 := height - y0 - 3

	if height < 15 {
		y0 = 0
		y1 = height - 2
	}
	resultsBottom := y0 + (y1-y0)/3
	if resultsBottom < y0+3 {
		resultsBottom = y0 + 3
	}
	inputTop := resultsBottom + 1
	inputBottom := inputTop + 2
	detailsTop := inputBottom + 1
	detailsBottom := y1
	if detailsTop >= y1 {
		detailsTop = height + 1000
		detailsBottom = detailsTop + 2
	}

	resultsView, err := g.SetView(packageSearchResultsViewName, x0, y0, x1, resultsBottom, 0)
	if err != nil && err.Error() != "unknown view" {
		return err
	}
	resultsView.FgColor = theme.GocuiDefaultTextColor
	resultsView.ContainsList = true
	resultsView.Wrap = false

	inputView, err := g.SetView(packageSearchInputViewName, x0, inputTop, x1, inputBottom, 0)
	if err != nil && err.Error() != "unknown view" {
		return err
	}
	inputView.Title = "Search registry packages"
	inputView.FgColor = theme.GocuiDefaultTextColor
	inputView.Editable = true
	inputView.Wrap = false

	detailsView, err := g.SetView(packageSearchDetailsViewName, x0, detailsTop, x1, detailsBottom, 0)
	if err != nil && err.Error() != "unknown view" {
		return err
	}
	detailsView.Title = "Package details"
	detailsView.FgColor = theme.GocuiDefaultTextColor
	detailsView.Wrap = true

	_, _ = g.SetViewOnTop(packageSearchResultsViewName)
	_, _ = g.SetViewOnTop(packageSearchDetailsViewName)
	_, _ = g.SetViewOnTop(packageSearchInputViewName)
	return nil
}

func (gui *Gui) bindPackageSearchKeys(g *gocui.Gui) {
	g.DeleteKeybindings(packageSearchInputViewName)
	bindings := []struct {
		key     interface{}
		handler func(*gocui.Gui, *gocui.View) error
	}{
		{gocui.KeyArrowUp, gui.handlePackageSearchPrevious},
		{gocui.KeyArrowDown, gui.handlePackageSearchNext},
		{gocui.KeyCtrlP, gui.handlePackageSearchPrevious},
		{gocui.KeyCtrlN, gui.handlePackageSearchNext},
		{gocui.KeyEnter, gui.handlePackageSearchInstall},
		{gocui.KeyEsc, gui.closePackageSearchPanel},
	}
	for _, binding := range bindings {
		_ = g.SetKeybinding(packageSearchInputViewName, nil, binding.key, gocui.ModNone, binding.handler)
	}
}

func (gui *Gui) handlePackageSearchQueryChange(rawQuery string) {
	state := gui.State.PackageSearch
	state.mu.Lock()
	changed, startWorker := applyPackageSearchQueryChange(state, rawQuery)
	if !changed {
		state.mu.Unlock()
		return
	}
	query := state.Query
	state.mu.Unlock()

	gui.renderPackageSearchPanel(gui.g)
	if query == "" {
		return
	}

	if startWorker {
		go gui.runPackageSearchWorker()
	}
}

func applyPackageSearchQueryChange(state *packageSearchState, rawQuery string) (bool, bool) {
	query := strings.TrimSpace(rawQuery)
	if !state.Active || query == state.Query {
		return false, false
	}
	state.Query = query
	state.RequestID++
	state.SelectedLine = 0
	state.Results = nil
	state.SearchError = ""
	state.Searching = query != ""
	startWorker := query != "" && !state.WorkerRunning
	if startWorker {
		state.WorkerRunning = true
	}
	return true, startWorker
}

func (gui *Gui) runPackageSearchWorker() {
	state := gui.State.PackageSearch
	for {
		time.Sleep(packageSearchDebounce)

		state.mu.Lock()
		if !state.Active || state.Query == "" {
			state.WorkerRunning = false
			state.mu.Unlock()
			return
		}
		query := state.Query
		requestID := state.RequestID
		state.mu.Unlock()

		results, err := gui.NpmManager.SearchPackages(query, packageSearchLimit)

		state.mu.Lock()
		if !state.Active {
			state.WorkerRunning = false
			state.mu.Unlock()
			return
		}
		if state.RequestID != requestID {
			state.mu.Unlock()
			continue
		}
		state.Searching = false
		state.WorkerRunning = false
		if err != nil {
			state.SearchError = utils.TruncateWithEllipsis(oneLine(err.Error()), 160)
			state.Results = nil
		} else {
			state.SearchError = ""
			state.Results = results
		}
		state.mu.Unlock()

		gui.g.Update(func(g *gocui.Gui) error {
			gui.renderPackageSearchPanel(g)
			return nil
		})
		return
	}
}

func (gui *Gui) handlePackageSearchPrevious(g *gocui.Gui, _ *gocui.View) error {
	return gui.movePackageSearchSelection(g, -1)
}

func (gui *Gui) handlePackageSearchNext(g *gocui.Gui, _ *gocui.View) error {
	return gui.movePackageSearchSelection(g, 1)
}

func (gui *Gui) movePackageSearchSelection(g *gocui.Gui, change int) error {
	state := gui.State.PackageSearch
	state.mu.Lock()
	defer state.mu.Unlock()
	if len(state.Results) == 0 {
		return nil
	}
	state.SelectedLine = movePackageSearchSelectionIndex(state.SelectedLine, len(state.Results), change)
	gui.renderPackageSearchPanelLocked(g, state)
	return nil
}

func movePackageSearchSelectionIndex(selectedLine, resultCount, change int) int {
	if resultCount == 0 {
		return 0
	}
	selectedLine += change
	if selectedLine < 0 {
		return 0
	}
	if selectedLine >= resultCount {
		return resultCount - 1
	}
	return selectedLine
}

func (gui *Gui) handlePackageSearchInstall(g *gocui.Gui, v *gocui.View) error {
	state := gui.State.PackageSearch
	state.mu.Lock()
	if len(state.Results) == 0 || state.SelectedLine < 0 || state.SelectedLine >= len(state.Results) {
		state.mu.Unlock()
		return nil
	}
	result := state.Results[state.SelectedLine]
	manager := state.Manager
	project := state.Project
	dependencyKind := state.DependencyKind
	contextID := state.ContextID
	state.mu.Unlock()

	spec, err := packageSearchInstallSpec(manager, project, dependencyKind, result)
	if err != nil {
		return err
	}
	if err := gui.closePackageSearchPanel(g, v); err != nil {
		return err
	}
	return gui.newMainCommandSpec(spec, contextID, newMainCommandOptions{})
}

func packageSearchInstallSpec(manager pm.PackageManager, project pm.ProjectRef, dependencyKind string, result commands.NpmPackageSearchResult) (pm.CommandSpec, error) {
	packageName, err := execsafe.ValidatePackageName(result.Name)
	if err != nil {
		return pm.CommandSpec{}, err
	}
	return addDependencySpec(manager, project, dependencyKind, pm.NewDependencySpec(packageName.String())), nil
}

func (gui *Gui) closePackageSearchPanel(g *gocui.Gui, v *gocui.View) error {
	state := gui.State.PackageSearch
	state.mu.Lock()
	state.Active = false
	state.RequestID++
	state.mu.Unlock()

	g.DeleteKeybindings(packageSearchInputViewName)
	for _, viewName := range []string{packageSearchInputViewName, packageSearchResultsViewName, packageSearchDetailsViewName} {
		_ = g.DeleteView(viewName)
	}
	return gui.returnFocus(g, v)
}

func (gui *Gui) renderPackageSearchPanel(g *gocui.Gui) {
	state := gui.State.PackageSearch
	state.mu.Lock()
	defer state.mu.Unlock()
	gui.renderPackageSearchPanelLocked(g, state)
}

func (gui *Gui) renderPackageSearchPanelLocked(g *gocui.Gui, state *packageSearchState) {
	resultsView, resultsErr := g.View(packageSearchResultsViewName)
	detailsView, detailsErr := g.View(packageSearchDetailsViewName)
	if resultsErr != nil || detailsErr != nil {
		return
	}

	resultsView.Title = packageSearchResultsTitle(state)
	resultsView.Clear()
	if state.Query == "" {
		fmt.Fprint(resultsView, "Type a package name to search the package registry")
	} else if state.Searching {
		fmt.Fprintf(resultsView, "Searching for %s...", utils.ColoredString(state.Query, color.FgCyan))
	} else if state.SearchError != "" {
		fmt.Fprint(resultsView, utils.ColoredString("Search failed: "+state.SearchError, color.FgRed))
	} else if len(state.Results) == 0 {
		fmt.Fprintf(resultsView, "No packages found for %s", utils.ColoredString(state.Query, color.FgCyan))
	} else {
		rows := make([][]string, 0, len(state.Results))
		for index, result := range state.Results {
			marker := "  "
			nameColor := color.FgGreen
			if index == state.SelectedLine {
				marker = "> "
				nameColor = color.FgCyan
			}
			rows = append(rows, []string{
				marker + utils.ColoredString(result.Name, nameColor),
				utils.ColoredString(result.Version, color.FgMagenta),
				utils.TruncateWithEllipsis(oneLine(result.Description), 72),
			})
		}
		fmt.Fprint(resultsView, utils.RenderDisplayStrings(rows))
		resultsView.FocusPoint(0, state.SelectedLine)
	}

	detailsView.Clear()
	_ = detailsView.SetOrigin(0, 0)
	_ = detailsView.SetCursor(0, 0)
	if len(state.Results) > 0 && state.SelectedLine >= 0 && state.SelectedLine < len(state.Results) {
		fmt.Fprint(detailsView, packageSearchDetails(state.Results[state.SelectedLine]))
	}

	_ = gui.renderOptionsMap(map[string]string{
		"↑/↓":   "navigate",
		"enter": "install",
		"esc":   "close",
	})
}

func packageSearchResultsTitle(state *packageSearchState) string {
	if len(state.Results) == 0 {
		return "Packages"
	}
	return fmt.Sprintf("Packages — %d of %d", state.SelectedLine+1, len(state.Results))
}

func packageSearchDetails(result commands.NpmPackageSearchResult) string {
	lines := []string{
		fmt.Sprintf("Name: %s", utils.ColoredString(result.Name, color.FgCyan)),
		fmt.Sprintf("Version: %s", utils.ColoredString(result.Version, color.FgMagenta)),
		fmt.Sprintf("Description: %s", oneLine(result.Description)),
	}
	if result.Publisher.Username != "" {
		lines = append(lines, fmt.Sprintf("Publisher: %s", result.Publisher.Username))
	}
	if result.Date != "" {
		lines = append(lines, fmt.Sprintf("Published: %s", result.Date))
	}
	if result.Links.Npm != "" {
		lines = append(lines, fmt.Sprintf("Package: %s", utils.ColoredString(result.Links.Npm, color.FgGreen)))
	}
	if result.Links.Repository != "" {
		lines = append(lines, fmt.Sprintf("Repository: %s", result.Links.Repository))
	}
	if result.Links.Homepage != "" {
		lines = append(lines, fmt.Sprintf("Homepage: %s", result.Links.Homepage))
	}
	return strings.Join(lines, "\n")
}

func oneLine(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
