package pyseed

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeSchemaChecker struct {
	exists bool
	err    error
	calls  int
}

func (f *fakeSchemaChecker) TablesExist(ctx context.Context) (bool, error) {
	f.calls++
	return f.exists, f.err
}

type runnerCall struct {
	scriptPath string
	args       []string
}

type fakeScriptRunner struct {
	calls []runnerCall
	errs  map[string]error // scriptPath -> errore da restituire
}

func (f *fakeScriptRunner) Run(ctx context.Context, pythonExe, scriptPath string, args []string, workDir string) (string, error) {
	f.calls = append(f.calls, runnerCall{scriptPath: scriptPath, args: args})
	if f.errs != nil {
		if err, ok := f.errs[scriptPath]; ok {
			return "errore simulato", err
		}
	}
	return "ok", nil
}

type fakeSQLLoader struct {
	loaded []string
	errs   map[string]error // path -> errore da restituire
}

func (f *fakeSQLLoader) LoadFile(ctx context.Context, path string) error {
	f.loaded = append(f.loaded, path)
	if f.errs != nil {
		if err, ok := f.errs[path]; ok {
			return err
		}
	}
	return nil
}

func newTestConfig(t *testing.T, schema *fakeSchemaChecker, runner *fakeScriptRunner, loader *fakeSQLLoader, primarySeedExists bool) Config {
	t.Helper()
	dir := t.TempDir()
	primarySeedFile := filepath.Join(dir, "seed_completo.sql")
	if primarySeedExists {
		require.NoError(t, os.WriteFile(primarySeedFile, []byte("SELECT 1;"), 0o644))
	}

	return Config{
		SchemaMigrationFile:  filepath.Join(dir, "srd_tables_migration"),
		SchemaChecker:        schema,
		PrimarySeedFile:      primarySeedFile,
		ScriptsDir:           dir,
		PreprocessorScript:   "srd_preprocessor.py",
		MapperScript:         "srd_to_db.py",
		SourcePDFPath:        filepath.Join(dir, "srd.pdf"),
		IntermediateJSONPath: filepath.Join(dir, "output_completo.json"),
		OutputDir:            dir,
		PythonCandidates:     []string{"python"},
		Runner:               runner,
		Loader:               loader,
	}
}

func TestRun_SchemaAssente_CreaSchemaPrimaDelSeed(t *testing.T) {
	schema := &fakeSchemaChecker{exists: false}
	runner := &fakeScriptRunner{}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, true)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{cfg.SchemaMigrationFile, cfg.PrimarySeedFile}, loader.loaded)
	assert.Empty(t, runner.calls, "python non deve essere invocato se il seed esiste già")
}

func TestRun_SchemaGiaPresente_NonRicreato(t *testing.T) {
	schema := &fakeSchemaChecker{exists: true}
	runner := &fakeScriptRunner{}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, true)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{cfg.PrimarySeedFile}, loader.loaded)
}

func TestRun_SchemaCheckerInErrore_PropagaEFermaTutto(t *testing.T) {
	schema := &fakeSchemaChecker{err: errors.New("connessione db persa")}
	runner := &fakeScriptRunner{}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, true)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.Error(t, err)
	assert.Empty(t, loader.loaded)
	assert.Empty(t, runner.calls)
}

func TestRun_SeedAssente_EseguePreprocessorPoiMapperPoiCarica(t *testing.T) {
	schema := &fakeSchemaChecker{exists: true}
	runner := &fakeScriptRunner{}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, false)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.NoError(t, err)
	require.Len(t, runner.calls, 2)
	assert.Equal(t, "srd_preprocessor.py", runner.calls[0].scriptPath)
	assert.Equal(t, "srd_to_db.py", runner.calls[1].scriptPath)
	assert.Contains(t, runner.calls[0].args, "tutti")
	assert.Equal(t, []string{cfg.PrimarySeedFile}, loader.loaded)
}

func TestRun_PreprocessorFallisce_MapperELoaderMaiChiamati(t *testing.T) {
	schema := &fakeSchemaChecker{exists: true}
	runner := &fakeScriptRunner{errs: map[string]error{"srd_preprocessor.py": errors.New("pdf non leggibile")}}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, false)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.Error(t, err)
	assert.Len(t, runner.calls, 1)
	assert.Empty(t, loader.loaded)
}

func TestRun_MapperFallisce_LoaderMaiChiamato(t *testing.T) {
	schema := &fakeSchemaChecker{exists: true}
	runner := &fakeScriptRunner{errs: map[string]error{"srd_to_db.py": errors.New("json malformato")}}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, false)

	err := NewOrchestrator(cfg).Run(context.Background())

	require.Error(t, err)
	assert.Len(t, runner.calls, 2)
	assert.Empty(t, loader.loaded)
}

func TestRun_LoaderFallisceSulSeed_ErrorePropagato(t *testing.T) {
	schema := &fakeSchemaChecker{exists: true}
	runner := &fakeScriptRunner{}
	loader := &fakeSQLLoader{}
	cfg := newTestConfig(t, schema, runner, loader, true)
	loader.errs = map[string]error{cfg.PrimarySeedFile: errors.New("sintassi sql non valida")}

	err := NewOrchestrator(cfg).Run(context.Background())

	require.Error(t, err)
}

func TestResolvePythonExecutable_NessunCandidatoDisponibile(t *testing.T) {
	_, err := ResolvePythonExecutable(context.Background(), []string{"python-non-esistente-xyz"})
	require.Error(t, err)
}
