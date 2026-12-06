package common

import (
	"sort"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// TestEnumAllineatiAlloSwagger verifica che gli enum Go coincidano con gli
// enum dichiarati nello swagger: più volte in passato i due erano divergenti
// (es. "Ghiaccio"/"Tagliante" contro "Freddo"/"Tagliente" dell'SRD, scuole di
// magia con refusi), con dati scartati in lettura o rifiutati dal contratto.
func TestEnumAllineatiAlloSwagger(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("caricamento swagger: %v", err)
	}
	casi := map[string][]string{
		"Taglia":           stringhe(AllTaglia()),
		"Allineamento":     stringhe(AllAllineamento()),
		"TipoCreatura":     stringhe(AllTipoCreatura()),
		"ElencoTipoDanno":  stringhe(AllElencoTipoDanno()),
		"ElencoCondizioni": stringhe(AllElencoCondizioni()),
		"NomeAbilita":      stringhe(AllAbilita()),
	}
	for schema, valoriGo := range casi {
		ref := doc.Components.Schemas[schema]
		if ref == nil || ref.Value == nil {
			t.Errorf("schema %s assente dallo swagger", schema)
			continue
		}
		var valoriSwagger []string
		for _, v := range ref.Value.Enum {
			if s, ok := v.(string); ok {
				valoriSwagger = append(valoriSwagger, s)
			}
		}
		sort.Strings(valoriSwagger)
		sort.Strings(valoriGo)
		if !uguali(valoriGo, valoriSwagger) {
			t.Errorf("%s: Go %v, swagger %v", schema, valoriGo, valoriSwagger)
		}
	}
}

func stringhe[T ~string](valori []T) []string {
	out := make([]string, len(valori))
	for i, v := range valori {
		out[i] = string(v)
	}
	return out
}

func uguali(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestValidEnumCreature(t *testing.T) {
	if !Taglia("Gargantuesca").Valid() || Taglia("Mastodontica").Valid() {
		t.Error("Taglia.Valid")
	}
	if !Allineamento("Senza Allineamento").Valid() || Allineamento("senza allineamento").Valid() {
		t.Error("Allineamento.Valid")
	}
	if !TipoCreatura("Non Morto").Valid() || TipoCreatura("Immondo").Valid() {
		t.Error("TipoCreatura.Valid")
	}
}
