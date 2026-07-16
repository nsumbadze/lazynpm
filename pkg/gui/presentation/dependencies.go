package presentation

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/theme"
	"github.com/jesseduffield/lazynpm/pkg/utils"
	"github.com/jesseduffield/semver/v3"
)

type dependencyDisplayRow struct {
	status            string
	name              string
	constraint        string
	localVersion      string
	localVersionColor color.Attribute
	latestVersion     string
}

func GetDependencyListDisplayStrings(dependencies []*commands.Dependency, commandMap commands.CommandViewMap, availableWidth int) [][]string {
	rows := make([]dependencyDisplayRow, len(dependencies))
	for i, dependency := range dependencies {
		rows[i] = dependencyDisplayValues(dependency, commandMap[dependency.ID()])
	}

	nameWidth, constraintWidth, localVersionWidth, latestVersionWidth := dependencyColumnWidths(rows, availableWidth)
	showLatestVersion := latestVersionWidth > 0
	lines := make([][]string, len(rows))
	for i, row := range rows {
		lines[i] = []string{
			row.status,
			utils.ColoredString(utils.TruncateWithEllipsis(row.name, nameWidth), KindColor(dependencies[i].Kind)),
			utils.ColoredString(utils.TruncateWithEllipsis(row.constraint, constraintWidth), color.FgMagenta),
			utils.ColoredString(utils.TruncateWithEllipsis(row.localVersion, localVersionWidth), row.localVersionColor),
		}
		if showLatestVersion {
			lines[i] = append(lines[i], utils.ColoredString(utils.TruncateWithEllipsis(row.latestVersion, latestVersionWidth), color.FgYellow))
		}
	}

	return lines
}

func dependencyDisplayValues(dependency *commands.Dependency, commandView *commands.CommandView) dependencyDisplayRow {
	localVersion := ""
	localVersionColor := color.FgGreen
	if dependency.Linked() {
		localVersion = "linked: " + dependency.LinkPath
		localVersionColor = color.FgCyan
	} else if dependency.PackageConfig != nil {
		status, ok := semverStatus(dependency.PackageConfig.Version, dependency.Constraint)
		if ok {
			localVersion = dependency.PackageConfig.Version
		} else {
			localVersion = fmt.Sprintf("%s%s", dependency.PackageConfig.Version, statusMap()[status])
			localVersionColor = color.FgYellow
		}
	} else {
		localVersion = "missing"
		localVersionColor = color.FgRed
	}

	return dependencyDisplayRow{
		status:            commandView.Status(),
		name:              dependency.Name,
		constraint:        dependency.Constraint,
		localVersion:      localVersion,
		localVersionColor: localVersionColor,
		latestVersion:     availableUpdateDisplay(dependency),
	}
}

func availableUpdateDisplay(dependency *commands.Dependency) string {
	if dependency.LatestVersion == "" {
		return ""
	}
	return "→ " + dependency.LatestVersion
}

func dependencyColumnWidths(rows []dependencyDisplayRow, availableWidth int) (int, int, int, int) {
	if availableWidth < 1 {
		availableWidth = 70
	}

	statusWidth := 0
	nameWidth := 1
	constraintWidth := 1
	localVersionWidth := 1
	latestVersionWidth := 0
	for _, row := range rows {
		statusWidth = maxDisplayWidth(statusWidth, utils.Decolorise(row.status))
		nameWidth = maxDisplayWidth(nameWidth, row.name)
		constraintWidth = maxDisplayWidth(constraintWidth, row.constraint)
		localVersionWidth = maxDisplayWidth(localVersionWidth, row.localVersion)
		latestVersionWidth = maxDisplayWidth(latestVersionWidth, row.latestVersion)
	}

	// Linked paths can be arbitrarily long. Keep their column useful without
	// allowing it to crowd the package name and constraint out of the row.
	localVersionCap := availableWidth / 3
	if localVersionCap < 8 {
		localVersionCap = 8
	}
	if localVersionWidth > localVersionCap {
		localVersionWidth = localVersionCap
	}

	separatorWidth := 2
	if latestVersionWidth > 0 {
		separatorWidth++
	}
	if statusWidth > 0 {
		separatorWidth++
	}
	totalWidth := func() int {
		return statusWidth + nameWidth + constraintWidth + localVersionWidth + latestVersionWidth + separatorWidth
	}

	minimums := []int{8, 6, minDisplayWidth(localVersionWidth, 7), minDisplayWidth(latestVersionWidth, 7)}
	widths := []*int{&nameWidth, &constraintWidth, &localVersionWidth, &latestVersionWidth}
	for totalWidth() > availableWidth {
		widestIndex := -1
		widestFlexibleWidth := 0
		for i, width := range widths {
			flexibleWidth := *width - minimums[i]
			if flexibleWidth > widestFlexibleWidth {
				widestFlexibleWidth = flexibleWidth
				widestIndex = i
			}
		}
		if widestIndex == -1 {
			break
		}
		selectedWidth := widths[widestIndex]
		*selectedWidth = *selectedWidth - 1
	}

	return nameWidth, constraintWidth, localVersionWidth, latestVersionWidth
}

func maxDisplayWidth(current int, value string) int {
	if len(value) > current {
		return len(value)
	}
	return current
}

func minDisplayWidth(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func statusMap() map[int]string {
	return map[int]string{
		semver.BAD_AHEAD:  " (ahead)",
		semver.BAD_BEHIND: " (behind)",
		semver.BAD_EQUAL:  " (equal)",
		semver.BAD:        "",
	}
}

func semverStatus(version, constraint string) (int, bool) {
	c, err := semver.NewConstraint(constraint)
	if err != nil {
		// could have a formatted message here but too lazy
		return semver.BAD, false
	}

	v, err := semver.NewVersion(version)
	if err != nil {
		// could have a formatted message here but too lazy
		return semver.BAD, false
	}

	status := c.Status(v)

	return status, status == semver.GOOD
}

func KindColor(kind string) color.Attribute {
	return map[string]color.Attribute{
		"prod":     theme.DefaultTextColor,
		"dev":      color.FgGreen,
		"optional": color.FgCyan,
		"peer":     color.FgMagenta,
	}[kind]
}
