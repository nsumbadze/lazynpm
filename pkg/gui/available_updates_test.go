package gui

import (
	"testing"
	"time"

	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/stretchr/testify/assert"
)

func TestAvailableUpdatesRequestHonorsCacheForceAndLoadingState(t *testing.T) {
	now := time.Date(2026, time.July, 16, 12, 0, 0, 0, time.UTC)
	state := &guiState{AvailableUpdates: map[string]commands.DependencyUpdate{}}

	assert.True(t, beginAvailableUpdatesRequest(state, "/workspace/app", false, now))
	assert.True(t, state.UpdatesLoading)
	assert.False(t, beginAvailableUpdatesRequest(state, "/workspace/app", true, now))

	assert.True(t, finishAvailableUpdatesRequest(state, "/workspace/app", "/workspace/app", map[string]commands.DependencyUpdate{}, now))
	assert.False(t, state.UpdatesLoading)
	assert.False(t, beginAvailableUpdatesRequest(state, "/workspace/app", false, now.Add(availableUpdatesTTL-time.Second)))
	assert.True(t, beginAvailableUpdatesRequest(state, "/workspace/app", true, now.Add(time.Minute)))

	finishAvailableUpdatesRequest(state, "/workspace/app", "/workspace/app", map[string]commands.DependencyUpdate{}, now.Add(time.Minute))
	assert.True(t, beginAvailableUpdatesRequest(state, "/workspace/app", false, now.Add(time.Minute+availableUpdatesTTL)))
}

func TestAvailableUpdatesRequestClearsCachedResultsWhenProjectChanges(t *testing.T) {
	state := &guiState{
		UpdatesPath: "/workspace/old",
		AvailableUpdates: map[string]commands.DependencyUpdate{
			"react": {Latest: "19.0.0"},
		},
	}

	started := beginAvailableUpdatesRequest(state, "/workspace/new", false, time.Now())

	assert.True(t, started)
	assert.Equal(t, "/workspace/new", state.UpdatesPath)
	assert.Empty(t, state.AvailableUpdates)
}

func TestFinishAvailableUpdatesAppliesVersionsOnlyToCurrentProject(t *testing.T) {
	now := time.Now()
	state := &guiState{
		UpdatesLoading: true,
		Deps: []*commands.Dependency{
			{Name: "react", WantedVersion: "stale", LatestVersion: "stale"},
		},
	}
	updates := map[string]commands.DependencyUpdate{
		"react": {Wanted: "18.3.1", Latest: "19.1.0"},
	}

	applied := finishAvailableUpdatesRequest(state, "/workspace/app", "/workspace/other", updates, now)

	assert.False(t, applied)
	assert.False(t, state.UpdatesLoading)
	assert.Equal(t, "stale", state.Deps[0].LatestVersion)

	state.UpdatesLoading = true
	applied = finishAvailableUpdatesRequest(state, "/workspace/app", "/workspace/app", updates, now)

	assert.True(t, applied)
	assert.Equal(t, updates, state.AvailableUpdates)
	assert.Equal(t, "18.3.1", state.Deps[0].WantedVersion)
	assert.Equal(t, "19.1.0", state.Deps[0].LatestVersion)
}

func TestFinishAvailableUpdatesErrorPathMarksRequestComplete(t *testing.T) {
	now := time.Now()
	state := &guiState{UpdatesLoading: true}

	applied := finishAvailableUpdatesRequest(state, "/workspace/app", "", nil, now)

	assert.False(t, applied)
	assert.False(t, state.UpdatesLoading)
	assert.Equal(t, now, state.UpdatesCheckedAt)
}
