//go:build !windows
// +build !windows

package gui

import (
	"bufio"
	"os/exec"
	"strings"
	"testing"

	"github.com/creack/pty"
	"github.com/jesseduffield/lazynpm/internal/pm"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/stretchr/testify/assert"
)

func TestStartPtyCommandSetsSizeBeforeProcessStarts(t *testing.T) {
	cmd := exec.Command("sh", "-c", "stty size")
	ptmx, err := startPtyCommand(cmd, &pty.Winsize{Cols: 61, Rows: 17})
	if err != nil {
		t.Fatal(err)
	}
	defer ptmx.Close()

	output, err := bufio.NewReader(ptmx).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output); got != "17 61" {
		t.Fatalf("expected child to start with a 17x61 terminal, got %q", got)
	}
}

func TestPrepareMainCommandSpecPreservesArgvAndWorkingDirectory(t *testing.T) {
	osCommand := commands.NewDummyOSCommand()
	var executable string
	var args []string
	osCommand.SetCommand(func(name string, commandArgs ...string) *exec.Cmd {
		executable = name
		args = append([]string(nil), commandArgs...)
		return exec.Command("true")
	})
	spec := pm.CommandSpec{
		Executable: "pnpm",
		Args:       []string{"add", "package with spaces"},
		Dir:        "/workspace/app",
	}

	cmd := prepareMainCommandSpec(osCommand, spec)

	assert.Equal(t, "pnpm", executable)
	assert.Equal(t, []string{"add", "package with spaces"}, args)
	assert.Equal(t, "/workspace/app", cmd.Dir)
}
