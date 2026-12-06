package mostri

import (
	"fmt"
	"regexp"
	"strings"

	"quintaedizione.api/internal/common"
)

// Regole di combattimento dei kaiju (Ryoko's Guide to the Yokai Realms,
// capitolo "Kaiju Fighting"): al posto dei punti ferita un kaiju ha una
// soglia del caos e delle aree vulnerabili. Quando la soglia del caos arriva
// a 0 il kaiju entra in furia; un'area a 0 punti ferita è sfruttata; con
// tutte le aree sfruttate il kaiju entra in agonia e lo abbatte solo un colpo
// di grazia. La tabella dei comportamenti dice cosa cambia a ogni passo.

// Inneschi di un comportamento (schema ComportamentoKaiju).
const (
	InnescoSogliaDelCaos = "soglia-del-caos"
	InnescoAreaSfruttata = "area-sfruttata"
	InnescoAgonia        = "agonia"
	InnescoAltro         = "altro"

	prefissoArea          = "area-"
	prefissoComportamento = "comportamento-"
	SottotipoKaiju        = "Kaiju"
)

// Kaiju rappresenta lo schema Kaiju dello swagger.
type Kaiju struct {
	SogliaDelCaos     int                  `json:"soglia-del-caos"`
	ColpoDiGrazia     int                  `json:"colpo-di-grazia"`
	CDIdentificazione *int                 `json:"cd-identificazione,omitempty"`
	AreeVulnerabili   []AreaVulnerabile    `json:"aree-vulnerabili"`
	Comportamenti     []ComportamentoKaiju `json:"comportamenti,omitempty"`
	RantoloDiMorte    *string              `json:"rantolo-di-morte,omitempty"`
}

// AreaVulnerabile rappresenta lo schema AreaVulnerabile dello swagger.
type AreaVulnerabile struct {
	ID                 string                   `json:"id,omitempty"`
	Nome               string                   `json:"nome"`
	ClasseArmatura     *int                     `json:"classe-armatura,omitempty"`
	PuntiFerita        int                      `json:"punti-ferita"`
	Bersagliabile      *bool                    `json:"bersagliabile,omitempty"`
	Bersaglio          *string                  `json:"bersaglio,omitempty"`
	Sfruttamento       *string                  `json:"sfruttamento,omitempty"`
	TrattiSpeciali     *string                  `json:"tratti-speciali,omitempty"`
	TipiDiDannoDeviati []common.ElencoTipoDanno `json:"tipi-di-danno-deviati,omitempty"`
	Soglie             []SogliaAreaVulnerabile  `json:"soglie,omitempty"`
}

// SogliaAreaVulnerabile rappresenta lo schema SogliaAreaVulnerabile.
type SogliaAreaVulnerabile struct {
	PuntiFerita int    `json:"punti-ferita"`
	Effetto     string `json:"effetto"`
}

// ComportamentoKaiju rappresenta lo schema ComportamentoKaiju.
type ComportamentoKaiju struct {
	ID                   string   `json:"id,omitempty"`
	Nome                 string   `json:"nome"`
	Innesco              string   `json:"innesco"`
	IDArea               *string  `json:"id-area,omitempty"`
	DescrizioneInnesco   *string  `json:"descrizione-innesco,omitempty"`
	Effetto              *string  `json:"effetto,omitempty"`
	PrivilegiAcquisiti   []string `json:"privilegi-acquisiti,omitempty"`
	PrivilegiPersi       []string `json:"privilegi-persi,omitempty"`
	AreeBersagliabili    []string `json:"aree-bersagliabili,omitempty"`
	AreeNonBersagliabili []string `json:"aree-non-bersagliabili,omitempty"`
}

var reKaiju = regexp.MustCompile(`(?i)(^|[^\pL])kaiju($|[^\pL])`)

// HaSottotipoKaiju dice se il sottotipo del mostro comprende Kaiju
// ("Kaiju", "Kaiju, Yokai").
func HaSottotipoKaiju(sottotipo *string) bool {
	return sottotipo != nil && reKaiju.MatchString(*sottotipo)
}

