package commands

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jesseduffield/lazynpm/internal/domain/packagejson"
)

type PackageConfig = packagejson.PackageConfig
type Author = packagejson.Author
type Repository = packagejson.Repository

type Package struct {
	Config PackageConfig
	Path   string
	// for when something is linked to the global node_modules folder
	LinkedGlobally bool
}

func (p *Package) SortedDependencies(previousDeps []*Dependency) []*Dependency {
	deps := make([]*Dependency, 0, len(p.Config.Dependencies)+len(p.Config.DevDependencies)+len(p.Config.PeerDependencies)+len(p.Config.OptionalDependencies))

	type blah struct {
		kind   string
		depMap map[string]string
	}

	them := []blah{
		{
			kind:   "prod",
			depMap: p.Config.Dependencies,
		},
		{
			kind:   "dev",
			depMap: p.Config.DevDependencies,
		},
		{
			kind:   "peer",
			depMap: p.Config.PeerDependencies,
		},
		{
			kind:   "optional",
			depMap: p.Config.OptionalDependencies,
		},
	}

	for _, mapping := range them {
		depsForKind := make([]*Dependency, 0, len(mapping.depMap))
		for name, constraint := range mapping.depMap {
			depsForKind = append(depsForKind, &Dependency{
				Name:       name,
				Constraint: constraint,
				Kind:       mapping.kind,
			})
		}
		sort.Slice(depsForKind, func(i, j int) bool { return strings.Compare(depsForKind[i].Name, depsForKind[j].Name) < 0 })
		deps = append(deps, depsForKind...)
	}

	// if what we get is exactly the same as last time in terms of constraint, kind, and name, then just return last time's things because they've got even more data that we can cache
	if DepArraysMatch(deps, previousDeps) {
		return previousDeps
	}

	return deps
}

func DepArraysMatch(d1, d2 []*Dependency) bool {
	if len(d1) != len(d2) {
		return false
	}

	for i := range d1 {
		if d1[i].Name != d2[i].Name || d1[i].Constraint != d2[i].Constraint || d1[i].Kind != d2[i].Kind {
			return false
		}
	}
	return true
}

func (p *Package) SortedScripts() []*Script {
	scripts := make([]*Script, 0, len(p.Config.Scripts))
	for name, command := range p.Config.Scripts {
		scripts = append(scripts, &Script{Name: name, Command: command, ParentPackagePath: p.Path})
	}
	sort.Slice(scripts, func(i, j int) bool { return strings.Compare(scripts[i].Name, scripts[j].Name) < 0 })
	return scripts
}

func (p *Package) ConfigPath() string {
	return filepath.Join(p.Path, "package.json")
}

func (p *Package) ID() string {
	return fmt.Sprintf("package:%s", p.Path)
}

func (p *Package) Scoped() bool {
	return strings.HasPrefix(p.Config.Name, "@")
}
