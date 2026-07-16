package commands

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DependencyUpdate contains the versions reported by the package manager for
// an installed dependency with an available update.
type DependencyUpdate struct {
	Current string `json:"current"`
	Wanted  string `json:"wanted"`
	Latest  string `json:"latest"`
}

// GetAvailableUpdates returns package-manager update information for a project.
func (m *NpmManager) GetAvailableUpdates(projectPath string) (map[string]DependencyUpdate, error) {
	cmd := m.OSCommand.PrepareSubProcess("npm", "outdated", "--json")
	cmd.Dir = projectPath

	// npm outdated exits with status 1 when updates exist, while still returning
	// valid structured output. That status is data, not a command failure.
	output, err := m.OSCommand.RunExecutableWithStdoutAllowExitCodes(cmd, 1)
	if err != nil {
		return nil, err
	}
	return parseAvailableUpdates(output)
}

func parseAvailableUpdates(output string) (map[string]DependencyUpdate, error) {
	updates := map[string]DependencyUpdate{}
	if strings.TrimSpace(output) == "" {
		return updates, nil
	}
	if err := json.Unmarshal([]byte(output), &updates); err != nil {
		return nil, fmt.Errorf("parse npm outdated results: %w", err)
	}
	return updates, nil
}

// ApplyAvailableUpdates adds cached update information to dependency rows.
func ApplyAvailableUpdates(dependencies []*Dependency, updates map[string]DependencyUpdate) {
	for _, dependency := range dependencies {
		dependency.WantedVersion = ""
		dependency.LatestVersion = ""
		if update, ok := updates[dependency.Name]; ok {
			dependency.WantedVersion = strings.TrimSpace(update.Wanted)
			dependency.LatestVersion = strings.TrimSpace(update.Latest)
		}
	}
}
