package execsafe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
)

const commandExitUnknown = -1

type Runner struct{}

type RunStreams struct {
	Stdout io.Writer
	Stderr io.Writer
}

type RunResult struct {
	ExitCode int
}

type CommandExitError struct {
	Executable string
	Args       []string
	ExitCode   int
	Err        error
}

func (e *CommandExitError) Error() string {
	return fmt.Sprintf("command %q failed with exit code %d", e.Executable, e.ExitCode)
}

func (e *CommandExitError) Unwrap() error {
	return e.Err
}

func (e *CommandExitError) Is(target error) bool {
	return target == ErrCommandFailed
}

func (Runner) Run(ctx context.Context, command ValidatedCommandSpec, streams RunStreams) (RunResult, error) {
	executable := command.ResolvedExecutable
	if executable == "" {
		return RunResult{ExitCode: commandExitUnknown}, fmt.Errorf("command %q was not resolved before execution: %w", command.Spec.Executable, ErrInvalidExecutable)
	}
	args := append([]string(nil), command.Spec.Args...)
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Dir = command.Spec.Dir
	if len(command.Spec.Env) > 0 {
		// CommandSpec.Env is a validated allowlist of overrides layered on the inherited environment, not a complete isolated child environment.
		inheritedEnvWithAllowlistedOverrides := append(os.Environ(), command.Spec.Env...)
		cmd.Env = inheritedEnvWithAllowlistedOverrides
	}
	cmd.Stdout = streams.Stdout
	cmd.Stderr = streams.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return RunResult{ExitCode: commandExitUnknown}, fmt.Errorf("start command %q: %w", executable, err)
	}
	done := make(chan struct{})
	go terminateProcessGroupOnCancel(ctx, cmd, done)

	err := cmd.Wait()
	close(done)
	result := RunResult{ExitCode: exitCode(cmd.ProcessState)}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return result, fmt.Errorf("run command %q canceled: %w", executable, ctxErr)
	}
	if err != nil {
		var execErr *exec.ExitError
		if errors.As(err, &execErr) {
			return result, &CommandExitError{Executable: executable, Args: args, ExitCode: result.ExitCode, Err: err}
		}
		return result, fmt.Errorf("wait for command %q: %w", executable, err)
	}
	return result, nil
}

func terminateProcessGroupOnCancel(ctx context.Context, cmd *exec.Cmd, done <-chan struct{}) {
	select {
	case <-ctx.Done():
		if cmd.Process != nil {
			if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
				return
			}
		}
	case <-done:
	}
}

func exitCode(state *os.ProcessState) int {
	if state == nil {
		return commandExitUnknown
	}
	return state.ExitCode()
}
