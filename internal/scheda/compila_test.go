package scheda

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quintaedizione.api/internal/pdf"
)

const percorsoScheda = "../../assets/scheda_personaggio/dnd_5e_2024/Scheda Personaggio 2024 Editabile.pdf"

func leggiScheda(t *testing.T) []byte {
	t.Helper()
	dati, err := os.ReadFile(filepath.FromSlash(percorsoScheda))
	if err != nil {
		t.Skipf("scheda non disponibile: %v", err)
	}
	return dati
}

// La mappa e il modulo devono avere gli stessi campi, dello stesso tipo e
// sulla stessa pagina: né un campo senza chiave, né una chiave senza campo.
func TestCampi_CorrispondonoAlModulo(t *testing.T) {
	campi, err := pdf.CampiModulo(context.Background(), bytes.NewReader(leggiScheda(t)))
	if err != nil {
		t.Fatal(err)
	}
	delModulo := map[string]pdf.Campo{}
	for _, c := range campi {
		delModulo[c.Nome] = c
	}
	chiavi, nomi := map[string]bool{}, map[string]bool{}
	for _, c := range Campi {
		if chiavi[c.Chiave] || nomi[c.Nome] {
			t.Errorf("chiave o nome ripetuti: %+v", c)
		}
		chiavi[c.Chiave], nomi[c.Nome] = true, true
		m, ok := delModulo[c.Nome]
		if !ok {
			t.Errorf("%s: il modulo non ha il campo %q", c.Chiave, c.Nome)
			continue
		}
		tipo := map[string]string{pdf.CampoTesto: CampoTesto, pdf.CampoCasella: CampoCasella}[m.Tipo]
		if tipo != c.Tipo {
			t.Errorf("%s: tipo %q nella mappa, %q nel modulo", c.Chiave, c.Tipo, m.Tipo)
		}
		if len(m.Pagine) == 0 || m.Pagine[0] != c.Pagina {
			t.Errorf("%s: pagina %d nella mappa, %v nel modulo", c.Chiave, c.Pagina, m.Pagine)
		}
	}
	for nome := range delModulo {
		if !nomi[nome] {
			t.Errorf("il campo %q del modulo non ha una chiave", nome)
		}
	}
	if len(Campi) != 410 {
		t.Errorf("campi nella mappa = %d, attesi 410", len(Campi))
	}
}

// Le chiavi che il resto del codice costruisce per numero di riga devono
// esistere tutte.
func TestCampi_ChiaviDelleTabelle(t *testing.T) {
	var attese []string
	for _, c := range []string{"forza", "destrezza", "costituzione", "intelligenza", "saggezza", "carisma"} {
		attese = append(attese, c+"-punteggio", c+"-modificatore", c+"-tiro-salvezza", c+"-tiro-salvezza-competenza")
	}
	for _, a := range []string{"acrobazia", "addestrare-animali", "arcano", "atletica", "furtivita", "indagare", "inganno", "intimidire",
		"intrattenere", "intuizione", "medicina", "natura", "percezione", "persuasione", "rapidita-di-mano", "religione", "sopravvivenza", "storia"} {
		attese = append(attese, "abilita-"+a, "abilita-"+a+"-competenza")
	}
	for i := 1; i <= RigheArmi; i++ {
		for _, col := range []string{"nome", "bonus-o-cd", "danno", "note"} {
			attese = append(attese, fmt.Sprintf("arma-%d-%s", i, col))
		}
	}
	for i := 1; i <= RigheIncantesimi; i++ {
		for _, col := range []string{"livello", "nome", "tempo-di-lancio", "gittata", "concentrazione", "rituale", "materiale", "note"} {
			attese = append(attese, fmt.Sprintf("incantesimo-%d-%s", i, col))
		}
	}
	slot := 0
	for livello, caselle := range CaselleSlot {
		attese = append(attese, fmt.Sprintf("slot-%d-totali", livello+1))
		for i := 1; i <= caselle; i++ {
			attese = append(attese, fmt.Sprintf("slot-%d-speso-%d", livello+1, i))
		}
		if _, troppe := Campo(fmt.Sprintf("slot-%d-speso-%d", livello+1, caselle+1)); troppe {
			t.Errorf("il livello %d ha più caselle di slot di quelle dichiarate", livello+1)
		}
		slot += caselle
	}
	for i := 1; i <= RigheSintonia; i++ {
		attese = append(attese, fmt.Sprintf("sintonia-%d-attiva", i), fmt.Sprintf("sintonia-%d-oggetto", i))
	}
	for _, chiave := range attese {
		if _, ok := Campo(chiave); !ok {
			t.Errorf("manca la chiave %q", chiave)
		}
	}
	if slot != 22 {
		t.Errorf("caselle di slot = %d, attese 22", slot)
	}
}

// Ogni campo compilato con la propria chiave e ogni casella spuntata: il
// documento riletto deve restituire gli stessi valori. Con PROVA_PDF_DIR la
// scheda viene scritta su disco, per guardarla.
func TestCompila_OgniCampoConLaSuaChiave(t *testing.T) {
	ctx := context.Background()
	originale := leggiScheda(t)
	valori := map[string]string{}
	for _, c := range Campi {
		if c.Tipo == CampoCasella {
			valori[c.Chiave] = "true"
		} else {
			valori[c.Chiave] = c.Chiave
		}
	}
	var compilata bytes.Buffer
	if err := Compila(ctx, bytes.NewReader(originale), &compilata, valori); err != nil {
		t.Fatal(err)
	}
	riletti, err := pdf.CampiModulo(ctx, bytes.NewReader(compilata.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	perNome := map[string]string{}
	for _, c := range riletti {
		perNome[c.Nome] = c.Valore
	}
	for _, c := range Campi {
		if perNome[c.Nome] != valori[c.Chiave] {
			t.Errorf("%s: riletto %q, scritto %q", c.Chiave, perNome[c.Nome], valori[c.Chiave])
		}
	}
	if dir := os.Getenv("PROVA_PDF_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "scheda_chiavi.pdf"), compilata.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCompila_Errori(t *testing.T) {
	ctx := context.Background()
	originale := leggiScheda(t)
	err := Compila(ctx, bytes.NewReader(originale), &bytes.Buffer{}, map[string]string{"nome-personaggio": "X", "non-esiste": "Y"})
	if err == nil || !strings.Contains(err.Error(), "non-esiste") {
		t.Errorf("chiave sconosciuta: %v", err)
	}
	err = Compila(ctx, bytes.NewReader(originale), &bytes.Buffer{}, map[string]string{"scudo": "sì"})
	if err == nil || !strings.Contains(err.Error(), "true o false") {
		t.Errorf("casella con un valore che non è vero o falso: %v", err)
	}
	var vuota bytes.Buffer
	if err := Compila(ctx, bytes.NewReader(originale), &vuota, map[string]string{}); err != nil || vuota.Len() == 0 {
		t.Errorf("scheda senza valori: %v, %d byte", err, vuota.Len())
	}
}
