package pdf

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// La scheda ufficiale del personaggio: il modulo che la fase 7 compilerà.
const scheda = "../../assets/scheda_personaggio/dnd_5e_2024/Scheda Personaggio 2024 Editabile.pdf"

func leggiScheda(t *testing.T) []byte {
	t.Helper()
	dati, err := os.ReadFile(filepath.FromSlash(scheda))
	if err != nil {
		t.Skipf("scheda non disponibile: %v", err)
	}
	return dati
}

func TestCampiModulo_SchedaUfficiale(t *testing.T) {
	campi, err := CampiModulo(context.Background(), bytes.NewReader(leggiScheda(t)))
	if err != nil {
		t.Fatal(err)
	}
	perTipo := map[string]int{}
	ids := map[string]bool{}
	for _, c := range campi {
		perTipo[c.Tipo]++
		if c.ID == "" || ids[c.ID] {
			t.Errorf("ID mancante o ripetuto: %+v", c)
		}
		ids[c.ID] = true
		if len(c.Pagine) == 0 || c.Pagine[0] < 1 || c.Pagine[0] > 2 {
			t.Errorf("campo fuori dalle due pagine della scheda: %+v", c)
		}
	}
	t.Logf("%d campi: %v", len(campi), perTipo)
	if len(campi) != 410 {
		t.Errorf("campi = %d, attesi 410", len(campi))
	}
}

// La prova della fase 4: ogni campo di testo compilato con il proprio ID,
// ogni casella spuntata, due pagine disegnate da zero in coda. Il documento
// riletto deve restituire gli stessi valori.
func TestCompilaModulo_OgniCampoConIlSuoNome(t *testing.T) {
	ctx := context.Background()
	originale := leggiScheda(t)
	campi, err := CampiModulo(ctx, bytes.NewReader(originale))
	if err != nil {
		t.Fatal(err)
	}
	valori := map[string]string{}
	for _, c := range campi {
		switch c.Tipo {
		case CampoTesto:
			valori[c.ID] = c.ID
		case CampoCasella:
			valori[c.ID] = "true"
		}
	}
	var compilata bytes.Buffer
	if err := CompilaModulo(ctx, bytes.NewReader(originale), &compilata, valori); err != nil {
		t.Fatal(err)
	}

	riletti, err := CampiModulo(ctx, bytes.NewReader(compilata.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if len(riletti) != len(campi) {
		t.Fatalf("campi dopo la compilazione = %d, prima %d", len(riletti), len(campi))
	}
	diversi := 0
	for _, c := range riletti {
		if atteso, ok := valori[c.ID]; ok && c.Valore != atteso {
			if diversi++; diversi <= 5 {
				t.Errorf("campo %s (%s): valore %q, atteso %q", c.ID, c.Tipo, c.Valore, atteso)
			}
		}
	}
	if diversi > 0 {
		t.Errorf("%d campi con un valore diverso da quello scritto", diversi)
	}

	// pagine supplementari in coda
	extra := NuovePagine(15)
	extra.AddPage()
	extra.SetFont("Helvetica", "B", 16)
	extra.Cell(0, 10, extra.Testo("Pagina supplementare — privilegi e capacità"))
	extra.AddPage()
	extra.SetFont("Helvetica", "", 11)
	extra.MultiCell(0, 6, extra.Testo("Qui va ciò che nella scheda non entra: è già così, perché più giù non c'è."), "", "L", false)
	pagine, err := extra.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	var unito bytes.Buffer
	if err := Unisci(ctx, &unito, bytes.NewReader(compilata.Bytes()), bytes.NewReader(pagine)); err != nil {
		t.Fatal(err)
	}
	n, err := NumeroPagine(ctx, bytes.NewReader(unito.Bytes()))
	if err != nil || n != 4 {
		t.Errorf("pagine = %d (%v), attese 4", n, err)
	}
	dopo, err := CampiModulo(ctx, bytes.NewReader(unito.Bytes()))
	if err != nil || len(dopo) != len(campi) {
		t.Errorf("dopo l'unione i campi sono %d (%v), attesi %d", len(dopo), err, len(campi))
	}

	// PROVA_PDF_DIR=<cartella>: lascia i documenti da guardare
	if dir := os.Getenv("PROVA_PDF_DIR"); dir != "" {
		for nome, dati := range map[string][]byte{"scheda_compilata.pdf": compilata.Bytes(), "scheda_con_pagine.pdf": unito.Bytes()} {
			if err := os.WriteFile(filepath.Join(dir, nome), dati, 0o644); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestCompilaModulo_CampoSconosciuto(t *testing.T) {
	var out bytes.Buffer
	err := CompilaModulo(context.Background(), bytes.NewReader(leggiScheda(t)), &out, map[string]string{"campo-che-non-esiste": "x"})
	if err == nil || !strings.Contains(err.Error(), "campo-che-non-esiste") {
		t.Errorf("errore = %v", err)
	}
}
