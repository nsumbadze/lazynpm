package gui

import (
	"testing"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/stretchr/testify/assert"
)

func TestApplyPackageSearchQueryChangeCoalescesWorkerRequests(t *testing.T) {
	state := &packageSearchState{Active: true, Results: []commands.NpmPackageSearchResult{{Name: "stale"}}, SearchError: "stale"}

	changed, startWorker := applyPackageSearchQueryChange(state, "  react  ")

	assert.True(t, changed)
	assert.True(t, startWorker)
	assert.Equal(t, "react", state.Query)
	assert.Equal(t, uint64(1), state.RequestID)
	assert.True(t, state.Searching)
	assert.True(t, state.WorkerRunning)
	assert.Empty(t, state.Results)
	assert.Empty(t, state.SearchError)

	changed, startWorker = applyPackageSearchQueryChange(state, "react native")

	assert.True(t, changed)
	assert.False(t, startWorker)
	assert.Equal(t, "react native", state.Query)
	assert.Equal(t, uint64(2), state.RequestID)

	changed, startWorker = applyPackageSearchQueryChange(state, "react native")
	assert.False(t, changed)
	assert.False(t, startWorker)
}

func TestApplyPackageSearchQueryChangeClearsSearchForBlankQuery(t *testing.T) {
	state := &packageSearchState{Active: true, Query: "react", Searching: true, WorkerRunning: true, SelectedLine: 3}

	changed, startWorker := applyPackageSearchQueryChange(state, "   ")

	assert.True(t, changed)
	assert.False(t, startWorker)
	assert.Empty(t, state.Query)
	assert.False(t, state.Searching)
	assert.Zero(t, state.SelectedLine)
}

func TestApplyPackageSearchQueryChangeIgnoresInactiveSearch(t *testing.T) {
	state := &packageSearchState{}

	changed, startWorker := applyPackageSearchQueryChange(state, "react")

	assert.False(t, changed)
	assert.False(t, startWorker)
	assert.Empty(t, state.Query)
}

func TestMovePackageSearchSelectionIndexClampsToResults(t *testing.T) {
	assert.Equal(t, 0, movePackageSearchSelectionIndex(0, 0, 1))
	assert.Equal(t, 0, movePackageSearchSelectionIndex(0, 3, -1))
	assert.Equal(t, 1, movePackageSearchSelectionIndex(0, 3, 1))
	assert.Equal(t, 2, movePackageSearchSelectionIndex(2, 3, 1))
}

func TestPackageSearchInstallSpecUsesSelectedManagerAndDependencyKind(t *testing.T) {
	project := pm.NewProjectRef("/workspace/app")
	result := commands.NpmPackageSearchResult{Name: "@scope/react-widget"}

	pnpmSpec, err := packageSearchInstallSpec(pm.NewPNPM(), project, "dev", result)
	assert.NoError(t, err)
	assert.Equal(t, "pnpm add --save-dev @scope/react-widget", pnpmSpec.Preview)

	yarnSpec, err := packageSearchInstallSpec(pm.NewYarn(), project, "optional", result)
	assert.NoError(t, err)
	assert.Equal(t, "yarn add --optional @scope/react-widget", yarnSpec.Preview)
}

func TestPackageSearchInstallSpecRejectsInvalidRegistryName(t *testing.T) {
	_, err := packageSearchInstallSpec(
		pm.NewNPM(),
		pm.NewProjectRef("/workspace/app"),
		"prod",
		commands.NpmPackageSearchResult{Name: "react; rm -rf /"},
	)

	assert.Error(t, err)
}
