package pyseed

import (
	"context"
	"os/exec"
)

// ScriptRunner esegue uno script Python come sottoprocesso.
type ScriptRunner interface {
	// Run esegue pythonExe scriptPath args... nella directory workDir e
	// restituisce stdout+stderr combinati (utile per il logging in caso di errore).
	Run(ctx context.Context, pythonExe, scriptPath string, args []string, workDir string) (output string, err error)
}

type osExecRunner struct{}

// NewOSExecRunner crea uno ScriptRunner basato su os/exec.
func NewOSExecRunner() ScriptRunner {
	return &osExecRunner{}
}

func (r *osExecRunner) Run(ctx context.Context, pythonExe, scriptPath string, args []string, workDir string) (string, error) {
	fullArgs := append([]string{scriptPath}, args...)
	cmd := exec.CommandContext(ctx, pythonExe, fullArgs...)
	cmd.Dir = workDir

	out, err := cmd.CombinedOutput()
	return string(out), err
}
