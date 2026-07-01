package execsafe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/stretchr/testify/assert"
)

type runnerOutcome struct {
	result RunResult
	err    error
}

type signalWriter struct {
	mu     sync.Mutex
	buf    bytes.Buffer
	needle []byte
	ready  chan<- struct{}
	sent   bool
}

func (w *signalWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, err := w.buf.Write(p)
	if !w.sent && bytes.Contains(w.buf.Bytes(), w.needle) {
		w.sent = true
		w.ready <- struct{}{}
	}
	return n, err
}

func TestRunner_Run_preservesArgv_whenValidatedSpecContainsShellMetacharacters(t *testing.T) {
	// Given: a validated helper-process command spec with argv tokens that would be unsafe in a shell string.
	spec := validatedRunnerHelperSpec(t, "argv", "space value", "semi;colon", "$HOME", "--literal")
	var stdout bytes.Buffer
	runner := Runner{}

	// When: the runner executes the validated spec.
	result, err := runner.Run(context.Background(), spec, RunStreams{Stdout: &stdout})

	// Then: argv is preserved exactly as tokens instead of being shell-expanded or split.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 0, result.ExitCode)
	assert.Equal(t, "space value\nsemi;colon\n$HOME\n--literal\n", stdout.String())
}

func TestRunner_Run_streamsStdoutAndStderr_whenValidatedSpecWritesBothStreams(t *testing.T) {
	// Given: a validated helper process that writes enough data to both streams to expose pipe deadlocks.
	spec := validatedRunnerHelperSpec(t, "stream")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	runner := Runner{}

	// When: the runner executes the command with separate stream writers.
	result, err := runner.Run(context.Background(), spec, RunStreams{Stdout: &stdout, Stderr: &stderr})

	// Then: both streams are fully consumed and the process exits successfully.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 0, result.ExitCode)
	assert.Contains(t, stdout.String(), "stdout:begin")
	assert.Contains(t, stdout.String(), strings.Repeat("o", 128*1024))
	assert.Contains(t, stderr.String(), "stderr:begin")
	assert.Contains(t, stderr.String(), strings.Repeat("e", 128*1024))
}

func TestRunner_Run_appliesAllowlistedEnvOverridesOnInheritedEnvironment_whenValidatedSpecProvidesEnv(t *testing.T) {
	// Given: a parent environment variable and a validated helper-process spec with one allowlisted override.
	t.Setenv("EXECSAFE_INHERITED_FROM_PARENT", "inherited")
	dir := t.TempDir()
	spec := pm.CommandSpec{
		Executable: os.Args[0],
		Args:       []string{"-test.run=TestRunnerHelperProcess", "--", "env"},
		Dir:        dir,
		Env:        []string{"EXECSAFE_HELPER_PROCESS=1", "EXECSAFE_ALLOWED_OVERRIDE=override"},
		Kind:       pm.CommandKindPack,
		Risk:       pm.RiskLevelLow,
	}
	validated, err := ValidateCommandSpec(spec, CommandPolicy{
		AllowedRoots:         []string{dir},
		AllowedEnv:           []string{"EXECSAFE_HELPER_PROCESS", "EXECSAFE_ALLOWED_OVERRIDE"},
		AllowExecutablePaths: true,
	})
	if !assert.NoError(t, err) {
		return
	}
	var stdout bytes.Buffer
	runner := Runner{}

	// When: the runner executes the spec with inherited environment plus allowlisted overrides.
	result, err := runner.Run(context.Background(), validated, RunStreams{Stdout: &stdout})

	// Then: the child sees both inherited parent env and the validated override; no isolation is claimed.
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 0, result.ExitCode)
	assert.Equal(t, "inherited\noverride\n", stdout.String())
}

func TestRunner_Run_returnsExitError_whenValidatedSpecExitsNonZero(t *testing.T) {
	// Given: a validated helper process that exits with a specific failure code.
	spec := validatedRunnerHelperSpec(t, "fail")
	runner := Runner{}

	// When: the runner executes the failing command.
	result, err := runner.Run(context.Background(), spec, RunStreams{})

	// Then: failure is returned as an inspectable error instead of a panic.
	if !assert.Error(t, err) {
		return
	}
	assert.Equal(t, 7, result.ExitCode)
	assert.True(t, errors.Is(err, ErrCommandFailed))
	var exitErr *CommandExitError
	if !assert.True(t, errors.As(err, &exitErr)) {
		return
	}
	assert.Equal(t, 7, exitErr.ExitCode)
	assert.Equal(t, spec.ResolvedExecutable, exitErr.Executable)
}

