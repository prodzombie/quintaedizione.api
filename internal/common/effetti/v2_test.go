package effetti

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"quintaedizione.api/internal/common"
)

// TestTipoModificatoreAllineatoAlloSwagger: prima due costanti avevano uno
// spazio finale ("TipoModCompetenzaArmatura ", "TipoModClasseDifficoltaCustom ")
// e non corrispondevano all'enum dello swagger.
func TestTipoModificatoreAllineatoAlloSwagger(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("caricamento swagger: %v", err)
	}
	casi := map[string][]string{}
	for _, v := range AllTipoModificatore() {
		casi["TipoModificatore"] = append(casi["TipoModificatore"], string(v))
	}
	for _, v := range common.AllTipoDado() {
		casi["TipiDiDado"] = append(casi["TipiDiDado"], string(v))
	}
	for schema, valoriGo := range casi {
		ref := doc.Components.Schemas[schema]
		if ref == nil || ref.Value == nil {
			t.Fatalf("schema %s assente dallo swagger", schema)
		}
		var valoriSwagger []string
		for _, v := range ref.Value.Enum {
			valoriSwagger = append(valoriSwagger, v.(string))
		}
		sort.Strings(valoriSwagger)
		sort.Strings(valoriGo)
		if len(valoriGo) != len(valoriSwagger) {
			t.Errorf("%s: Go %v, swagger %v", schema, valoriGo, valoriSwagger)
			continue
		}
		for i := range valoriGo {
			if valoriGo[i] != valoriSwagger[i] {
				t.Errorf("%s: Go %q, swagger %q", schema, valoriGo[i], valoriSwagger[i])
			}
		}
	}
}

func TestModificatoriNuovi_RoundTrip(t *testing.T) {
	casi := []struct {
		json string
		tipo interface{}
	}{
		{`{"tipo-modificatore":"TipoModTiro","si-applica-a":["tiro per colpire","tiro salvezza"],"valore":{"numero-di-dadi":1,"tipo-di-dado":"d4"}}`, ModificatoreTiro{}},
		{`{"tipo-modificatore":"TipoModDanno","valore":{"valore-fisso":2},"si-applica-a":"Tutti","caratteristica-attacco":"Forza"}`, ModificatoreDanno{}},
		{`{"tipo-modificatore":"TipoModClasseArmaturaBase","valore-base":10,"caratteristiche":["Destrezza","Costituzione"]}`, ModificatoreClasseArmaturaBase{}},
		{`{"tipo-modificatore":"TipoModAttacchiExtra","numero-attacchi":2}`, ModificatoreAttacchiExtra{}},
		{`{"tipo-modificatore":"TipoModCritico","valore-minimo":19}`, ModificatoreCritico{}},
		{`{"tipo-modificatore":"TipoModCondizione","tipo-modifica":"Aggiunta","condizione":"Afferrato","cd-fuga":14}`, ModificatoreCondizione{}},
		// 5/12/2026: iniziativa a scambio, critico sui tiri contro il bersaglio, modifica a un incantesimo
		{`{"tipo-modificatore":"TipoModIniziativa","iniziativa":0,"tipo-modifica":"scambio"}`, ModificatoreIniziativa{}},
		{`{"tipo-modificatore":"TipoModCritico","valore-minimo":18,"si-applica-a":"Arma","soggetto":"contro"}`, ModificatoreCritico{}},
		{`{"tipo-modificatore":"TipoModIncantesimo","scuole":["Invocazione"],"livelli":[1,2],"gittata-moltiplicatore":2}`, ModificatoreIncantesimo{}},
	}
	for _, c := range casi {
		var m Modificatore
		if err := json.Unmarshal([]byte(c.json), &m); err != nil {
			t.Fatalf("UnmarshalJSON %s: %v", c.json, err)
		}
		if got, want := fmtType(m.Concreto), fmtType(c.tipo); got != want {
			t.Errorf("Concreto = %s, want %s", got, want)
		}
		out, err := json.Marshal(m)
		if err != nil {
			t.Fatalf("MarshalJSON: %v", err)
		}
		var a, b interface{}
		json.Unmarshal([]byte(c.json), &a)
		json.Unmarshal(out, &b)
		if ja, jb := mustJSON(a), mustJSON(b); ja != jb {
			t.Errorf("round-trip diverso:\n in  %s\n out %s", ja, jb)
		}
	}
}

