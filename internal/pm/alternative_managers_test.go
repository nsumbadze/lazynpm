package pm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAlternativeManagersBuildManagerSpecificCommands(t *testing.T) {
	project := NewProjectRef("/workspace/app")
	tests := []struct {
		name    string
		manager PackageManager
		build   func(PackageManager) CommandSpec
		want    string
	}{
		{name: "pnpm install", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.Install(project) }, want: "pnpm install"},
		{name: "pnpm dev dependency", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec { return manager.AddDev(project, NewDependencySpec("tsx")) }, want: "pnpm add --save-dev tsx"},
		{name: "pnpm optional dependency", manager: NewPNPM(), build: func(manager PackageManager) CommandSpec {
			return manager.AddOptional(project, NewDependencySpec("fsevents"))
		}, want: "pnpm add --save-optional fsevents"},
		{name: "modern yarn update", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Update(project, NewPackageName("react")) }, want: "yarn up react"},
		{name: "classic yarn update", manager: NewYarnClassic(), build: func(manager PackageManager) CommandSpec { return manager.Update(project, NewPackageName("react")) }, want: "yarn upgrade react"},
		{name: "modern yarn publish", manager: NewYarn(), build: func(manager PackageManager) CommandSpec { return manager.Publish(project, PublishOptions{}) }, want: "yarn npm publish"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := tt.build(tt.manager)
			assert.Equal(t, tt.want, spec.Preview)
			assert.Equal(t, project.Dir(), spec.Dir)
		})
	}
}
