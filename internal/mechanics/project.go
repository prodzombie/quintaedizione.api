package mechanics

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
)

type object = map[string]any

func obj(v any) object { m, _ := v.(object); return m }
func arr(v any) []any  { a, _ := v.([]any); return a }
func objects(v any) []object {
	if m := obj(v); m != nil {
		return []object{m}
	}
	var out []object
	for _, a := range arr(v) {
		if m := obj(a); m != nil {
			out = append(out, m)
		}
	}
	return out
}
func str(v any) string { s, _ := v.(string); return s }
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case string:
		f, e := strconv.ParseFloat(n, 64)
		return f, e == nil
	}
	return 0, false
}
func integer(v any) int32 { n, _ := number(v); return int32(n) }
func ptr(v any) *int32 {
	n, ok := number(v)
	if !ok {
		return nil
	}
	i := int32(n)
	return &i
}
func boolPtr(v any) *bool {
	b, ok := v.(bool)
	if !ok {
		return nil
	}
	return &b
}
func flag(v any) bool { b, _ := v.(bool); return b }
func slug(o object) string {
	if s := str(o["slug"]); s != "" {
		return s
	}
	if s := str(o["index"]); s != "" {
		return s
	}
	return ""
}
func ref(kind string, v any) *v2.Reference {
	o := obj(v)
	s := slug(o)
	if s == "" {
		s = str(v)
	}
	if s == "" {
		return nil
	}
	if k := str(o["kind"]); k != "" {
		kind = k
	}
	return &v2.Reference{Kind: kind, Slug: s}
}
func refSlug(v any) string { return slug(obj(v)) }
func keys(o object) []string {
	out := make([]string, 0, len(o))
	for k := range o {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
func fixed(n int32) *v2.Value      { return &v2.Value{Value: &v2.Value_Fixed{Fixed: n}} }
func unlimited() *v2.Value         { return &v2.Value{Value: &v2.Value_Unlimited{Unlimited: true}} }
func statistic(s string) *v2.Value { return &v2.Value{Value: &v2.Value_Statistic{Statistic: s}} }
func die(n, s, b int32) *v2.Value {
	return &v2.Value{Value: &v2.Value_Dice{Dice: &v2.Dice{Terms: []*v2.DiceTerm{{Count: n, Sides: s}}, Bonus: b}}}
}
func measured(q float64, unit, dimension string) *v2.Value {
	return &v2.Value{Value: &v2.Value_Measure{Measure: &v2.Measure{Quantity: q, Unit: unit, Dimension: dimension}}}
}
func measure(q float64, unit, dimension string) *v2.Measure {
	return measured(q, unit, dimension).GetMeasure()
}
func dc(v any) *v2.DC {
	if n := ptr(v); n != nil {
		return &v2.DC{Value: &v2.DC_Fixed{Fixed: *n}}
	}
	return &v2.DC{Value: &v2.DC_Casting{Casting: true}}
}

var rollPattern = regexp.MustCompile(`^(\d+)d(\d+)([+-]\d+)?([+]MOD)?$`)

func value(v any) *v2.Value {
	if b, ok := v.(bool); ok {
		return &v2.Value{Value: &v2.Value_Flag{Flag: b}}
	}
	if n, ok := number(v); ok {
		if float64(int32(n)) == n {
			return fixed(int32(n))
		}
		return measured(n, "", "scalar")
	}
	if o := obj(v); o != nil && o["dice_count"] != nil && o["dice_value"] != nil {
		return die(integer(o["dice_count"]), integer(o["dice_value"]), 0)
	}
	s := strings.ToUpper(strings.ReplaceAll(str(v), " ", ""))
	s = strings.ReplaceAll(s, "D", "d")
	s = strings.ReplaceAll(s, "−", "-")
	if a := rollPattern.FindStringSubmatch(s); a != nil {
		d := die(integer(a[1]), integer(a[2]), integer(a[3]))
		if a[4] != "" {
			d.GetDice().StatisticBonus = "casting_ability_modifier"
		}
		return d
	}
	return nil
}
func sequence(axis string, o object, exact bool) *v2.Value {
	p := &v2.Progression{Axis: axis, Exact: exact}
	for _, k := range keys(o) {
		level, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		if val := value(o[k]); val != nil {
			p.Thresholds = append(p.Thresholds, &v2.Threshold{Level: int32(level), Value: val})
		}
	}
	sort.Slice(p.Thresholds, func(i, j int) bool { return p.Thresholds[i].Level < p.Thresholds[j].Level })
	if len(p.Thresholds) == 0 {
		return nil
	}
	return &v2.Value{Value: &v2.Value_Progression{Progression: p}}
}
func damage(o object) *v2.Damage {
	d := &v2.Damage{Type: refSlug(o["damage_type"]), Amount: value(o["damage_dice"])}
	if d.Amount == nil {
		d.Amount = sequence("slot_level", obj(o["damage_at_slot_level"]), true)
	}
	if d.Amount == nil {
		d.Amount = sequence("character_level", obj(o["damage_at_character_level"]), false)
	}
	if d.Amount == nil {
		return nil
	}
	return d
}
func hurt(d *v2.Damage, outcome, success string) *v2.Effect {
	return &v2.Effect{Effect: &v2.Effect_Damage{Damage: d}, Outcome: outcome, Success: success}
}
func checkSave(o object, casting bool) *v2.Check {
	a := refSlug(o["dc_type"])
	if a == "" {
		return nil
	}
	d := dc(o["dc_value"])
	if !casting && o["dc_value"] == nil {
		d = nil
	}
	return &v2.Check{Actor: "target", Check: &v2.Check_Save{Save: &v2.Save{Ability: a, Dc: d}}}
}
func castGrant(c *v2.Cast) *v2.Grant { return &v2.Grant{Grant: &v2.Grant_Cast{Cast: c}} }
func grant(r *v2.Reference) *v2.Grant {
	if r == nil {
		return nil
	}
	return &v2.Grant{Grant: &v2.Grant_Reference{Reference: r}}
}
func stat(key string, v *v2.Value) *v2.StatValue { return &v2.StatValue{Statistic: key, Value: v} }
func Project(edition, language, kind string, data map[string]any) *v2.Mechanics {
	m := &v2.Mechanics{Partial: true}
	switch kind {
	case "levels":
		projectLevel(m, data)
	case "spells":
		projectSpell(m, edition, language, data)
	case "monsters":
		projectMonster(m, edition, language, data)
	case "equipment":
		projectEquipment(m, data)
	case "magic-items":
		projectItem(m, edition, language, data)
	case "poisons":
		projectPoison(m, data)
	default:
		projectGrants(m, edition, kind, data)
	}
	supplement(m, edition, kind, slug(data))
	return m
}

func projectLevel(m *v2.Mechanics, o object) {
	level := integer(o["level"])
	m.Level = ptr(o["level"])
	put := func(k string, v *v2.Value) {
		if v != nil {
			m.Series = append(m.Series, &v2.Series{Id: k, Progression: &v2.Progression{Axis: "class_level", Exact: true, Thresholds: []*v2.Threshold{{Level: level, Value: v}}}})
		}
	}
	for _, k := range []string{"prof_bonus", "ability_score_bonuses"} {
		put(k, value(o[k]))
	}
	specifics := obj(o["class_specific"])
	for _, k := range keys(specifics) {
		v := value(specifics[k])
		switch k {
		case "rage_count":
			if integer(specifics[k]) == 9999 {
				v = unlimited()
			}
		case "bardic_inspiration_die", "song_of_rest_die", "martial_arts_die":
			if n := integer(specifics[k]); n > 0 {
				v = die(1, n, 0)
			}
		case "unarmored_movement", "unarmored_movement_bonus", "aura_range":
			n, _ := number(specifics[k])
			v = measured(n, "ft", "length")
		case "creating_spell_slots":
			for _, slot := range objects(specifics[k]) {
				m.SlotCreationCosts = append(m.SlotCreationCosts, &v2.SlotCost{Cost: integer(slot["sorcery_point_cost"]), Level: integer(slot["spell_slot_level"])})
			}
		}
		put(k, v)
	}
	casting := obj(o["spellcasting"])
	for _, k := range keys(casting) {
		put(k, value(casting[k]))
	}
	for _, f := range objects(o["features"]) {
		if g := grant(ref("features", f)); g != nil {
			m.Grants = append(m.Grants, g)
		}
	}
	m.Partial = false
}

func durationKind(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "instantaneous"), strings.HasPrefix(s, "istantanea"):
		return "instantaneous"
	case strings.HasPrefix(s, "until dispelled or triggered"), strings.HasPrefix(s, "finché non viene dissolto o innescato"):
		return "until_dispelled_or_triggered"
	case strings.HasPrefix(s, "until dispelled"), strings.HasPrefix(s, "finché non viene dissolto"):
		return "until_dispelled"
	case strings.HasPrefix(s, "special"), strings.HasPrefix(s, "speciale"):
		return "special"
	}
	return ""
}

