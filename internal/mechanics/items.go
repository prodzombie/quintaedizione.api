package mechanics

import (
	"embed"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

//go:embed supplements.json spell_rules.json item_rules.json
var files embed.FS

var supplements = loadSupplements()
var rules = map[string]map[string]map[string]*v2.Mechanics{
	"magic-items": loadRules("item_rules.json"),
	"spells":      loadRules("spell_rules.json"),
}

func readFacts(name string, entries any) {
	raw, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(raw, entries); err != nil {
		panic(err)
	}
}

func facts(payload json.RawMessage, slug string) *v2.Mechanics {
	m := &v2.Mechanics{}
	if err := protojson.Unmarshal(payload, m); err != nil {
		panic(slug + ": " + err.Error())
	}
	return m
}

func loadRules(file string) map[string]map[string]*v2.Mechanics {
	var entries map[string]map[string]json.RawMessage
	readFacts(file, &entries)
	out := map[string]map[string]*v2.Mechanics{}
	for ed, group := range entries {
		out[ed] = map[string]*v2.Mechanics{}
		for slug, raw := range group {
			out[ed][slug] = facts(raw, slug)
		}
	}
	return out
}

func addRules(m, extra *v2.Mechanics) {
	if extra == nil {
		return
	}
	if len(m.Events) == 0 || len(extra.Events) == 0 {
		proto.Merge(m, extra)
		return
	}
	extra = proto.CloneOf(extra)
	extra.Events = slices.DeleteFunc(extra.Events, func(e *v2.Event) bool {
		for _, prior := range m.Events {
			if e.Id != "" && prior.Id == e.Id {
				proto.Merge(prior, e)
				if len(e.Effects) > 0 {
					prior.Partial = e.Partial
				}
				return true
			}
		}
		return false
	})
	proto.Merge(m, extra)
}

func loadSupplements() map[string]map[string]map[string]*v2.Mechanics {
	var entries map[string]map[string]map[string]json.RawMessage
	readFacts("supplements.json", &entries)
	out := map[string]map[string]map[string]*v2.Mechanics{}
	for edition, byKind := range entries {
		out[edition] = map[string]map[string]*v2.Mechanics{}
		for kind, bySlug := range byKind {
			out[edition][kind] = map[string]*v2.Mechanics{}
			for slug, payload := range bySlug {
				out[edition][kind][slug] = facts(payload, slug)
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
