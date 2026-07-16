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
	if state.UpdatesLoading || (!force && state.UpdatesPath == projectPath && time.Since(state.UpdatesCheckedAt) < availableUpdatesTTL) {
		gui.RefreshMutex.Unlock()
		return
	}
	if state.UpdatesPath != projectPath {
		state.AvailableUpdates = map[string]commands.DependencyUpdate{}
	}
	state.UpdatesPath = projectPath
	state.UpdatesLoading = true
	gui.RefreshMutex.Unlock()

	go func() {
		updates, err := gui.NpmManager.GetAvailableUpdates(projectPath)
		gui.g.Update(func(*gocui.Gui) error {
			gui.RefreshMutex.Lock()
			defer gui.RefreshMutex.Unlock()
			if gui.State != state {
				return nil
			}

			state.UpdatesLoading = false
			state.UpdatesCheckedAt = time.Now()
			if err != nil {
				gui.Log.WithError(err).Warn("unable to load available dependency updates")
				return nil
			}
			if len(state.Packages) == 0 || gui.currentPackage().Path != projectPath {
				return nil
			}

			state.AvailableUpdates = updates
			commands.ApplyAvailableUpdates(state.Deps, updates)
			gui.refreshDepsView()
			return nil
		})
	}()
}