var measurePattern = regexp.MustCompile(`^(\d+(?:[.,]\d+)?)\s*(feet|foot|ft\.?|meters|metres|metri|metro|m\b|miles?|kilometri|chilometri|km|minutes?|minut[oi]|hours?|or[ae]|days?|giorn[oi]|rounds?|seconds?|second[oi])\b`)

func parseMeasure(s string) *v2.Measure {
	a := measurePattern.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if a == nil {
		return nil
	}
	q, err := strconv.ParseFloat(strings.ReplaceAll(a[1], ",", "."), 64)
	if err != nil {
		return nil
	}
	unit := a[2]
	dimension := "length"
	switch {
	case unit == "ft" || unit == "ft." || unit == "feet" || unit == "foot":
		unit = "ft"
	case unit == "m" || strings.HasPrefix(unit, "met"):
		unit = "m"
	case unit == "km" || unit == "chilometri" || unit == "kilometri":
		unit = "km"
	case strings.HasPrefix(unit, "mile"):
		unit = "mi"
	default:
		dimension = "time"
		switch {
		case strings.HasPrefix(unit, "min"):
			unit = "minute"
		case strings.HasPrefix(unit, "hour") || strings.HasPrefix(unit, "or"):
			unit = "hour"
		case strings.HasPrefix(unit, "day") || strings.HasPrefix(unit, "giorn"):
			unit = "day"
		case strings.HasPrefix(unit, "round"):
			unit = "round"
		case strings.HasPrefix(unit, "second"):
			unit = "second"
		}
	}
	return measure(q, unit, dimension)
}
func spellDuration(o object) *v2.Duration {
	s := strings.ToLower(str(o["duration"]))
	d := &v2.Duration{Concentration: flag(o["concentration"])}
	s = strings.TrimPrefix(s, "concentrazione, ")
	d.UpTo = strings.HasPrefix(s, "up to ") || strings.HasPrefix(s, "fino a ")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "up to "), "fino a ")
	d.Kind = durationKind(s)
	if d.Time = parseMeasure(s); d.Time != nil {
		d.Kind = "timed"
	}
	if d.Kind == "" {
		return nil
	}
	return d
}
func activations(s string, ritual bool) []*v2.Activation {
	a := &v2.Activation{Text: s}
	low := strings.TrimPrefix(strings.ToLower(s), "1 ")
	switch {
	case strings.HasPrefix(low, "action (overgrowth)"), strings.HasPrefix(low, "azione (groviglio)"), low == "azione o 8 ore":
		return []*v2.Activation{{Economy: "action", Text: s}, {Economy: "long_cast", Time: measure(8, "hour", "time"), Text: s}}
	case strings.HasPrefix(low, "bonus action"), strings.HasPrefix(low, "azione bonus"):
		a.Economy = "bonus_action"
	case strings.HasPrefix(low, "reaction"), strings.HasPrefix(low, "reazione"):
		a.Economy = "reaction"
	case low == "action", low == "azione":
		a.Economy = "action"
	default:
		if a.Time = parseMeasure(s); a.Time == nil {
			return nil
		}
		a.Economy = "long_cast"
	}
	if idx := strings.Index(s, ","); idx >= 0 {
		a.Trigger = strings.TrimSpace(s[idx+1:])
	} else if a.Economy == "bonus_action" && len(low) > len("bonus action") {
		a.Trigger = s
	}
	out := []*v2.Activation{a}
	if ritual {
		out = append(out, &v2.Activation{Economy: "long_cast", Ritual: true, Time: measure(10, "minute", "additional_time")})
	}
	return out
}
func projectSpell(m *v2.Mechanics, edition, language string, o object) {
	m.Level = ptr(o["level"])
	m.Activations = activations(str(o["casting_time"]), flag(o["ritual"]))
	m.Duration = spellDuration(o)
	m.Range = parseMeasure(str(o["range"]))
	s := strings.ToLower(str(o["range"]))
	switch {
	case strings.HasPrefix(s, "self"), strings.HasPrefix(s, "incantatore"):
		m.RangeKind = "self"
	case s == "touch" || s == "contatto":
		m.RangeKind = "touch"
	case s == "sight" || s == "vista":
		m.RangeKind = "sight"
	case s == "unlimited" || s == "illimitata":
		m.RangeKind = "unlimited"
	case m.Range != nil:
		m.RangeKind = "distance"
	default:
		m.RangeKind = "special"
	}
	if a := obj(o["area_of_effect"]); a != nil {
		area := &v2.Area{Id: "area", Shape: str(a["type"])}
		if n, ok := number(a["size"]); ok {
			area.Size = measure(n, "", "length")
		}
		if mm := obj(a["measurement"]); mm != nil {
			area.Measurement = str(mm["kind"])
			if q, ok := number(mm["value"]); ok {
				area.Size = measure(q, str(mm["unit"]), "length")
			}
		}
		m.Areas = append(m.Areas, area)
	}
	saves := objects(o["dc"])
	saves = append(saves, objects(o["additional_saving_throws"])...)
	for i, save := range saves {
		m.Events = append(m.Events, &v2.Event{Id: fmt.Sprintf("save-%d", i+1), Check: checkSave(save, true), Note: str(save["trigger"]), Success: str(save["dc_success"]), Partial: true})
	}
	if attack := str(o["attack_type"]); attack != "" {
		m.Events = append(m.Events, &v2.Event{Id: "attack", Check: &v2.Check{Actor: "caster", Check: &v2.Check_Attack{Attack: &v2.Attack{Type: attack}}}, Partial: true})
	}
	event := &v2.Event{Id: "effect", Partial: true}
	outcome, success := "", ""
	if len(m.Events) == 1 {
		event = m.Events[0]
		if len(saves) == 1 {
			outcome = "failure"
			success = str(saves[0]["dc_success"])
		} else {
			outcome = "hit"
		}
	}
	for _, raw := range objects(o["damage"]) {
		if d := damage(raw); d != nil {
			event.Effects = append(event.Effects, hurt(d, outcome, success))
		}
	}
	if v := sequence("slot_level", obj(o["heal_at_slot_level"]), true); v != nil {
		event.Effects = append(event.Effects, &v2.Effect{Effect: &v2.Effect_Healing{Healing: &v2.Healing{Amount: v}}})
	}
	if event.Id == "effect" && len(event.Effects) > 0 {
		m.Events = append(m.Events, event)
	}
}
