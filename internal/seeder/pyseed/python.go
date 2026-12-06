package pyseed

import (
	"context"
	"fmt"
	"os/exec"
)

// ResolvePythonExecutable prova ogni candidato in ordine, verificando con
// "<candidate> --version" che l'interprete sia realmente disponibile.
// Restituisce il primo che risponde senza errore.
func ResolvePythonExecutable(ctx context.Context, candidates []string) (string, error) {
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		cmd := exec.CommandContext(ctx, candidate, "--version")
		if err := cmd.Run(); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("ResolvePythonExecutable: nessun interprete python trovato tra i candidati %v", candidates)
}
