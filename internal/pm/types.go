package pm

// ManagerID identifies a package manager implementation.
type ManagerID string

// CommandKind classifies the package-manager operation represented by a command spec.
type CommandKind string

const (
	CommandKindInstall   CommandKind = "install"
	CommandKindAdd       CommandKind = "add"
	CommandKindRemove    CommandKind = "remove"
	CommandKindUpdate    CommandKind = "update"
	CommandKindRunScript CommandKind = "run-script"
	CommandKindPack      CommandKind = "pack"
	CommandKindPublish   CommandKind = "publish"
	CommandKindAudit     CommandKind = "audit"
)

// RiskLevel describes the confirmation risk before command execution.
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// CommandSpec is an executable plus argv tokens. Preview is display-only.
type CommandSpec struct {
	Executable string
	Args       []string
	Dir        string
	Env        []string
	Kind       CommandKind
	Risk       RiskLevel
	Preview    string
}

// ProjectRef points at the package/workspace directory where a command should run.
type ProjectRef struct {
	dir string
}

func NewProjectRef(dir string) ProjectRef {
	return ProjectRef{dir: dir}
}

func (p ProjectRef) Dir() string {
	return p.dir
}

// PackageName identifies a package and intentionally excludes version/range/tag data.
type PackageName struct {
	value string
}

func NewPackageName(value string) PackageName {
	return PackageName{value: value}
}

func (n PackageName) String() string {
	return n.value
}

// DependencySpec identifies an install target, which may include version, range, or tag data.
type DependencySpec struct {
	value string
}

func NewDependencySpec(value string) DependencySpec {
	return DependencySpec{value: value}
}

func (s DependencySpec) String() string {
	return s.value
}

// ScriptName identifies a package.json script key, not the script command body.
type ScriptName struct {
	value string
}

func NewScriptName(value string) ScriptName {
	return ScriptName{value: value}
}

func (s ScriptName) String() string {
	return s.value
}

// PublishOptions reserves typed publish configuration for future package-manager options.
type PublishOptions struct{}

// AuditOptions reserves typed audit configuration for future package-manager options.
type AuditOptions struct{}

// PackageManager builds typed command specs for package-manager operations.
type PackageManager interface {
	ID() ManagerID
	DisplayName() string
	Install(ProjectRef) CommandSpec
	Add(ProjectRef, DependencySpec) CommandSpec
	AddDev(ProjectRef, DependencySpec) CommandSpec
	AddOptional(ProjectRef, DependencySpec) CommandSpec
	Remove(ProjectRef, PackageName) CommandSpec
	Update(ProjectRef, PackageName) CommandSpec
	UpdateAll(ProjectRef) CommandSpec
	RunScript(ProjectRef, ScriptName, []string) CommandSpec
	Pack(ProjectRef) CommandSpec
	Publish(ProjectRef, PublishOptions) CommandSpec
	Audit(ProjectRef, AuditOptions) CommandSpec
}
