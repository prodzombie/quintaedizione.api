package parser

import "context"

// ParsedEntity contiene il JSON normalizzato estratto dal LLM
// per una singola entità (es: un incantesimo, un mostro, ecc.)
type ParsedEntity struct {
	Tipo   string                 // "incantesimo", "mostro", ecc.
	ID     string                 // id generato dal normalizer
	Dati   map[string]interface{} // JSON normalizzato conforme allo swagger
	RawLLM string                 // risposta grezza del LLM (per debug)
}

// Parser definisce l'interfaccia per il parsing del testo
type Parser interface {
	// ParseChunk è il metodo generico per LLM puro
	// usato da: classi, specie, background, talenti, condizioni, maestrie, regole
	ParseChunk(ctx context.Context, tipo string, testo string) ([]ParsedEntity, error)

	// ParseMostroConBase usa rule-based pre-processing + LLM
	// datiBase contiene CA, caratteristiche, GS già estratti dallo stat block
	ParseMostroConBase(
		ctx context.Context,
		testo string,
		datiBase map[string]interface{},
	) ([]ParsedEntity, error)

	// ParseIncantesimoConBase usa rule-based pre-processing + LLM
	// datiBase contiene livello, scuola, tempo, gittata, componenti, durata già estratti
	ParseIncantesimoConBase(
		ctx context.Context,
		testo string,
		datiBase map[string]interface{},
	) ([]ParsedEntity, error)
}