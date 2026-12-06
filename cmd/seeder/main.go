package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/lib/pq"
	"quintaedizione.api/internal/seeder"
	"quintaedizione.api/internal/seeder/extractor"
	"quintaedizione.api/internal/seeder/parser"
	"quintaedizione.api/internal/seeder/state"
	"quintaedizione.api/internal/seeder/writer"
)

func main() {
	pdfPath  := flag.String("pdf", "assets/srd/srd-5e-2024.pdf", "Percorso del PDF da parsare")
	tipiStr  := flag.String("tipi", "all", "Tipi da importare: all oppure lista separata da virgola (es: mostri,incantesimi)")
	entita   := flag.String("entita", "", "Nome specifico da estrarre (es: \"palla di fuoco\", \"goblin\"). Richiede -tipi con un solo tipo.")
	dryRun   := flag.Bool("dry-run", false, "Esegui senza scrivere nel DB")
	reset    := flag.Bool("reset", false, "Resetta lo stato e riesegui tutto da capo")
	debugPdf := flag.Int("debug-pdf", 0, "Stampa il testo grezzo delle prime N pagine del PDF")
	flag.Parse()

	// Validazione: -entita richiede un solo tipo
	if *entita != "" {
		tipi := parseTipi(*tipiStr)
		if len(tipi) != 1 || tipi[0] == "all" {
			log.Fatalf("Il flag -entita richiede esattamente un tipo specificato con -tipi (es: -tipi incantesimi -entita \"palla di fuoco\")")
		}
	}

	db, err := newDBConnection()
	if err != nil {
		log.Fatalf("errore connessione DB: %v", err)
	}
	defer db.Close()

	ext := extractor.NewPDFExtractor()
	ext.DebugPages = *debugPdf

	par    := parser.NewAnthropicParser(os.Getenv("ANTHROPIC_API_KEY"))
	stateM := state.NewPostgresStateManager(db)
	wri    := writer.NewPostgresWriter(db)

	pipeline := seeder.NewPipeline(seeder.PipelineConfig{
		PDFPath:      *pdfPath,
		Tipi:         parseTipi(*tipiStr),
		EntitaFiltro: *entita,
		DryRun:       *dryRun,
		Reset:        *reset,
		Extractor:    ext,
		Parser:       par,
		StateManager: stateM,
		Writer:       wri,
	})

	ctx := context.Background()

	if *entita != "" {
		log.Printf("Avvio seeder — PDF: %s, Tipi: %s, Entità: \"%s\", DryRun: %v",
			*pdfPath, *tipiStr, *entita, *dryRun)
	} else {
		log.Printf("Avvio seeder — PDF: %s, Tipi: %s, DryRun: %v",
			*pdfPath, *tipiStr, *dryRun)
	}

	if err := pipeline.Run(ctx); err != nil {
		log.Fatalf("errore pipeline: %v", err)
	}

	fonte := filepath.Base(*pdfPath)
	printReport(db, fonte)

	log.Println("Seeder completato con successo!")
}

func parseTipi(tipiStr string) []string {
	if tipiStr == "all" {
		return []string{
			"oggetti", "incantesimi", "mostri", "specie",
			"classi", "background", "talenti", "condizioni",
			"maestrie", "regole",
		}
	}
	result := []string{}
	for _, t := range strings.Split(tipiStr, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			result = append(result, t)
		}
	}
	return result
}

func newDBConnection() (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5433"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", ""),
		getEnv("DB_NAME", "DND_5E_2024"),
		getEnv("DB_SSLMODE", "disable"),
	)
	return sql.Open("postgres", dsn)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func printReport(db *sql.DB, fonte string) {
	rows, err := db.Query(`
		SELECT tipo_entita, stato, elementi_inseriti,
		       totale_pagine, pagine_elaborate
		FROM seeder_state
		WHERE fonte = $1
		ORDER BY tipo_entita
	`, fonte)
	if err != nil {
		log.Printf("WARN printReport: %v", err)
		return
	}
	defer rows.Close()

	log.Println("\n========== REPORT SEEDER ==========")
	log.Printf("%-20s %-12s %-10s %-15s",
		"Tipo", "Stato", "Inseriti", "Pagine")
	log.Println(strings.Repeat("-", 60))

	for rows.Next() {
		var tipo, stato string
		var inseriti, totalePagine, pagineElaborate int
		if err := rows.Scan(&tipo, &stato, &inseriti,
			&totalePagine, &pagineElaborate); err != nil {
			continue
		}
		log.Printf("%-20s %-12s %-10d %d/%d",
			tipo, stato, inseriti, pagineElaborate, totalePagine)
	}
	log.Println("====================================")
}