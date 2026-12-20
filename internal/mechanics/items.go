package mechanics

import (
	"embed"
	"encoding/json"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

//go:embed supplements.json
var supplementsFS embed.FS

var supplements = loadSupplements()

func loadSupplements() map[string]map[string]map[string]*v2.Mechanics {
	raw, err := supplementsFS.ReadFile("supplements.json")
	if err != nil {
		panic(err)
	}
	var entries map[string]map[string]map[string]json.RawMessage
	if err = json.Unmarshal(raw, &entries); err != nil {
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
	return out
}
func supplement(m *v2.Mechanics, edition, kind, slug string) {
	s := supplements[edition][kind][slug]
	if s == nil {
		return
	}
	if len(s.Events) > 0 {
		m.Events = nil
	}
	if len(s.Areas) > 0 {
		m.Areas = nil
	}
	proto.Merge(m, s)
}
func projectItem(m *v2.Mechanics, edition, language string, o object) {
	m.Attunement = boolPtr(o["attunement"])
	if m.Attunement == nil {
		if desc := arr(o["desc"]); len(desc) > 0 {
			header := strings.ToLower(str(desc[0]))
			if strings.Contains(header, "requires attunement") || strings.Contains(header, "richiede sintonia") {
				b := true
				m.Attunement = &b
			}
		}
	}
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
