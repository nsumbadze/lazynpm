package execsafe

import "errors"

var (
	ErrInvalidPackageName    = errors.New("execsafe: invalid package name")
	ErrInvalidDependencySpec = errors.New("execsafe: invalid dependency spec")
	ErrInvalidScriptName     = errors.New("execsafe: invalid script name")
	ErrInvalidExecutable     = errors.New("execsafe: invalid executable")
	ErrShellExecution        = errors.New("execsafe: shell execution is forbidden")
	ErrUnsafeDirectory       = errors.New("execsafe: unsafe working directory")
	ErrUnsafeEnv             = errors.New("execsafe: unsafe environment override")
	ErrUnsafeRisk            = errors.New("execsafe: unsafe risk metadata")
	ErrCommandFailed         = errors.New("execsafe: command failed")
)