// validaKaiju controlla ciò che lo schema non può esprimere: il blocco
// kaiju va con il sottotipo Kaiju, le aree hanno nomi distinti, le soglie
// stanno dentro i punti ferita dell'area e i comportamenti indicano aree
// del mostro (per id o per nome). Restituisce il messaggio per l'utente, ""
// se va bene.
func validaKaiju(m Mostro) string {
	k := m.Kaiju
	if k == nil {
		return ""
	}
	if !HaSottotipoKaiju(m.SottoTipo) {
		return "kaiju: il blocco kaiju è solo per i mostri con il sottotipo Kaiju"
	}
	if k.SogliaDelCaos < 1 || k.ColpoDiGrazia < 1 {
		return "kaiju: soglia del caos e colpo di grazia devono essere almeno 1"
	}
	if len(k.AreeVulnerabili) == 0 {
		return "kaiju: serve almeno un'area vulnerabile"
	}
	aree := map[string]bool{}
	for _, a := range k.AreeVulnerabili {
		nome := chiaveNome(a.Nome)
		if nome == "" {
			return "kaiju: ogni area vulnerabile deve avere un nome"
		}
		if aree[nome] {
			return fmt.Sprintf("kaiju: due aree vulnerabili si chiamano %q", a.Nome)
		}
		aree[nome] = true
		if a.ID != "" {
			aree[a.ID] = true
		}
		if a.PuntiFerita < 1 {
			return fmt.Sprintf("kaiju: l'area %q deve avere almeno 1 punto ferita", a.Nome)
		}
		for _, s := range a.Soglie {
			if s.PuntiFerita < 1 || s.PuntiFerita >= a.PuntiFerita {
				return fmt.Sprintf("kaiju: le soglie dell'area %q devono stare tra 1 e %d punti ferita", a.Nome, a.PuntiFerita-1)
			}
		}
	}
	esiste := func(rif string) bool { return aree[rif] || aree[chiaveNome(rif)] }
	for _, c := range k.Comportamenti {
		if strings.TrimSpace(c.Nome) == "" {
			return "kaiju: ogni comportamento deve avere un nome"
		}
		if c.Innesco == InnescoAreaSfruttata && (c.IDArea == nil || !esiste(*c.IDArea)) {
			return fmt.Sprintf("kaiju: il comportamento %q si innesca quando un'area è sfruttata: indica un'area del kaiju", c.Nome)
		}
		for _, rif := range append(append([]string{}, c.AreeBersagliabili...), c.AreeNonBersagliabili...) {
			if !esiste(rif) {
				return fmt.Sprintf("kaiju: il comportamento %q indica un'area che il kaiju non ha (%q)", c.Nome, rif)
			}
		}
	}
	return ""
}

// assegnaIdentificativiKaiju ricava dai nomi gli id delle aree (area-occhi)
// e dei comportamenti (comportamento-furia) e risolve i riferimenti alle
// aree, che possono indicare l'id di prima o il nome.
func assegnaIdentificativiKaiju(mostro map[string]interface{}) {
	k, ok := mostro["kaiju"].(map[string]interface{})
	if !ok {
		return
	}
	verso := map[string]string{} // id precedente o nome → id nuovo
	assegna := func(prefisso string, elenco []map[string]interface{}, registra bool) {
		usati := map[string]bool{}
		for _, v := range elenco {
			nome, _ := v["nome"].(string)
			base := common.SlugNome(nome)
			if base == "" {
				base = idSenzaNome
			}
			id := prefisso + base
			for n := 2; usati[id]; n++ {
				id = fmt.Sprintf("%s%s-%d", prefisso, base, n)
			}
			usati[id] = true
			if registra {
				if vecchio, _ := v["id"].(string); vecchio != "" {
					verso[vecchio] = id
				}
				if chiave := chiaveNome(nome); chiave != "" {
					if _, esiste := verso[chiave]; !esiste {
						verso[chiave] = id
					}
				}
			}
			v["id"] = id
		}
	}
	assegna(prefissoArea, voci(k["aree-vulnerabili"]), true)
	assegna(prefissoComportamento, voci(k["comportamenti"]), false)
	nuovo := func(rif string) string {
		if id, ok := verso[rif]; ok {
			return id
		}
		if id, ok := verso[chiaveNome(rif)]; ok {
			return id
		}
		return rif
	}
	for _, c := range voci(k["comportamenti"]) {
		if rif, ok := c["id-area"].(string); ok {
			c["id-area"] = nuovo(rif)
		}
		for _, chiave := range []string{"aree-bersagliabili", "aree-non-bersagliabili"} {
			elenco, _ := c[chiave].([]interface{})
			for i, v := range elenco {
				if rif, ok := v.(string); ok {
					elenco[i] = nuovo(rif)
				}
			}
		}
	}
}
