package seeder

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"quintaedizione.api/internal/seeder/extractor"
	"quintaedizione.api/internal/seeder/normalizer"
	"quintaedizione.api/internal/seeder/parser"
	"quintaedizione.api/internal/seeder/state"
	"quintaedizione.api/internal/seeder/writer"
)

const ChunkSize = 5

// PipelineConfig contiene la configurazione della pipeline
type PipelineConfig struct {
	PDFPath      string
	Tipi         []string
	// EntitaFiltro: se valorizzato, estrae solo l'entità con questo nome
	// Es: "palla di fuoco", "goblin", "guerriero"
	// Case-insensitive, confronto parziale (contains)
	EntitaFiltro string
	DryRun       bool
	Reset        bool
	Extractor    *extractor.PDFExtractor
	Parser       parser.Parser
	StateManager state.StateManager
	Writer       writer.Writer
}

type Pipeline struct {
	cfg PipelineConfig
}

func NewPipeline(cfg PipelineConfig) *Pipeline {
	return &Pipeline{cfg: cfg}
}

// Run è l'entry point della pipeline
func (p *Pipeline) Run(ctx context.Context) error {
	fonte := filepath.Base(p.cfg.PDFPath)

	log.Printf("Estrazione testo dal PDF: %s", p.cfg.PDFPath)
	//old version
	pages, err := p.cfg.Extractor.ExtractAll(p.cfg.PDFPath)
	if err != nil {
		return fmt.Errorf("Pipeline.Run ExtractAll: %w", err)
	}
	log.Printf("Estratte %d pagine", len(pages))

	sezioni := p.cfg.Extractor.Segmenta(pages)
	//new version
	//sezioni, err := p.cfg.Extractor.ExtractAndSegment(p.cfg.PDFPath)
	//if err != nil {
		//return fmt.Errorf("Pipeline.Run ExtractAndSegment: %w", err)
	//}
	
	log.Printf("Identificate %d sezioni totali", len(sezioni))

	for _, tipo := range p.cfg.Tipi {
		if err := p.processTipo(ctx, tipo, fonte, sezioni); err != nil {
			log.Printf("ERRORE tipo %s: %v", tipo, err)
			p.cfg.StateManager.MarkFailed(ctx, tipo, fonte, err.Error())
			continue
		}
	}

	return nil
}

// processTipo gestisce l'elaborazione completa di un tipo di entità
func (p *Pipeline) processTipo(
	ctx context.Context,
	tipo, fonte string,
	sezioni []extractor.Sezione,
) error {
	// Idempotenza — salta se già completato
	// (ma non se stiamo cercando un'entità specifica — in quel caso riesegui sempre)
	if p.cfg.EntitaFiltro == "" && !p.cfg.Reset {
		completed, err := p.cfg.StateManager.IsCompleted(ctx, tipo, fonte)
		if err != nil {
			return fmt.Errorf("processTipo IsCompleted: %w", err)
		}
		if completed {
			log.Printf("Tipo %s già completato — skip (usa --reset per rieseguire)", tipo)
			return nil
		}
	} else if p.cfg.Reset {
		p.cfg.StateManager.Reset(ctx, tipo, fonte)
	}

	// Filtra le sezioni per tipo
	sezioniFiltrate := filtraSezioniPerTipo(sezioni, tipo)
	log.Printf("Tipo %s: %d sezioni trovate", tipo, len(sezioniFiltrate))

	// ✅ Se è specificata un'entità, filtra ulteriormente per nome
	if p.cfg.EntitaFiltro != "" {
		sezioniFiltrate = filtraSezioniPerNome(sezioniFiltrate, p.cfg.EntitaFiltro)
		log.Printf("Tipo %s: %d sezioni dopo filtro nome \"%s\"",
			tipo, len(sezioniFiltrate), p.cfg.EntitaFiltro)

		if len(sezioniFiltrate) == 0 {
			log.Printf("ATTENZIONE: nessuna sezione trovata per \"%s\" — provo ricerca full-text",
				p.cfg.EntitaFiltro)
			// Fallback: cerca in tutto il testo del tipo
			sezioniFiltrate = ricercaFullText(sezioni, tipo, p.cfg.EntitaFiltro)
			log.Printf("Tipo %s: %d sezioni trovate con full-text search", tipo, len(sezioniFiltrate))
		}
	}

	if len(sezioniFiltrate) == 0 {
		log.Printf("Tipo %s: nessuna sezione da elaborare", tipo)
		return nil
	}

	p.cfg.StateManager.MarkInProgress(ctx, tipo, fonte, len(sezioniFiltrate))

	validator := normalizer.NewCrossValidator()
	totalInserted := 0
	totalSkipped := 0

	for i, sezione := range sezioniFiltrate {
		log.Printf("  Sezione %d/%d (pagina %d) — tipo: %s",
			i+1, len(sezioniFiltrate), sezione.Pagina, tipo)

		// Step 1: Parse
		entities, err := p.parseSezione(ctx, tipo, sezione)
		if err != nil {
			log.Printf("  WARN sezione %d parse: %v", i+1, err)
			continue
		}

		if len(entities) == 0 {
			log.Printf("  Sezione %d: nessuna entità trovata", i+1)
			continue
		}

		log.Printf("  Sezione %d: trovate %d entità raw", i+1, len(entities))

		// ✅ Filtra per nome anche sulle entità estratte dal LLM
		if p.cfg.EntitaFiltro != "" {
			entities = filtraEntitaPerNome(entities, p.cfg.EntitaFiltro)
			log.Printf("  Sezione %d: %d entità dopo filtro nome", i+1, len(entities))
		}

		if len(entities) == 0 {
			continue
		}

		// Step 2: Normalizza
		normalizzate := p.normalizzaEntita(entities, tipo)

		// Step 3: Valida
		validate := p.validaEntita(ctx, normalizzate, tipo, validator)

		log.Printf("  Sezione %d: %d valide, %d scartate",
			i+1, len(validate), len(entities)-len(validate))

		// Step 4: Scrivi nel DB
		if !p.cfg.DryRun {
			inserted, err := p.cfg.Writer.WriteAll(ctx, validate)
			if err != nil {
				log.Printf("  WARN sezione %d write: %v", i+1, err)
			}
			totalInserted += inserted
			totalSkipped += len(validate) - inserted
		} else {
			log.Printf("  DRY RUN — non scrivo nel DB (%d entità)", len(validate))
			for _, e := range validate {
				logEntita(e)
			}
			totalInserted += len(validate)
		}

		p.cfg.StateManager.UpdateProgress(ctx, tipo, fonte, i+1, totalInserted)
	}

	p.cfg.StateManager.MarkCompleted(ctx, tipo, fonte, totalInserted)
	log.Printf("Completato tipo %s — %d inseriti, %d saltati",
		tipo, totalInserted, totalSkipped)

	return nil
}

