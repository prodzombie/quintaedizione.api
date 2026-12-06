package deck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/incantesimi"
	"quintaedizione.api/internal/pdf"
)

// catalogo legge gli incantesimi del seed nella forma dello swagger.
func catalogo(t *testing.T) []incantesimi.Incantesimo {
	t.Helper()
	// SEED_JSON=<file>: un conforme_swagger.json non ancora promosso
	percorso := filepath.FromSlash("../../db/seed/primary/conforme_swagger.json")
	if altro := os.Getenv("SEED_JSON"); altro != "" {
		percorso = altro
	}
	dati, err := os.ReadFile(percorso)
	if err != nil {
		t.Skipf("seed non disponibile: %v", err)
	}
	var tutto struct {
		Incantesimi []incantesimi.Incantesimo `json:"incantesimi"`
	}
	if err := json.Unmarshal(dati, &tutto); err != nil {
		t.Fatal(err)
	}
	// le sintesi curate: stesso file che legge la pipeline
	var sintesi map[string]string
	if dati, err := os.ReadFile(filepath.FromSlash("../../assets/srd/sintesi_incantesimi.json")); err == nil {
		if err := json.Unmarshal(dati, &sintesi); err != nil {
			t.Fatalf("sintesi_incantesimi.json: %v", err)
		}
	}
	for i := range tutto.Incantesimi {
		if s := strings.TrimSpace(sintesi[tutto.Incantesimi[i].Nome]); s != "" {
			tutto.Incantesimi[i].Sintesi = &s
		}
	}
	return tutto.Incantesimi
}

// La verifica della fase 5: ogni incantesimo del catalogo entra in una carta,
// per intero o con la sua sintesi; nessun testo abbreviato.
func TestGeneraCarte_TuttoIlCatalogoEntraInUnaCarta(t *testing.T) {
	inc := catalogo(t)
	if len(inc) < 300 {
		t.Fatalf("incantesimi nel seed: %d", len(inc))
	}
	carte := make([]Carta, 0, len(inc))
	for _, i := range inc {
		carte = append(carte, CartaDa(i, nil))
	}
	documento, esiti, err := GeneraCarte(carte)
	if err != nil {
		t.Fatal(err)
	}
	pagine, err := pdf.NumeroPagine(context.Background(), bytes.NewReader(documento))
	if attese := (len(carte) + cartePerPagina - 1) / cartePerPagina; err != nil || pagine != attese {
		t.Errorf("pagine = %d (%v), attese %d", pagine, err, attese)
	}
	perModo := map[string]int{}
	perCorpo := map[string]int{}
	var abbreviati []string
	lunghezza := map[string]int{}
	for _, i := range inc {
		lunghezza[i.ID] = len([]rune(i.Descrizione))
		if i.EffettiAvanzati != nil {
			lunghezza[i.ID] += len([]rune(*i.EffettiAvanzati))
		}
	}
	for _, e := range esiti {
		perModo[e.Modo]++
		perCorpo[fmt.Sprintf("%.2f", e.Corpo)]++
		if e.Modo == TestoAbbreviato {
			abbreviati = append(abbreviati, fmt.Sprintf("%s (%d)", e.ID, lunghezza[e.ID]))
		}
	}
	t.Logf("testo: %v; corpo: %v", perModo, perCorpo)
	if len(abbreviati) > 0 {
		sort.Strings(abbreviati)
		t.Errorf("%d incantesimi non entrano in una carta e non hanno una sintesi:\n%s", len(abbreviati), strings.Join(abbreviati, "\n"))
	}
	// una sintesi che non serve (il testo intero entra) è un errore del file
	for i, e := range esiti {
		if e.Modo == TestoIntero && inc[i].Sintesi != nil {
			t.Errorf("%s ha una sintesi ma il testo intero entra nella carta", inc[i].Nome)
		}
	}
	if dir := os.Getenv("PROVA_PDF_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "carte_catalogo.pdf"), documento, 0o644); err != nil {
			t.Error(err)
		}
	}
}

