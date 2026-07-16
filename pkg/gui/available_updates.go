package gui

import (
	"time"

	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazynpm/pkg/commands"
)

const availableUpdatesTTL = 5 * time.Minute

func (gui *Gui) requestAvailableUpdates(force bool) {
	gui.RefreshMutex.Lock()
	if len(gui.State.Packages) == 0 {
		gui.RefreshMutex.Unlock()
		return
	}

	state := gui.State
	projectPath := gui.currentPackage().Path
	if !beginAvailableUpdatesRequest(state, projectPath, force, time.Now()) {
		gui.RefreshMutex.Unlock()
		return
	}
	gui.RefreshMutex.Unlock()

	go func() {
		updates, err := gui.NpmManager.GetAvailableUpdates(projectPath)
		gui.g.Update(func(*gocui.Gui) error {
			gui.RefreshMutex.Lock()
			defer gui.RefreshMutex.Unlock()
			if gui.State != state {
				return nil
			}

			if err != nil {
				finishAvailableUpdatesRequest(state, projectPath, "", nil, time.Now())
				gui.Log.WithError(err).Warn("unable to load available dependency updates")
				return nil
			}
			currentPath := ""
			if len(state.Packages) > 0 {
				currentPath = gui.currentPackage().Path
			}
			if !finishAvailableUpdatesRequest(state, projectPath, currentPath, updates, time.Now()) {
				return nil
			}
			gui.refreshDepsView()
			return nil
		})
	}()
}

func beginAvailableUpdatesRequest(state *guiState, projectPath string, force bool, now time.Time) bool {
	if state.UpdatesLoading || (!force && state.UpdatesPath == projectPath && now.Sub(state.UpdatesCheckedAt) < availableUpdatesTTL) {
		return false
	}
	if state.UpdatesPath != projectPath {
		state.AvailableUpdates = map[string]commands.DependencyUpdate{}
	}
	state.UpdatesPath = projectPath
	state.UpdatesLoading = true
	return true
}

func finishAvailableUpdatesRequest(state *guiState, requestedPath, currentPath string, updates map[string]commands.DependencyUpdate, now time.Time) bool {
	state.UpdatesLoading = false
	state.UpdatesCheckedAt = now
	if currentPath == "" || currentPath != requestedPath {
		return false
	}
	state.AvailableUpdates = updates
	commands.ApplyAvailableUpdates(state.Deps, updates)
	return true
}
