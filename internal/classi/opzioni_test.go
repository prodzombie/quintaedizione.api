package classi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestOpzioniDiClasseUtente(t *testing.T) {
	valida := ValidaClasseUtente(riferimentiDiProva())
	dati := func(opzioni string) json.RawMessage {
		return json.RawMessage(`{"nome":"Prova","dado-vita":"d8","proprietà-di-classe":[],"opzioni-di-classe":[{"nome":"Doni","privilegio":"Doni",` +
			`"numero-per-livello":[{"livello":1,"numero":2}],"opzioni":[` + opzioni + `]}]}`)
	}
	casi := []struct{ nome, opzioni, atteso string }{
		{"valide, richiesta per nome", `{"nome":"Patto"},{"nome":"Lama","livello-minimo":5,"id-opzioni-richieste":["patto"]}`, ""},
		{"nome ripetuto", `{"nome":"Patto"},{"nome":"patto"}`, "compare più di una volta"},
		{"richiesta che non c'è", `{"nome":"Lama","id-opzioni-richieste":["Patto"]}`, `richiede "Patto"`},
		{"senza nome", `{"nome":" "}`, "senza nome"},
	}
	for _, c := range casi {
		messaggio, err := valida(context.Background(), dati(c.opzioni))
		if err != nil || (c.atteso == "" && messaggio != "") || (c.atteso != "" && !strings.Contains(messaggio, c.atteso)) {
			t.Errorf("%s: %q %v, atteso %q", c.nome, messaggio, err, c.atteso)
		}
	}

	out, err := AssegnaIdentificativiClasse()(context.Background(), "cu-classe",
		dati(`{"id":"vecchio","nome":"Patto del tomo"},{"nome":"Lama","id-opzioni-richieste":["vecchio"]},{"nome":"Dono","id-opzioni-richieste":["Patto del tomo"]}`))
	if err != nil {
		t.Fatal(err)
	}
	var c Classe
	if err := json.Unmarshal(out, &c); err != nil {
		t.Fatal(err)
	}
	g := c.OpzioniDiClasse[0]
	if g.ID != "cu-classe-opzioni-doni" || g.Opzioni[0].ID != "cu-classe-opzione-patto-del-tomo" || g.Opzioni[1].ID != "cu-classe-opzione-lama" {
		t.Errorf("id: %+v", g)
	}
	for _, o := range g.Opzioni[1:] {
		if len(o.IDOpzioniRichieste) != 1 || o.IDOpzioniRichieste[0] != "cu-classe-opzione-patto-del-tomo" {
			t.Errorf("%s: le opzioni richieste vanno all'id nuovo, per id vecchio o per nome: %v", o.Nome, o.IDOpzioniRichieste)
		}
	}
}

// Le opzioni delle sottoclassi (6/12/2026): stessa forma e stessi controlli
// delle opzioni di classe, il numero anche con una formula, e le opzioni con
// le parti strutturate di un tratto (effetti, cure, prove, ingredienti).
func TestOpzioniDiSottoclasseUtente(t *testing.T) {
	valida := ValidaSottoclasseUtente(riferimentiDiProva())
	dati := func(gruppo string) json.RawMessage {
		return json.RawMessage(`{"nome":"Cuoco","id-classe-associata":"barbaro-dnd-2024","proprietà-di-sottoclasse":[],"opzioni-di-sottoclasse":[` + gruppo + `]}`)
	}
	ricetta := `{"nome":"Stufato","tipo-azione":"Nessuna","sintesi":"x",` +
		`"effetti":[{"tipo-elemento":"effetto","descrizione":"resistenza","modificatori":[{"tipo-modificatore":"TipoModDifesa","tipo":"Resistenza","difesa":{"categoria":"Danno","tipo-di-danno":"Necrotico"}}]}],` +
		`"cure":[{"tipo-elemento":"cura","punti-ferita-temporanei":true,"valore":{"bonus-competenza":true}}],` +
		`"risorse":[{"nome":"Porzioni","valore-massimo":1}],` +
		`"prove":[{"nome":"Preparazione","abilità":"Atletica","cd":12,"al-fallimento":"inutilizzabile"}],` +
		`"ingredienti":[{"nome":"Parti di non morto","tipo-creatura":"Non morto","quantita":1,"giorni-di-conservazione":3}]}`
	casi := []struct{ nome, gruppo, atteso string }{
		{"con la formula e la sostituzione", `{"nome":"Ricette","formula-numero":{"bonus-competenza":true},"sostituzione":{"quando":"Riposo lungo","quante":1},"opzioni":[` + ricetta + `]}`, ""},
		{"per livello", `{"nome":"Ricette","numero-per-livello":[{"livello":3,"numero":2}],"opzioni":[{"nome":"Arrosto"}]}`, ""},
		{"senza numero", `{"nome":"Ricette","opzioni":[{"nome":"Arrosto"}]}`, "opzioni-di-sottoclasse: in \"Ricette\" manca quante opzioni spettano"},
		{"nome ripetuto", `{"nome":"Ricette","numero-per-livello":[{"livello":3,"numero":2}],"opzioni":[{"nome":"Arrosto"},{"nome":"arrosto"}]}`, "opzioni-di-sottoclasse: in \"Ricette\" l'opzione"},
		{"campo sconosciuto in una prova", `{"nome":"Ricette","numero-per-livello":[{"livello":3,"numero":2}],"opzioni":[{"nome":"Arrosto","prove":[{"difficolta":3}]}]}`, "unknown field"},
	}
	for _, c := range casi {
		messaggio, err := valida(context.Background(), dati(c.gruppo))
		if err != nil || (c.atteso == "" && messaggio != "") || (c.atteso != "" && !strings.Contains(messaggio, c.atteso)) {
			t.Errorf("%s: %q %v, atteso %q", c.nome, messaggio, err, c.atteso)
		}
	}
	out, err := AssegnaIdentificativiSottoclasse()(context.Background(), "cu-cuoco",
		dati(`{"nome":"Libro delle ricette","formula-numero":{"bonus-competenza":true},"opzioni":[`+ricetta+`]}`))
	if err != nil {
		t.Fatal(err)
	}
	var s SottoClasse
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatal(err)
	}
	g := s.OpzioniDiSottoclasse[0]
	o := g.Opzioni[0]
	if g.ID != "cu-cuoco-opzioni-libro-delle-ricette" || o.ID != "cu-cuoco-opzione-stufato" || len(o.Prove) != 1 || len(o.Ingredienti) != 1 ||
		len(o.Cure) != 1 || len(o.Effetti) != 1 || len(o.Risorse) != 1 || g.FormulaNumero == nil || g.FormulaNumero.BonusCompetenza == nil || !*g.FormulaNumero.BonusCompetenza {
		t.Errorf("gruppo della sottoclasse: %+v", g)
	}
}