// parseSezione usa rule-based + LLM in base al tipo
func (p *Pipeline) parseSezione(
	ctx context.Context,
	tipo string,
	sezione extractor.Sezione,
) ([]parser.ParsedEntity, error) {
	switch tipo {
	case "mostri":
		datiBase := extractor.ParseStatBlock(sezione.Testo)
		return p.cfg.Parser.ParseMostroConBase(ctx, sezione.Testo, datiBase)
	case "incantesimi":
		datiBase := extractor.ParseIncantesimoHeader(sezione.Testo)
		return p.cfg.Parser.ParseIncantesimoConBase(ctx, sezione.Testo, datiBase)
	default:
		return p.cfg.Parser.ParseChunk(ctx, tipo, sezione.Testo)
	}
}

// normalizzaEntita applica il normalizer e restituisce solo le entità valide
func (p *Pipeline) normalizzaEntita(
	entities []parser.ParsedEntity,
	tipo string,
) []parser.ParsedEntity {
	valide := make([]parser.ParsedEntity, 0, len(entities))

	for _, entity := range entities {
		result, err := normalizer.Normalize(tipo, entity.Dati)
		if err != nil {
			log.Printf("    SKIP [%s] errore normalizer: %v", entity.ID, err)
			continue
		}

		if result.HasErrors() {
			log.Printf("    SKIP [%s] validazione fallita: %v",
				entity.ID, result.Errors)
			continue
		}

		entity.Dati = result.Data
		if id, ok := result.Data["id"].(string); ok && id != "" {
			entity.ID = id
		}

		if len(result.Warnings) > 0 {
			log.Printf("    WARN [%s]: %v", entity.ID, result.Warnings)
		}

		valide = append(valide, entity)
	}

	return valide
}

// validaEntita applica il cross-validator
func (p *Pipeline) validaEntita(
	ctx context.Context,
	entities []parser.ParsedEntity,
	tipo string,
	validator *normalizer.CrossValidator,
) []parser.ParsedEntity {
	valide := make([]parser.ParsedEntity, 0, len(entities))

	for _, entity := range entities {
		errori := validator.Valida(ctx, tipo, entity.Dati)
		if len(errori) > 0 {
			log.Printf("    WARN validate [%s]: %v", entity.ID, errori)
		}
		valide = append(valide, entity)
	}

	return valide
}

// ============================================================================
// FILTRI
// ============================================================================

// filtraSezioniPerTipo restituisce le sezioni pertinenti al tipo
func filtraSezioniPerTipo(sezioni []extractor.Sezione, tipo string) []extractor.Sezione {
	tipoSezione := tipoToSezioneType(tipo)

	if tipoSezione == "" {
		// Tipi senza sezione dedicata: usa sezioni non classificate
		var generiche []extractor.Sezione
		for _, s := range sezioni {
			if s.Tipo == "" || s.Tipo == extractor.SezioneRegola {
				generiche = append(generiche, s)
			}
		}
		return generiche
	}

	var filtrate []extractor.Sezione
	for _, s := range sezioni {
		if s.Tipo == tipoSezione {
			filtrate = append(filtrate, s)
		}
	}
	return filtrate
}