// Le sintesi sono testo scritto a mano: ognuna deve corrispondere a un
// incantesimo ed entrare nella carta.
func TestSintesi_CorrispondonoAGliIncantesimi(t *testing.T) {
	inc := catalogo(t)
	nomi := map[string]bool{}
	for _, i := range inc {
		nomi[i.Nome] = true
	}
	dati, err := os.ReadFile(filepath.FromSlash("../../assets/srd/sintesi_incantesimi.json"))
	if err != nil {
		t.Skip("nessun file di sintesi")
	}
	var sintesi map[string]string
	if err := json.Unmarshal(dati, &sintesi); err != nil {
		t.Fatal(err)
	}
	for nome := range sintesi {
		if !nomi[nome] {
			t.Errorf("sintesi per %q: nessun incantesimo con questo nome", nome)
		}
	}
	for _, i := range inc {
		if i.Sintesi == nil {
			continue
		}
		c := CartaDa(i, nil)
		if _, ok := dimensionePer(c, corpoCarta{principale: c.Sintesi}); !ok {
			t.Errorf("la sintesi di %q (%d caratteri) non entra nella carta", i.Nome, len([]rune(c.Sintesi)))
		}
	}
}

func TestCarte_CaratteriDelCatalogo(t *testing.T) {
	visti := map[rune]string{}
	for _, i := range catalogo(t) {
		c := CartaDa(i, nil)
		for _, s := range []string{c.Nome, c.TempoDiLancio, c.Gittata, c.Componenti, c.Durata, c.Descrizione, c.EffettiAvanzati, c.Sintesi} {
			for _, r := range NonStampabili(s) {
				if _, ok := visti[r]; !ok {
					visti[r] = i.Nome
				}
			}
		}
	}
	for r, dove := range visti {
		t.Errorf("carattere %q (U+%04X) non stampabile, es. in %q", r, r, dove)
	}
}

func TestCartaDa(t *testing.T) {
	materiali, avanzati := "un pizzico di zolfo", "I danni aumentano."
	massima, unita, tipoArea := 45.0, "m", "sfera"
	inc := incantesimi.Incantesimo{
		ID: "x", Nome: "Palla di prova", Livello: 3, ScuolaDiMagia: "Invocazione", Rituale: true,
		TempoDiLancio: "azione", Durata: "istantanea", Componenti: []string{"V", "S", "M"},
		ComponentiMateriali: &materiali, EffettiAvanzati: &avanzati, Descrizione: " Testo. ",
		Classi: []string{"mago-dnd-2024", "ignota"}, DocumentazioneRiferimento: "DND 2024",
	}
	inc.Gittata.DistanzaMassima, inc.Gittata.UnitaDiMisura = &massima, &unita
	inc.Area, inc.TipoArea = &common.Misura{Valore: 6, UnitaDiMisura: "m"}, &tipoArea
	c := CartaDa(inc, map[string]string{"mago-dnd-2024": "Mago"})
	attese := map[string]string{
		"tempo": "Azione", "gittata": "45 m (sfera di 6 m)", "componenti": "V, S, M (un pizzico di zolfo)",
		"durata": "Istantanea", "sottotitolo": "Invocazione di 3º livello (rituale)", "classi": "Mago, ignota",
		"etichetta": "Slot di livello superiore.", "descrizione": "Testo.",
	}
	avute := map[string]string{
		"tempo": c.TempoDiLancio, "gittata": c.Gittata, "componenti": c.Componenti, "durata": c.Durata,
		"sottotitolo": c.sottotitolo(), "classi": strings.Join(c.Classi, ", "), "etichetta": c.etichettaAvanzati(),
		"descrizione": c.Descrizione,
	}
	for k, v := range attese {
		if avute[k] != v {
			t.Errorf("%s = %q, atteso %q", k, avute[k], v)
		}
	}
	trucchetto := Carta{Livello: 0, Scuola: "Invocazione"}
	if trucchetto.sottotitolo() != "Trucchetto di Invocazione" || trucchetto.etichettaAvanzati() != "Potenziamento del trucchetto." {
		t.Errorf("trucchetto: %q, %q", trucchetto.sottotitolo(), trucchetto.etichettaAvanzati())
	}
}

func TestComponi_SenzaSintesiAbbrevia(t *testing.T) {
	lungo := strings.Repeat("Questa frase riempie la carta fino a non entrarci più. ", 80)
	c := Carta{ID: "lungo", Nome: "Incantesimo lunghissimo", Livello: 1, Scuola: "Abiurazione", Descrizione: strings.TrimSpace(lungo)}
	corpo, dimensione, modo := componi(c)
	if modo != TestoAbbreviato || dimensione != corpoMinimo || !strings.HasSuffix(corpo.principale, "[...]") {
		t.Fatalf("modo %s, corpo %.2f, fine %q", modo, dimensione, corpo.principale[len(corpo.principale)-10:])
	}
	if !entra(c, corpo, dimensione) {
		t.Error("il testo abbreviato non entra nella carta")
	}
	c.Sintesi = "Una sintesi breve."
	if _, _, modo := componi(c); modo != TestoSintesi {
		t.Errorf("con la sintesi: modo %s", modo)
	}
}