// TestBersaglioInnesco_Swagger: i campi del 5/12/2026 sono validi per lo
// swagger, e un tipo di bersaglio fuori elenco no (prova negativa).
func TestBersaglioInnesco_Swagger(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("caricamento swagger: %v", err)
	}
	valida := func(schema, corpo string) error {
		var v interface{}
		if err := json.Unmarshal([]byte(corpo), &v); err != nil {
			t.Fatal(err)
		}
		return doc.Components.Schemas[schema].Value.VisitJSON(v)
	}
	buoni := map[string]string{
		"Effetto": `{"tipo-elemento":"effetto","bersaglio":{"tipo":"Alleato","numero":3,"visibile":true,"gittata":{"valore":9,"unità-di-misura":"m"}},
		  "innesco":{"evento":"Soglia di punti ferita","soggetto":"Bersaglio","soglia-percentuale":50},"attiva":["Scudo"],
		  "modificatori":[{"tipo-modificatore":"TipoModIniziativa","tipo-modifica":"prima posizione"},{"tipo-modificatore":"TipoModCritico","valore-minimo":19,"soggetto":"contro"}]}`,
		"Cura":    `{"tipo-elemento":"cura","valore":{"valore-di-classe":"Dado di Arti Marziali","bonus-competenza":true},"bersaglio":{"tipo":"Creatura","numero-formula":{"bonus-competenza":true}}}`,
		"Azione":  `{"tipo-elemento":"azione","bersaglio":{"tipo":"Area","forma-area":"cono","dimensione-area":{"valore":4.5,"unità-di-misura":"m"}}}`,
		"Attacco": `{"tipo-elemento":"attacco","bersaglio":{"tipo":"Nemico","numero":2}}`,
	}
	for schema, corpo := range buoni {
		if err := valida(schema, corpo); err != nil {
			t.Errorf("%s non valido: %v", schema, err)
		}
	}
	if err := valida("Effetto", `{"tipo-elemento":"effetto","bersaglio":{"tipo":"Tutti i draghi"}}`); err == nil {
		t.Error("un tipo di bersaglio fuori elenco deve essere rifiutato")
	}
	if err := valida("Effetto", `{"tipo-elemento":"effetto","innesco":{"evento":"Soglia di punti ferita","soglia-percentuale":150}}`); err == nil {
		t.Error("una percentuale oltre 100 deve essere rifiutata")
	}
}

func TestEffettoAlColpo_UnmarshalJSON(t *testing.T) {
	var e []EffettoAlColpo
	raw := `[{"tipo-elemento":"effetto","modificatori":[{"tipo-modificatore":"TipoModCondizione","tipo-modifica":"Aggiunta","condizione":"Prono"}]},
	         {"tiro-salvezza":"Costituzione","classe-difficoltà":12,"successo":{},"fallimento":{}}]`
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if len(e) != 2 || e[0].Effetto == nil || e[1].TiroSalvezza == nil {
		t.Fatalf("EffettiAlColpo = %+v, want [Effetto, TiroSalvezza]", e)
	}
	cond, ok := e[0].Effetto.Modificatori[0].Concreto.(ModificatoreCondizione)
	if !ok || cond.Condizione != common.CondizioneProno {
		t.Errorf("modificatore = %+v, want condizione Prono", e[0].Effetto.Modificatori[0].Concreto)
	}
}

// TestDannoFissoSenzaDadi: numero-di-dadi/tipo-di-dado assenti non devono
// comparire come 0/"" (tipo-di-dado vuoto violerebbe l'enum dello swagger).
func TestDannoFissoSenzaDadi(t *testing.T) {
	uno := int32(1)
	d := common.Danno{TipoDiDanno: []common.TipiDiDanno{{Categoria: common.CategoriaDanno, TipoDanno: common.DannoPerforante}}, Bonus: &uno}
	out, _ := json.Marshal(d)
	var m map[string]interface{}
	json.Unmarshal(out, &m)
	for _, k := range []string{"numero-di-dadi", "tipo-di-dado"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s presente nel JSON di un danno fisso: %s", k, out)
		}
	}
}

