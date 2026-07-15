package commands

import (
	"errors"
	"os/exec"
	"testing"

	"github.com/jesseduffield/lazynpm/pkg/utils"
)

func TestCommandViewStartFailureIsNotRunning(t *testing.T) {
	commandView := &CommandView{
		Cmd:      exec.Command("does-not-matter"),
		StartErr: errors.New("could not start"),
	}

	if commandView.Running() {
		t.Fatal("expected a command that failed to start not to be running")
	}
	if status := utils.Decolorise(commandView.Status()); status != "X" {
		t.Fatalf("expected failed status X, got %q", status)
	}
}