func TestRunner_Run_rejectsCommand_whenBareExecutableWasNotResolved(t *testing.T) {
	// Given: a fake executable is available on PATH, but the command was not resolved by validation.
	binDir := t.TempDir()
	marker := filepath.Join(t.TempDir(), "executed")
	fakeExecutable := filepath.Join(binDir, "execsafe-unresolved")
	if !assert.NoError(t, os.WriteFile(fakeExecutable, []byte("#!/bin/sh\nprintf executed > \"$1\"\n"), 0o755)) {
		return
	}
	t.Setenv("PATH", binDir)
	spec := ValidatedCommandSpec{Spec: pm.CommandSpec{
		Executable: "execsafe-unresolved",
		Args:       []string{marker},
		Dir:        t.TempDir(),
		Kind:       pm.CommandKindPack,
		Risk:       pm.RiskLevelLow,
	}}
	runner := Runner{}

	// When: the runner receives the unresolved command spec.
	_, err := runner.Run(context.Background(), spec, RunStreams{})

	// Then: the command is rejected before execution instead of falling back to PATH lookup.
	assert.True(t, errors.Is(err, ErrInvalidExecutable))
	_, statErr := os.Stat(marker)
	assert.True(t, errors.Is(statErr, os.ErrNotExist))
}

func TestRunner_Run_terminatesChild_whenContextIsCanceled(t *testing.T) {
	// Given: a validated helper process that reports readiness and then blocks forever.
	spec := validatedRunnerHelperSpec(t, "block")
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan struct{}, 1)
	stdout := &signalWriter{needle: []byte("ready\n"), ready: ready}
	done := make(chan runnerOutcome, 1)
	runner := Runner{}

	go func() {
		result, err := runner.Run(ctx, spec, RunStreams{Stdout: stdout})
		done <- runnerOutcome{result: result, err: err}
	}()

	// When: the command is running and the context is canceled.
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("helper process did not report readiness")
	}
	cancel()

	// Then: the child process exits promptly and cancellation is visible to callers.
	select {
	case got := <-done:
		if !assert.Error(t, got.err) {
			return
		}
		assert.True(t, errors.Is(got.err, context.Canceled))
	case <-time.After(5 * time.Second):
		t.Fatal("runner did not return after cancellation")
	}
}

func validatedRunnerHelperSpec(t *testing.T, mode string, extraArgs ...string) ValidatedCommandSpec {
	t.Helper()
	args := append([]string{"-test.run=TestRunnerHelperProcess", "--", mode}, extraArgs...)
	dir := t.TempDir()
	spec := pm.CommandSpec{
		Executable: os.Args[0],
		Args:       args,
		Dir:        dir,
		Env:        []string{"EXECSAFE_HELPER_PROCESS=1"},
		Kind:       pm.CommandKindPack,
		Risk:       pm.RiskLevelLow,
	}
	validated, err := ValidateCommandSpec(spec, CommandPolicy{
		AllowedRoots:         []string{dir},
		AllowedEnv:           []string{"EXECSAFE_HELPER_PROCESS"},
		AllowExecutablePaths: true,
	})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	return validated
}

func TestRunnerHelperProcess(t *testing.T) {
	if os.Getenv("EXECSAFE_HELPER_PROCESS") != "1" {
		return
	}
	separator := -1
	for index, arg := range os.Args {
		if arg == "--" {
			separator = index
			break
		}
	}
	if separator == -1 || separator+1 >= len(os.Args) {
		fmt.Fprintln(os.Stderr, "missing helper mode")
		os.Exit(2)
	}

	mode := os.Args[separator+1]
	switch mode {
	case "argv":
		for _, arg := range os.Args[separator+2:] {
			fmt.Fprintln(os.Stdout, arg)
		}
		os.Exit(0)
	case "stream":
		fmt.Fprintln(os.Stdout, "stdout:begin")
		fmt.Fprint(os.Stdout, strings.Repeat("o", 128*1024))
		fmt.Fprintln(os.Stderr, "stderr:begin")
		fmt.Fprint(os.Stderr, strings.Repeat("e", 128*1024))
		os.Exit(0)
	case "env":
		fmt.Fprintln(os.Stdout, os.Getenv("EXECSAFE_INHERITED_FROM_PARENT"))
		fmt.Fprintln(os.Stdout, os.Getenv("EXECSAFE_ALLOWED_OVERRIDE"))
		os.Exit(0)
	case "fail":
		os.Exit(7)
	case "block":
		fmt.Fprintln(os.Stdout, "ready")
		select {}
	default:
		fmt.Fprintf(os.Stderr, "unknown helper mode %q\n", mode)
		os.Exit(2)
	}
}
