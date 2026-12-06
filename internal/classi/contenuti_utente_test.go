package classi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func riferimentiDiProva() Riferimenti {
	return Riferimenti{
		ClasseCatalogo: func(_ context.Context, id string) (bool, error) { return id == "barbaro-dnd-2024", nil },
		IncantesimiCatalogo: func(_ context.Context, ids []string) (map[string]bool, error) {
			out := map[string]bool{}
			for _, id := range ids {
				out[id] = id == "luce-dnd-2024"
			}
			return out, nil
		},
		ContenutoVisibile: func(_ context.Context, id, tipo string) (bool, error) {
			return (id == "cu-classe" && tipo == TipoContenutoClasse) || (id == "cu-incantesimo" && tipo == "incantesimo"), nil
		},
	}
}

func TestValidaSottoclasseUtente(t *testing.T) {
	valida := ValidaSottoclasseUtente(riferimentiDiProva())
	base := `"nome":"Cammino di prova","id-classe-associata":"barbaro-dnd-2024"`
	casi := []struct {
		nome, dati, atteso string
	}{
		{"valida", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3,"tratti-di-classe":[{"nome":"Furia"}],
			"incantesimi-di-sottoclasse":[{"id-incantesimo":"luce-dnd-2024"},{"id-incantesimo":"cu-incantesimo"}]},{"livello-classe":6}]}`, ""},
		{"classe di un utente", `{"nome":"X","id-classe-associata":"cu-classe","proprietà-di-sottoclasse":[]}`, ""},
		{"con id", `{"id":"x",` + base + `,"proprietà-di-sottoclasse":[]}`, "assegnata dall'archivio"},
		{"con documento", `{"documentazione-di-riferimento":"DND 2024",` + base + `,"proprietà-di-sottoclasse":[]}`, "assegnata dall'archivio"},
		{"proprietà in più", `{` + base + `,"proprietà-di-sottoclasse":[],"trucco":1}`, "sottoclasse non valida"},
		{"proprietà in più in un livello", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3,"trucco":1}]}`, "sottoclasse non valida"},
		{"senza nome", `{"nome":" ","id-classe-associata":"barbaro-dnd-2024","proprietà-di-sottoclasse":[]}`, "il nome è obbligatorio"},
		{"senza classe", `{"nome":"X","id-classe-associata":"","proprietà-di-sottoclasse":[]}`, "la classe a cui la sottoclasse appartiene è obbligatoria"},
		{"classe inesistente", `{"nome":"X","id-classe-associata":"stregone-finto","proprietà-di-sottoclasse":[]}`, `classe "stregone-finto" non trovata`},
		{"classe di un utente non visibile", `{"nome":"X","id-classe-associata":"cu-altra","proprietà-di-sottoclasse":[]}`, `classe "cu-altra" non trovata`},
		{"un contenuto che non è una classe", `{"nome":"X","id-classe-associata":"cu-incantesimo","proprietà-di-sottoclasse":[]}`, `classe "cu-incantesimo" non trovata`},
		{"livello ripetuto", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3},{"livello-classe":3}]}`, "il livello 3 compare più di una volta"},
		{"livello fuori scala", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":21}]}`, "deve essere tra 1 e 20"},
		{"privilegio senza nome", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3,"tratti-di-classe":[{"nome":""}]}]}`, "al livello 3 c'è un privilegio senza nome"},
		{"incantesimo inesistente", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3,"incantesimi-di-sottoclasse":[{"id-incantesimo":"palla-finta"}]}]}`, `incantesimo "palla-finta" non trovato`},
		{"incantesimo di un utente non visibile", `{` + base + `,"proprietà-di-sottoclasse":[{"livello-classe":3,"incantesimi-di-sottoclasse":[{"id-incantesimo":"cu-classe"}]}]}`, `incantesimo "cu-classe" non trovato`},
	}
	for _, c := range casi {
		messaggio, err := valida(context.Background(), json.RawMessage(c.dati))
		if err != nil {
			t.Errorf("%s: %v", c.nome, err)
		}
		if (c.atteso == "") != (messaggio == "") || !strings.Contains(messaggio, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso %q", c.nome, messaggio, c.atteso)
		}
	}
}