// TestModificatori_ConformiAlloSwagger: un esempio per ognuno dei tipi,
// letto e riscritto dalle struct Go, deve essere valido per lo schema
// Modificatore dello swagger (prima Senso, Lingua e VantaggioSvantaggio
// avevano in Go una forma piatta diversa da quella dello schema).
func TestModificatori_ConformiAlloSwagger(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("caricamento swagger: %v", err)
	}
	schema := doc.Components.Schemas["Modificatore"].Value
	esempi := map[TipoModificatore]string{
		TipoModValoreTotaleCaratteristica:             `{"caratteristica":"Forza","tipo-modifica":"sovrascrittura","valore":19}`,
		TipoModBonusCaratteristica:                    `{"caratteristica":"Forza","valore":4,"massimo":25}`,
		TipoModVantaggioSvantaggio:                    `{"vantaggio-svantaggio":{"tipo":"Vantaggio","dettaglio":{"si-applica-a":"tiro salvezza","caratteristica-bersaglio":"Destrezza"}}}`,
		TipoModClasseArmatura:                         `{"tipo-modifica":"somma","valore":2}`,
		TipoModDifesa:                                 `{"tipo":"Resistenza","difesa":{"categoria":"Danno","tipo-di-danno":"Fuoco"}}`,
		TipoModCondizione:                             `{"tipo-modifica":"Aggiunta","condizione":"Afferrato","cd-fuga":14}`,
		TipoModSlotArmonizzazione:                     `{"tipo-modifica":"somma","valore":1}`,
		TipoModSenso:                                  `{"senso":{"nome":"Scurovisione","gittata":{"distanza-minima":0,"distanza-massima":18,"unità-di-misura":"m"}}}`,
		TipoModPuntiVitaMassimi:                       `{"punti-vita":1,"per-livello":1}`,
		TipoModIniziativa:                             `{"iniziativa":5}`,
		TipoModLingua:                                 `{"lingua":{"id":"draconico-dnd-2024","nome":"Draconico"}}`,
		TipoModCompetenzaTiroSalvezza:                 `{"caratteristica":"Saggezza","competenza":"Competenza"}`,
		TipoModCompetenzaAbilita:                      `{"abilità":{"abilità":"Atletica","competenza":true,"expertise":false},"competenza":"Competenza"}`,
		TipoModCompetenzaArma:                         `{"id-arma":"spada-lunga-dnd-2024","competenza":"Competenza"}`,
		TipoModCompetenzaArmatura:                     `{"id-armatura":"scudo-dnd-2024","competenza":"Competenza"}`,
		TipoModCompetenzaUtensile:                     `{"id-utensile":"arnesi-da-scasso-dnd-2024","competenza":"Competenza"}`,
		TipoModValoreTiroSalvezza:                     `{"caratteristica":"Costituzione","tipo-modifica":"somma","valore":1}`,
		TipoModAbilita:                                `{"abilità":{"abilità":"Furtività","competenza":false,"expertise":false},"valore":2}`,
		TipoModGlobaleClasseDifficoltaTiroIncantesimi: `{"tipo":"Classe di difficoltà Incantesimo","valore":1}`,
		TipoModGlobaleTiroPerColpireArma:              `{"tipo":"Melee","bonus-tiro-per-colpire":1}`,
		TipoModClasseDifficoltaCustom:                 `{"nome":"Soffio","tipo-modifica":"somma","valore":1}`,
		TipoModVelocita:                               `{"tipo":"Volo","tipo-modifica":"sovrascrittura","valore":18}`,
		TipoModTiro:                                   `{"si-applica-a":["tiro salvezza"],"caratteristica":"Tutte","valore":{"valore-fisso":1}}`,
		TipoModDanno:                                  `{"valore":{"valore-fisso":2},"si-applica-a":"Arma"}`,
		TipoModClasseArmaturaBase:                     `{"valore-base":13,"caratteristiche":["Destrezza"]}`,
		TipoModAttacchiExtra:                          `{"numero-attacchi":2}`,
		TipoModCritico:                                `{"valore-minimo":19}`,
		// Paralizzato: critico automatico per chi lo colpisce da entro 1,5 m
		TipoModEsitoAutomatico: `{"esito":"Colpo critico","soggetto":"contro","distanza-massima":{"valore":1.5,"unità-di-misura":"m"},"dettaglio":{"si-applica-a":"tiro per colpire","tiro-per-colpire-bersaglio":"Tutti"}}`,
		// Incapacitato
		TipoModRestrizione: `{"restrizioni":["Azioni","Azioni bonus","Reazioni"]}`,
		// 5/12/2026: Passo velato come azione bonus, senza componenti verbali
		TipoModIncantesimo: `{"id-incantesimo":"passo-velato-dnd-2024","tempo-di-lancio":"1 azione bonus","componenti-tolte":["V"],"concentrazione":false}`,
	}
	if len(esempi) != len(AllTipoModificatore()) {
		t.Fatalf("esempi per %d tipi, attesi %d", len(esempi), len(AllTipoModificatore()))
	}
	for tipo, corpo := range esempi {
		in := `{"tipo-modificatore":"` + string(tipo) + `",` + corpo[1:]
		var m Modificatore
		if err := json.Unmarshal([]byte(in), &m); err != nil {
			t.Errorf("%s: UnmarshalJSON: %v", tipo, err)
			continue
		}
		out, err := json.Marshal(m)
		if err != nil {
			t.Errorf("%s: MarshalJSON: %v", tipo, err)
			continue
		}
		var v interface{}
		json.Unmarshal(out, &v)
		if err := schema.VisitJSON(v); err != nil {
			t.Errorf("%s: non conforme allo swagger: %v\n%s", tipo, err, out)
		}
	}
}

func fmtType(v interface{}) string {
	switch v.(type) {
	case ModificatoreTiro:
		return "ModificatoreTiro"
	case ModificatoreDanno:
		return "ModificatoreDanno"
	case ModificatoreClasseArmaturaBase:
		return "ModificatoreClasseArmaturaBase"
	case ModificatoreAttacchiExtra:
		return "ModificatoreAttacchiExtra"
	case ModificatoreCritico:
		return "ModificatoreCritico"
	case ModificatoreCondizione:
		return "ModificatoreCondizione"
	}
	return "altro"
}

func mustJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}
