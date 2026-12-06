// Package pyseed orchestra il seeding "v2" del database: genera (se
// necessario) e carica il seed SQL prodotto dalla pipeline Python
// (srd_preprocessor.py + srd_to_db.py) presente in assets/srd/, come
// alternativa più veloce ed economica alla pipeline Go+Claude esistente in
// internal/seeder/.
package pyseed

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Config raccoglie tutto ciò che serve all'Orchestrator per completare il
// seeding: percorsi su disco, comandi Python da eseguire e le dipendenze
// (SchemaChecker/Runner/Loader) astratte dietro interfacce per la testabilità.
type Config struct {
	// SchemaMigrationFile è il file SQL da eseguire per creare lo schema se
	// le tabelle target non esistono ancora (es. db/migrations/srd_tables_migration).
	SchemaMigrationFile string
	SchemaChecker       SchemaChecker

	// PrimarySeedFile è il seed SQL già pronto da caricare se presente
	// (es. db/seed/primary/seed_completo.sql). Gli script Python vengono
	// invocati esclusivamente se questo file non esiste ancora su disco.
	PrimarySeedFile string

	// ScriptsDir è la working directory in cui lanciare i sottoprocessi
	// Python (deve contenere srd_preprocessor.py, srd_sezioni.py, srd_to_db.py).
	ScriptsDir         string
	PreprocessorScript string
	MapperScript       string

	// SourcePDFPath è il PDF della SRD passato a srd_preprocessor.py.
	SourcePDFPath string
	// IntermediateJSONPath è il file JSON intermedio prodotto da
	// srd_preprocessor.py e consumato da srd_to_db.py.
	IntermediateJSONPath string
	// OutputDir è la cartella in cui srd_to_db.py scrive seed_completo.sql
	// (dovrebbe coincidere con la directory di PrimarySeedFile).
	OutputDir string

	PythonCandidates []string
	Runner           ScriptRunner
	Loader           SQLLoader
}

// Orchestrator esegue il flusso di seeding v2.
type Orchestrator struct {
	cfg Config
}

// NewOrchestrator crea un Orchestrator con la configurazione data.
func NewOrchestrator(cfg Config) *Orchestrator {
	return &Orchestrator{cfg: cfg}
}

// Run tenta il flusso v2 (schema + seed via Python/SQL). Restituisce un
// errore non-nil se una qualunque fase fallisce: il chiamante deve
// interpretare l'errore come segnale di fallback alla pipeline Go+Claude.
func (o *Orchestrator) Run(ctx context.Context) error {
	exists, err := o.cfg.SchemaChecker.TablesExist(ctx)
	if err != nil {
		return fmt.Errorf("pyseed: verifica schema: %w", err)
	}
	if !exists {
		if err := o.cfg.Loader.LoadFile(ctx, o.cfg.SchemaMigrationFile); err != nil {
			return fmt.Errorf("pyseed: creazione schema: %w", err)
		}
	}

	if _, err := os.Stat(o.cfg.PrimarySeedFile); err == nil {
		return o.cfg.Loader.LoadFile(ctx, o.cfg.PrimarySeedFile)
	}

	pythonExe, err := ResolvePythonExecutable(ctx, o.cfg.PythonCandidates)
	if err != nil {
		return fmt.Errorf("pyseed: python non disponibile: %w", err)
	}

	if err := o.runPreprocessor(ctx, pythonExe); err != nil {
		return fmt.Errorf("pyseed: preprocessor fallito: %w", err)
	}
	if err := o.runMapper(ctx, pythonExe); err != nil {
		return fmt.Errorf("pyseed: mapper fallito: %w", err)
	}

	return o.cfg.Loader.LoadFile(ctx, o.cfg.PrimarySeedFile)
}

// runPreprocessor e runMapper passano ai sottoprocessi Python percorsi
// assoluti: cmd.Dir viene impostato su ScriptsDir (necessario perché
// srd_preprocessor.py fa "import srd_sezioni", modulo bare risolto rispetto
// alla working directory), quindi un percorso relativo negli argomenti
// verrebbe interpretato rispetto a ScriptsDir e non alla cwd del processo Go.
func (o *Orchestrator) runPreprocessor(ctx context.Context, pythonExe string) error {
	pdfPath, err := filepath.Abs(o.cfg.SourcePDFPath)
	if err != nil {
		return fmt.Errorf("Abs SourcePDFPath: %w", err)
	}
	jsonPath, err := filepath.Abs(o.cfg.IntermediateJSONPath)
	if err != nil {
		return fmt.Errorf("Abs IntermediateJSONPath: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(jsonPath), 0o755); err != nil {
		return fmt.Errorf("MkdirAll IntermediateJSONPath: %w", err)
	}

	args := []string{"-i", pdfPath, "-o", jsonPath, "-t", "tutti"}
	out, err := o.cfg.Runner.Run(ctx, pythonExe, o.cfg.PreprocessorScript, args, o.cfg.ScriptsDir)
	if err != nil {
		return fmt.Errorf("%w — output: %s", err, out)
	}
	return nil
}

func (o *Orchestrator) runMapper(ctx context.Context, pythonExe string) error {
	jsonPath, err := filepath.Abs(o.cfg.IntermediateJSONPath)
	if err != nil {
		return fmt.Errorf("Abs IntermediateJSONPath: %w", err)
	}
	outDir, err := filepath.Abs(o.cfg.OutputDir)
	if err != nil {
		return fmt.Errorf("Abs OutputDir: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("MkdirAll OutputDir: %w", err)
	}

	args := []string{"-i", jsonPath, "-o", outDir}
	out, err := o.cfg.Runner.Run(ctx, pythonExe, o.cfg.MapperScript, args, o.cfg.ScriptsDir)
	if err != nil {
		return fmt.Errorf("%w — output: %s", err, out)
	}
	return nil
}