func TestAssegnaIdentificativiSottoclasse(t *testing.T) {
	assegna := AssegnaIdentificativiSottoclasse()
	out, err := assegna(context.Background(), "cu-mia", json.RawMessage(`{"nome":"X","id-classe-associata":"barbaro-dnd-2024","proprietà-di-sottoclasse":[
		{"livello-classe":3,"tratti-di-classe":[
			{"nome":"Frenesia","id":"cammino-del-berserker-dnd-2024-tratto-frenesia-3-dnd-2024","id-dettaglio-sorgente":"cammino-del-berserker-dnd-2024",
			 "risorse":[{"nome":"Dadi dell'ira","id":"vecchia-risorsa"}],
			 "effetti":[{"nome":"E","consumo-risorsa":{"nome-risorsa":"Ire","quantità":1}},{"nome":"F","consumo-risorsa":{"id-risorsa":"vecchia-risorsa"}},
				{"nome":"G","consumo-risorsa":{"id-risorsa":"della-classe"}}]},
			{"nome":"Frenesia"}],
		 "risorse-di-classe":[{"nome":"Dadi dell'ira"}]},
		{"livello-classe":6,"tratti-di-classe":[{"nome":"Frenesia"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Livelli []struct {
			Tratti []struct {
				ID       string `json:"id"`
				Sorgente string `json:"id-dettaglio-sorgente"`
				Risorse  []struct {
					ID string `json:"id"`
				} `json:"risorse"`
				Effetti []struct {
					Consumo map[string]interface{} `json:"consumo-risorsa"`
				} `json:"effetti"`
			} `json:"tratti-di-classe"`
			Risorse []struct {
				ID string `json:"id"`
			} `json:"risorse-di-classe"`
		} `json:"proprietà-di-sottoclasse"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	l3, l6 := doc.Livelli[0], doc.Livelli[1]
	for nome, coppia := range map[string][2]string{
		"primo privilegio":            {l3.Tratti[0].ID, "tratto-frenesia-3"},
		"stesso nome, stesso livello": {l3.Tratti[1].ID, "tratto-frenesia-3-2"},
		"stesso nome, altro livello":  {l6.Tratti[0].ID, "tratto-frenesia-6"},
		"risorsa del privilegio":      {l3.Tratti[0].Risorse[0].ID, "risorsa-dadi-dellira-3"},
		"risorsa del livello":         {l3.Risorse[0].ID, "risorsa-dadi-dellira-3-2"},
		// la sorgente di ogni privilegio è il contenuto stesso, non più la sottoclasse dell'SRD
		"sorgente":                        {l3.Tratti[0].Sorgente, "cu-mia"},
		"sorgente di un privilegio nuovo": {l6.Tratti[0].Sorgente, "cu-mia"},
	} {
		if coppia[0] != coppia[1] {
			t.Errorf("%s: %q, atteso %q", nome, coppia[0], coppia[1])
		}
	}
	// i privilegi di una sottoclasse hanno la sorgente "Sottoclasse" e il livello del loro blocco
	for _, atteso := range []string{`"tipo-di-sorgente":"Sottoclasse"`, `"livello":3`, `"livello":6`} {
		if !strings.Contains(string(out), atteso) {
			t.Errorf("manca %s in %s", atteso, out)
		}
	}
	if strings.Contains(string(out), `"tipo-di-sorgente":"Classe"`) {
		t.Errorf("un privilegio di sottoclasse ha ancora la sorgente Classe: %s", out)
	}
	effetti := l3.Tratti[0].Effetti
	if _, c := effetti[0].Consumo["id-risorsa"]; c || effetti[0].Consumo["nome-risorsa"] != "Ire" {
		t.Errorf("un consumo per nome resta per nome: %v", effetti[0].Consumo)
	}
	if effetti[1].Consumo["id-risorsa"] != "risorsa-dadi-dellira-3" {
		t.Errorf("un consumo per id segue l'id nuovo: %v", effetti[1].Consumo)
	}
	if effetti[2].Consumo["id-risorsa"] != "della-classe" {
		t.Errorf("un id che non è della sottoclasse resta com'è: %v", effetti[2].Consumo)
	}
	ancora, err := assegna(context.Background(), "cu-mia", out)
	if err != nil || string(ancora) != string(out) {
		t.Errorf("la seconda passata cambia il documento:\n%s\n%s", out, ancora)
	}
}

func TestValidaClasseUtente(t *testing.T) {
	valida := ValidaClasseUtente(Riferimenti{
		ClasseCatalogo: func(_ context.Context, id string) (bool, error) { return id == "mago-dnd-2024", nil },
		IncantesimiCatalogo: func(_ context.Context, ids []string) (map[string]bool, error) {
			return map[string]bool{"luce-dnd-2024": true}, nil
		},
		ContenutoVisibile: func(_ context.Context, id, tipo string) (bool, error) {
			return id == "cu-incantesimo" && tipo == "incantesimo", nil
		},
	})
	base := `"nome":"Classe di prova","dado-vita":"d8"`
	casi := []struct {
		nome, dati, atteso string
	}{
		{"valida", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"bonus-competenza":2,"tratti-di-classe":[{"nome":"Colpo"}],
			"risorse-di-classe":[{"nome":"Punti","privilegio":"colpo"}],"incantesimi-di-classe":{"slot-incantesimi":[{"numero-slot":2,"livello-slot-incantesimo":1}]}},{"livello-classe":2}]}`, ""},
		// le colonne della tabella appartengono a un privilegio della classe (6/12/2026)
		{"colonna senza privilegio", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"tratti-di-classe":[{"nome":"Colpo"}],"risorse-di-classe":[{"nome":"Punti"}]}]}`, `la colonna "Punti" deve indicare il privilegio`},
		{"colonna con un privilegio che non c'è", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"tratti-di-classe":[{"nome":"Colpo"}]},{"livello-classe":2,"valori-di-classe":[{"nome":"Danni","valore":2,"privilegio":"Furia"}]}]}`, `indica il privilegio "Furia", che non c'è`},
		{"colonna con un privilegio di un livello più alto", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"valori-di-classe":[{"nome":"Danni","valore":2,"privilegio":"Furia"}]},{"livello-classe":3,"tratti-di-classe":[{"nome":"Furia"}]}]}`, ""},
		{"più caratteristiche da incantatore e punti ferita", `{` + base + `,"proprietà-di-classe":[],"caratteristica-da-incantatore":"Saggezza","caratteristiche-da-incantatore":["Saggezza","Carisma"],"progressione-incantesimi":"terzo","punti-ferita":{"primo-livello":10,"per-livello":6}}`, ""},
		{"con id", `{"id":"x",` + base + `,"proprietà-di-classe":[]}`, "assegnata dall'archivio"},
		{"con documento", `{"documentazione-di-riferimento":"DND 2024",` + base + `,"proprietà-di-classe":[]}`, "assegnata dall'archivio"},
		{"con l'elenco delle sottoclassi", `{` + base + `,"proprietà-di-classe":[],"elenco-sottoclassi":[]}`, `"elenco-sottoclassi" non va indicata`},
		{"proprietà in più", `{` + base + `,"proprietà-di-classe":[],"trucco":1}`, "classe non valida"},
		{"proprietà in più in un livello", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"trucco":[]}]}`, "classe non valida"},
		{"incantesimi di sottoclasse in un livello di classe", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"incantesimi-di-sottoclasse":[]}]}`, "è una proprietà dei livelli delle sottoclassi"},
		{"senza nome", `{"nome":" ","dado-vita":"d8","proprietà-di-classe":[]}`, "il nome è obbligatorio"},
		{"livello ripetuto", `{` + base + `,"proprietà-di-classe":[{"livello-classe":2},{"livello-classe":2}]}`, "il livello 2 compare più di una volta"},
		{"livello fuori scala", `{` + base + `,"proprietà-di-classe":[{"livello-classe":0}]}`, "deve essere tra 1 e 20"},
		{"privilegio senza nome", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"tratti-di-classe":[{"nome":" "}]}]}`, "al livello 1 c'è un privilegio senza nome"},
		{"valori della tabella validi", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"tratti-di-classe":[{"nome":"Furore"}],"valori-di-classe":[{"nome":"Danni","valore":2,"privilegio":"Furore"},{"nome":"Dado","numero-dadi":1,"tipo-dado":"d6","privilegio":"Furore"}]}]}`, ""},
		{"valore senza nome", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"valori-di-classe":[{"nome":"","valore":2}]}]}`, "valore della tabella senza nome"},
		{"valore senza intero né dado", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"valori-di-classe":[{"nome":"Danni"}]}]}`, `il valore "Danni" deve avere un intero`},
		{"valore con intero e dado", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"valori-di-classe":[{"nome":"Danni","valore":2,"tipo-dado":"d6"}]}]}`, `il valore "Danni" deve avere un intero`},
		{"valore con il numero di dadi senza dado", `{` + base + `,"proprietà-di-classe":[{"livello-classe":1,"valori-di-classe":[{"nome":"Dado","numero-dadi":2}]}]}`, `il valore "Dado" deve avere un intero`},
		{"lista di incantesimi valida", `{` + base + `,"proprietà-di-classe":[],"lista-incantesimi":{"come-classi":["mago-dnd-2024"],"incantesimi":["luce-dnd-2024","cu-incantesimo"]}}`, ""},
		{"lista: classe che non è del catalogo", `{` + base + `,"proprietà-di-classe":[],"lista-incantesimi":{"come-classi":["cu-classe"]}}`, `"cu-classe" non è una classe del catalogo`},
		{"lista: incantesimo del catalogo inesistente", `{` + base + `,"proprietà-di-classe":[],"lista-incantesimi":{"incantesimi":["pippo"]}}`, `incantesimo "pippo" non trovato`},
		{"lista: incantesimo di un utente non visibile", `{` + base + `,"proprietà-di-classe":[],"lista-incantesimi":{"incantesimi":["cu-altro"]}}`, `incantesimo "cu-altro" non trovato`},
	}
	for _, c := range casi {
		messaggio, err := valida(context.Background(), json.RawMessage(c.dati))
		if err != nil {
			t.Errorf("%s: %v", c.nome, err)
		}
		if (c.atteso == "") != (messaggio == "") || !strings.Contains(messaggio, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso %q", c.nome, messaggio, c.atteso)
		}
	}
	out, err := AssegnaIdentificativiClasse()(context.Background(), "cu-classe", json.RawMessage(`{`+base+`,"proprietà-di-classe":[
		{"livello-classe":1,"tratti-di-classe":[{"nome":"Colpo"}],"risorse-di-classe":[{"nome":"Punti"}],"valori-di-classe":[{"nome":"Danni del furore","valore":2}]},
		{"livello-classe":2,"risorse-di-classe":[{"nome":"Punti"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, atteso := range []string{`"id":"tratto-colpo-1"`, `"id":"risorsa-punti-1"`, `"id":"risorsa-punti-2"`, `"id":"valore-danni-del-furore-1"`, `"id-dettaglio-sorgente":"cu-classe"`, `"tipo-di-sorgente":"Classe"`, `"livello":1`} {
		if !strings.Contains(string(out), atteso) {
			t.Errorf("manca %s in %s", atteso, out)
		}
	}
}
