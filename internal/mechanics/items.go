package mechanics

import (
	_ "embed"
	"encoding/json"
	"maps"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

//go:embed supplements.json
var rawSupplements []byte

var supplements = loadSupplements()

func loadSupplements() map[string]map[string]map[string]*v2.Mechanics {
	var entries map[string]map[string]map[string]json.RawMessage
	if err := json.Unmarshal(rawSupplements, &entries); err != nil {
		panic(err)
	}
	out := map[string]map[string]map[string]*v2.Mechanics{}
	for edition, byKind := range entries {
		out[edition] = map[string]map[string]*v2.Mechanics{}
		for kind, bySlug := range byKind {
			out[edition][kind] = map[string]*v2.Mechanics{}
			for slug, payload := range bySlug {
				mechanics := &v2.Mechanics{}
				if err := protojson.Unmarshal(payload, mechanics); err != nil {
					panic(edition + " " + kind + " " + slug + ": " + err.Error())
				}
				out[edition][kind][slug] = mechanics
			}
		}
	}
	shared := out["shared"]["spells"]
	delete(out, "shared")
	for _, kinds := range out {
		maps.Copy(kinds["spells"], shared)
	}
	return out
}
func supplement(m *v2.Mechanics, edition, kind, slug string) {
	s := supplements[edition][kind][slug]
	if s == nil {
		return
	}
	var triggers map[string][]string
	if kind == "spells" && len(s.Events) > 0 {
		triggers = map[string][]string{}
		for _, e := range m.Events {
			if save := e.GetCheck().GetSave(); save != nil {
				triggers[save.Ability] = append(triggers[save.Ability], e.Note)
			}
		}
		m.Events = nil
	}
	if len(s.Areas) > 0 {
		m.Areas = nil
	}
	proto.Merge(m, s)
	if len(triggers) > 0 {
		for _, e := range m.Events {
			ability := e.GetCheck().GetSave().GetAbility()
			if notes := triggers[ability]; len(notes) > 0 {
				e.Note = notes[0]
				if len(notes) > 1 {
					triggers[ability] = notes[1:]
				}
			}
		}
	}
}
func projectItem(m *v2.Mechanics, o object) {
	m.Attunement = boolPtr(o["attunement"])
	if limit := str(o["limited-to"]); limit != "" {
		if strings.EqualFold(limit, "spellcaster") || strings.EqualFold(limit, "incantatore") {
			m.Requirements = append(m.Requirements, requirementCondition("spellcaster"))
		}
	}
}
func projectPoison(m *v2.Mechanics, o object) {
	if n, ok := number(o["cost"]); ok {
		m.Equipment = &v2.EquipmentStats{Cost: measure(n, "gp", "currency")}
	}
}
