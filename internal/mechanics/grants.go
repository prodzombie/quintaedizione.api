package mechanics

import (
	"fmt"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
)

func projectGrants(m *v2.Mechanics, kind string, o object) {
	for _, field := range []struct{ key, kind string }{{"proficiencies", "proficiencies"}, {"starting_proficiencies", "proficiencies"}, {"languages", "languages"}, {"traits", "traits"}, {"racial_traits", "traits"}, {"saving_throws", "ability-scores"}, {"feat", "feats"}} {
		for _, r := range objects(o[field.key]) {
			if g := grant(ref(field.kind, r)); g != nil {
				m.Grants = append(m.Grants, g)
			}
		}
	}
	for _, raw := range objects(o["starting_equipment"]) {
		if g := grant(ref("equipment", raw["equipment"])); g != nil {
			g.Quantity = ptr(raw["quantity"])
			m.Grants = append(m.Grants, g)
		}
	}
	for _, key := range []string{"proficiency_choices", "language_options", "ability_bonus_options", "starting_equipment_options", "equipment_options", "size_options"} {
		for i, raw := range objects(o[key]) {
			m.Choices = append(m.Choices, choice(fmt.Sprintf("%s-%d", key, i+1), raw))
		}
	}
	for _, specific := range []string{"trait_specific", "feature_specific"} {
		for _, key := range keys(obj(o[specific])) {
			raw := obj(o[specific])[key]
			for i, x := range objects(raw) {
				if x["choose"] != nil {
					m.Choices = append(m.Choices, choice(fmt.Sprintf("%s-%d", key, i+1), x))
				}
			}
		}
	}
	for _, raw := range objects(o["ability_bonuses"]) {
		if mod := abilityBonus(raw); mod != nil {
			m.Modifiers = append(m.Modifiers, mod)
		}
	}
	m.Requirements = append(m.Requirements, requirements(o["prerequisites"])...)
	for _, raw := range objects(o["prerequisite_options"]) {
		options := objects(obj(raw["from"])["options"])
		var alternatives []*v2.Requirement
		for _, option := range options {
			alternatives = append(alternatives, requirements(option)...)
		}
		if integer(raw["choose"]) == 1 && len(alternatives) > 0 {
			m.Requirements = append(m.Requirements, &v2.Requirement{Rule: &v2.Requirement_Any{Any: &v2.RequirementGroup{Requirements: alternatives}}})
		}
	}
	if n := ptr(o["hit_die"]); n != nil {
		m.Statistics = append(m.Statistics, stat("hit_die", die(1, *n, 0)))
	}
	if n, ok := number(o["speed"]); ok {
		m.Modifiers = append(m.Modifiers, &v2.Modifier{Statistic: "speed.walk", Operation: "replace", Value: measured(n, "ft", "length"), Target: "self"})
	}
	if kind == "subclasses" {
		for _, s := range objects(o["spells"]) {
			if r := ref("spells", s["spell"]); r != nil {
				g := castGrant(&v2.Cast{Spell: r, Mode: "available"})
				reqs := requirements(s["prerequisites"])
				switch len(reqs) {
				case 0:
				case 1:
					g.Requirement = reqs[0]
				default:
					g.Requirement = &v2.Requirement{Rule: &v2.Requirement_All{All: &v2.RequirementGroup{Requirements: reqs}}}
				}
				m.Grants = append(m.Grants, g)
			}
		}
	}
	if kind == "traits" {
		specific := obj(o["trait_specific"])
		if breath := obj(specific["breath_weapon"]); breath != nil {
			projectBreathWeapon(m, breath, refSlug(specific["damage_type"]))
		}
		for _, s := range objects(o["spells"]) {
			if r := ref("spells", s["spell"]); r != nil {
				cast := &v2.Cast{Spell: r}
				g := castGrant(cast)
				if uses := str(s["uses"]); uses != "" {
					var capacity *v2.Value
					if uses == "Proficiency Bonus" {
						capacity = statistic("proficiency_bonus")
					} else {
						capacity = value(uses)
					}
					if capacity != nil {
						cast.Resource = "spell-" + r.Slug
						recovery := strings.ReplaceAll(strings.ToLower(str(s["recovery"])), " ", "_")
						m.Resources = append(m.Resources, &v2.Resource{Id: cast.Resource, Capacity: capacity, Recovery: []*v2.Recovery{{When: recovery, Amount: capacity}}})
						g.Activation = &v2.Activation{Costs: []*v2.Cost{{Resource: cast.Resource, Amount: fixed(1)}}}
					}
				}
				m.Grants = append(m.Grants, g)
			}
		}
	}
}
func projectBreathWeapon(m *v2.Mechanics, breath object, resistance string) {
	a := &v2.Action{Id: "breath-weapon", Name: str(breath["name"]), Activation: &v2.Activation{Economy: "action"}, Partial: true}
	save := obj(breath["dc"])
	e := &v2.Event{Id: "breath", Check: checkSave(save, false), Partial: true}
	if raw := obj(breath["area_of_effect"]); raw != nil {
		area := &v2.Area{Id: "breath-weapon-area", Shape: str(raw["type"])}
		if n, ok := number(raw["size"]); ok {
			area.Size = measure(n, "ft", "length")
		}
		m.Areas = append(m.Areas, area)
		e.Area = area.Id
	}
	for _, raw := range objects(breath["damage"]) {
		if d := damage(raw); d != nil {
			e.Effects = append(e.Effects, hurt(d, "failure", str(save["success_type"])))
		}
	}
	if usage := obj(breath["usage"]); str(usage["type"]) == "per rest" {
		if capacity := value(usage["times"]); capacity != nil {
			r := &v2.Resource{Id: a.Id, Capacity: capacity, Recovery: []*v2.Recovery{{When: "short_rest", Amount: capacity}, {When: "long_rest", Amount: capacity}}}
			m.Resources = append(m.Resources, r)
			a.Activation.Costs = []*v2.Cost{{Resource: r.Id, Amount: fixed(1)}}
		}
	}
	if resistance != "" {
		m.Modifiers = append(m.Modifiers, &v2.Modifier{Statistic: "damage_resistance." + resistance, Operation: "grant", Value: value(true), Target: "self", Stacking: "same_source_once"})
	}
	a.Events = append(a.Events, e)
	m.Actions = append(m.Actions, a)
}
func requirementCondition(s string) *v2.Requirement {
	return &v2.Requirement{Rule: &v2.Requirement_Condition{Condition: s}}
}
func abilityBonus(o object) *v2.Modifier {
	r := refSlug(o["ability_score"])
	v := value(o["bonus"])
	if r == "" || v == nil {
		return nil
	}
	return &v2.Modifier{Statistic: r, Operation: "add", Value: v, Target: "self"}
}
func requirements(v any) []*v2.Requirement {
	var out []*v2.Requirement
	for _, p := range objects(v) {
		switch str(p["type"]) {
		case "level", "feature", "spell":
			if slug(p) != "" {
				out = append(out, &v2.Requirement{Rule: &v2.Requirement_Possession{Possession: ref(str(p["type"])+"s", p)}})
			}
		}
		switch str(p["feature_named"]) {
		case "Fighting Style", "Stile di combattimento":
			out = append(out, requirementCondition("feature_named.fighting_style"))
		case "Spellcasting", "Incantesimi":
			out = append(out, requirementCondition("feature_named.spellcasting"))
		}
		if a := refSlug(p["ability_score"]); a != "" {
			if n := value(p["minimum_score"]); n != nil {
				out = append(out, &v2.Requirement{Rule: &v2.Requirement_Statistic{Statistic: &v2.StatisticRequirement{Statistic: a, Comparison: "at_least", Value: n}}})
			}
		}
		for _, key := range []string{"spell", "feature"} {
			if p[key] != nil {
				r := ref(key+"s", p[key])
				if r != nil {
					out = append(out, &v2.Requirement{Rule: &v2.Requirement_Possession{Possession: r}})
				}
			}
		}
		if str(p["type"]) == "level" {
			if n := value(p["level"]); n != nil {
				out = append(out, &v2.Requirement{Rule: &v2.Requirement_Statistic{Statistic: &v2.StatisticRequirement{Statistic: "class_level", Comparison: "at_least", Value: n}}})
			}
		}
		if n := value(p["minimum_level"]); n != nil {
			out = append(out, &v2.Requirement{Rule: &v2.Requirement_Statistic{Statistic: &v2.StatisticRequirement{Statistic: "character_level", Comparison: "at_least", Value: n}}})
		}
	}
	return out
}
func choice(id string, o object) *v2.Choice {
	c := &v2.Choice{Id: id, Count: integer(o["choose"]), Repeatable: boolPtr(o["repeatable"])}
	source := obj(o["from"])
	if cat := ref("equipment-categories", source["equipment_category"]); cat != nil {
		c.Options = append(c.Options, &v2.Selection{Category: cat})
	}
	if all := str(source["all_of_kind"]); all != "" {
		c.Options = append(c.Options, &v2.Selection{AllOfKind: all})
	}
	for _, raw := range arr(source["options"]) {
		if o := obj(raw); o != nil {
			c.Options = append(c.Options, selection(o))
		} else if s := str(raw); s != "" {
			c.Options = append(c.Options, &v2.Selection{Note: s})
		}
	}
	return c
}
func selection(o object) *v2.Selection {
	s := &v2.Selection{Note: str(o["desc"])}
	if str(o["option_type"]) == "size" {
		switch str(o["size"]) {
		case "Small", "Piccola":
			s.Note = "small"
		case "Medium", "Media":
			s.Note = "medium"
		default:
			s.Note = str(o["size"])
		}
	}
	if q := obj(o["choice"]); q != nil {
		s.Choice = choice("nested", q)
	}
	for _, item := range objects(o["items"]) {
		s.Items = append(s.Items, selection(item))
	}
	if g := grant(ref(str(o["of_kind"]), o["of"])); g != nil {
		g.Quantity = ptr(o["count"])
		s.Grants = append(s.Grants, g)
	}
	if g := grant(ref("", o["item"])); g != nil {
		s.Grants = append(s.Grants, g)
	}
	if raw := abilityBonus(o); raw != nil {
		s.Grants = append(s.Grants, &v2.Grant{Grant: &v2.Grant_Modifier{Modifier: raw}})
	}
	if str(o["option_type"]) == "money" {
		q, _ := number(o["count"])
		s.Money = measure(q, str(o["unit"]), "currency")
	}
	return s
}