// filtraSezioniPerNome filtra le sezioni il cui HEADER contiene il nome cercato.
//
// Cerca solo nelle prime righe della sezione (l'header del mostro/incantesimo),
// non nel testo completo — così evita falsi positivi dove il nome appare
// solo come riferimento nel corpo del testo (es: "...simile a un mimic...").
//
// Quante righe costituiscono l'"header" dipende dal tipo:
//   - Mostro:      le prime 3 righe (nome, tipo+taglia, CA)
//   - Incantesimo: le prime 2 righe (nome, scuola+livello)
//   - Altri:       le prime 2 righe
func filtraSezioniPerNome(sezioni []extractor.Sezione, nome string) []extractor.Sezione {
	nomeLower := strings.ToLower(strings.TrimSpace(nome))
	var filtrate []extractor.Sezione

	for _, s := range sezioni {
		if nomeNellHeader(s, nomeLower) {
			filtrate = append(filtrate, s)
		}
	}

	return filtrate
}

// nomeNellHeader controlla se il nome cercato è nell'header della sezione.
// L'header è definito come le prime righe non vuote della sezione.
func nomeNellHeader(s extractor.Sezione, nomeLower string) bool {
	// Numero di righe header da considerare per tipo
	righeHeader := 3
	if s.Tipo == extractor.SezioneIncantesimo {
		righeHeader = 2
	}

	lines := strings.Split(s.Testo, "\n")
	righeNonVuote := 0
	
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		righeNonVuote++

		// Controlla se questa riga dell'header contiene il nome
		if strings.Contains(strings.ToLower(line), nomeLower) {
			return true
		}

		// Smetti di cercare dopo le righe header
		if righeNonVuote >= righeHeader {
			break
		}
	}

	return false
}

// ricercaFullText cerca il nome nell'header di tutte le sezioni (fallback).
// Usato quando filtraSezioniPerNome non trova nulla — può indicare che
// la segmentazione non ha identificato correttamente il tipo della sezione.
func ricercaFullText(sezioni []extractor.Sezione, tipo, nome string) []extractor.Sezione {
	nomeLower := strings.ToLower(strings.TrimSpace(nome))
	var trovate []extractor.Sezione

	for _, s := range sezioni {
		// Cerca nell'header anche delle sezioni di tipo diverso o non classificate
		if nomeNellHeader(s, nomeLower) {
			sezioneConTipo := s
			sezioneConTipo.Tipo = tipoToSezioneType(tipo)
			trovate = append(trovate, sezioneConTipo)
		}
	}

	return trovate
}

// filtraEntitaPerNome filtra le ParsedEntity estratte dal LLM per nome
// Confronto case-insensitive e parziale
func filtraEntitaPerNome(entities []parser.ParsedEntity, nome string) []parser.ParsedEntity {
	nomeLower := strings.ToLower(strings.TrimSpace(nome))
	var filtrate []parser.ParsedEntity

	for _, e := range entities {
		// Controlla il campo "nome" nell'entità
		if nomeEntita, ok := e.Dati["nome"].(string); ok {
			if strings.Contains(strings.ToLower(nomeEntita), nomeLower) {
				filtrate = append(filtrate, e)
				continue
			}
		}
		// Controlla anche l'ID
		if strings.Contains(strings.ToLower(e.ID), nomeLower) {
			filtrate = append(filtrate, e)
			continue
		}
		// Per le condizioni il nome è in nome.tipo-di-condizione
		if nomeMap, ok := e.Dati["nome"].(map[string]interface{}); ok {
			if tipoCond, ok := nomeMap["tipo-di-condizione"].(string); ok {
				if strings.Contains(strings.ToLower(tipoCond), nomeLower) {
					filtrate = append(filtrate, e)
					continue
				}
			}
		}
	}

	return filtrate
}

// logEntita stampa il contenuto di un'entità (per dry-run)
func logEntita(e parser.ParsedEntity) {
	log.Printf("    [DRY-RUN] Entità estratta:")
	log.Printf("      Tipo: %s", e.Tipo)
	log.Printf("      ID:   %s", e.ID)
	if nome, ok := e.Dati["nome"].(string); ok {
		log.Printf("      Nome: %s", nome)
	}
	// Stampa campi chiave per tipo
	switch e.Tipo {
	case "incantesimi":
		if livello, ok := e.Dati["livello"]; ok {
			log.Printf("      Livello: %v", livello)
		}
		if scuola, ok := e.Dati["scuola-di-magia"].(string); ok {
			log.Printf("      Scuola: %s", scuola)
		}
	case "mostri":
		if gs, ok := e.Dati["grado-sfida"]; ok {
			log.Printf("      GS: %v", gs)
		}
		if tipo, ok := e.Dati["tipo-creatura"].(string); ok {
			log.Printf("      Tipo: %s", tipo)
		}
	}
}

// tipoToSezioneType mappa il tipo entità al tipo di sezione PDF
func tipoToSezioneType(tipo string) extractor.SezioneType {
	mappa := map[string]extractor.SezioneType{
		"mostri":      extractor.SezioneMostro,
		"incantesimi": extractor.SezioneIncantesimo,
		"classi":      extractor.SezioneClasse,
		"specie":      extractor.SezioneSpecie,
	}
	return mappa[tipo]
}