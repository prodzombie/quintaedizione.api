package mechanics

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var actionGroups = []struct{ key, economy string }{{"actions", "action"}, {"special_abilities", "passive"}, {"bonus_actions", "bonus_action"}, {"reactions", "reaction"}, {"legendary_actions", "legendary_action"}}

type monsterAttackFact struct {
	Type      string
	Reach     *float64
	Range     *float64
	LongRange *float64
	Weapon    string
	NotAttack bool
}

//go:embed monster_attacks.json
var rawMonsterAttacks []byte

var monsterAttacks = loadMonsterAttacks()

func loadMonsterAttacks() map[string]map[string]map[string]monsterAttackFact {
	var facts map[string]map[string]map[string]monsterAttackFact
	if err := json.Unmarshal(rawMonsterAttacks, &facts); err != nil {
		panic(err)
	}
	return facts
}

type monsterConditionFact struct {
	EscapeDC          int32
	DCIsEscape        bool
	HitConditions     []string
	HitTarget         string
	FailureConditions []string
	Save              *struct {
		Ability string
		DC      int32
	}
	SaveWhen   string
	SaveTarget string
	Duration   *struct {
		Quantity float64
		Unit     string
	}
}

//go:embed monster_conditions.json
var rawMonsterConditions []byte

var monsterConditions = loadMonsterConditions()

func loadMonsterConditions() map[string]map[string]map[string]monsterConditionFact {
	var facts map[string]map[string]map[string]monsterConditionFact
	if err := json.Unmarshal(rawMonsterConditions, &facts); err != nil {
		panic(err)
	}
	return facts
}

type monsterLegendaryFact struct {
	CapacityInLair int32
	Costs          map[string]int32
	Cooldowns      []string
}

//go:embed monster_legendary.json
var rawMonsterLegendary []byte

var monsterLegendary = loadMonsterLegendary()

func loadMonsterLegendary() map[string]map[string]monsterLegendaryFact {
	var facts map[string]map[string]monsterLegendaryFact
	if err := json.Unmarshal(rawMonsterLegendary, &facts); err != nil {
		panic(err)
	}
	return facts
}

//go:embed monster_breaths.json
var rawMonsterBreaths []byte

var monsterBreaths = loadMonsterBreaths()

func loadMonsterBreaths() map[string]map[string]map[string]map[int]*v2.Event {
	var source map[string]map[string]map[string]map[int]json.RawMessage
	if err := json.Unmarshal(rawMonsterBreaths, &source); err != nil {
		panic(err)
	}
	facts := map[string]map[string]map[string]map[int]*v2.Event{}
	for edition, monsters := range source {
		facts[edition] = map[string]map[string]map[int]*v2.Event{}
		for slug, actions := range monsters {
			facts[edition][slug] = map[string]map[int]*v2.Event{}
			for id, options := range actions {
				facts[edition][slug][id] = map[int]*v2.Event{}
				for index, raw := range options {
					event := &v2.Event{}
					if err := protojson.Unmarshal(raw, event); err != nil {
						panic(err)
					}
					facts[edition][slug][id][index] = event
				}
			}
		}
	}
	return facts
}

type actionRequirement struct {
	rule *v2.Requirement
}

func (r *actionRequirement) UnmarshalJSON(raw []byte) error {
	r.rule = &v2.Requirement{}
	return protojson.Unmarshal(raw, r.rule)
}

type multiattackFact struct {
	Optional []string
	Requires map[string]actionRequirement
	Choice   actionRequirement
	Options  map[int]actionRequirement
}

//go:embed monster_multiattacks.json
var rawMultiattacks []byte

var multiattacks = loadMultiattacks()

func loadMultiattacks() map[string]map[string]map[string]multiattackFact {
	var facts map[string]map[string]map[string]multiattackFact
	if err := json.Unmarshal(rawMultiattacks, &facts); err != nil {
		panic(err)
	}
	return facts
}

func (f multiattackFact) use(a object) *v2.ActionUse {
	use := &v2.ActionUse{ActionId: str(a["action_id"]), Spell: ref("spells", a["spell_slug"]), Note: str(a["desc"])}
	use.Optional = slices.Contains(f.Optional, use.ActionId)
	use.Requirement = proto.CloneOf(f.Requires[use.ActionId].rule)
	count := value(a["count"])
	switch strings.ToLower(str(a["count"])) {
	case "number of heads", "numero di teste":
		count = statistic("number_of_heads")
	}
	if _, ok := count.GetValue().(*v2.Value_Fixed); ok {
		use.Count = count.GetFixed()
	} else {
		use.CountFormula = count
	}
	return use
}

func projectMonster(m *v2.Mechanics, edition string, o object) {
	attacks := monsterAttacks[edition][slug(o)]
	multi := multiattacks[edition][slug(o)]
	conditions := monsterConditions[edition][slug(o)]
	legendary := monsterLegendary[edition][slug(o)]
	breaths := monsterBreaths[edition][slug(o)]
	if len(objects(o["legendary_actions"])) > 0 {
		m.Resources = append(m.Resources, turnResource("legendary-actions", 3))
		if legendary.CapacityInLair > 0 {
			m.Statistics = append(m.Statistics, stat("legendary_actions_in_lair", fixed(legendary.CapacityInLair)))
		}
	}
	s := &v2.MonsterStats{HitPoints: ptr(o["hit_points"]), Xp: ptr(o["xp"]), ProficiencyBonus: ptr(o["proficiency_bonus"])}
	m.Monster = s
	s.HitRoll = value(o["hit_points_roll"]).GetDice()
	if s.HitRoll == nil {
		s.HitRoll = value(o["hit_dice"]).GetDice()
	}
	if cr, ok := number(o["challenge_rating"]); ok {
		s.ChallengeRating = &cr
	}
	for _, a := range objects(o["armor_class"]) {
		d := &v2.Defense{Type: str(a["type"]), Value: integer(a["value"]), Spell: ref("spells", a["spell"])}
		for _, r := range arr(a["armor"]) {
			if ri := ref("equipment", r); ri != nil {
				d.Equipment = append(d.Equipment, ri)
			}
		}
		s.ArmorClass = append(s.ArmorClass, d)
	}
	for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
		if v := value(o[ability]); v != nil {
			s.Abilities = append(s.Abilities, stat(ability, v))
		}
	}
	for _, group := range []struct {
		key string
		out *[]*v2.StatValue
	}{{"speed", &s.Speeds}, {"senses", &s.Senses}} {
		data := obj(o[group.key])
		for _, k := range keys(data) {
			v := value(data[k])
			if mm := parseMeasure(str(data[k])); mm != nil {
				v = &v2.Value{Value: &v2.Value_Measure{Measure: mm}}
			}
			if v != nil {
				*group.out = append(*group.out, stat(k, v))
			}
		}
	}
	for _, p := range objects(o["proficiencies"]) {
		s.Proficiencies = append(s.Proficiencies, stat(refSlug(p["proficiency"]), value(p["value"])))
	}
	s.Resistances = damageDefenses(o["damage_resistances"])
	s.Immunities = damageDefenses(o["damage_immunities"])
	s.Vulnerabilities = damageDefenses(o["damage_vulnerabilities"])
	for _, r := range arr(o["condition_immunities"]) {
		if ri := ref("conditions", r); ri != nil {
			s.ConditionImmunities = append(s.ConditionImmunities, ri)
		}
	}

	for _, group := range actionGroups {
		for _, a := range objects(o[group.key]) {
			id := str(a["id"])
			act := &v2.Action{Id: id, Name: str(a["name"]), Activation: &v2.Activation{Economy: group.economy}, Partial: true}
			if group.economy == "legendary_action" {
				cost := legendary.Costs[id]
				if cost == 0 {
					cost = 1
				}
				act.Activation.Costs = append(act.Activation.Costs, &v2.Cost{Resource: "legendary-actions", Amount: fixed(cost)})
				act.Activation.Trigger = "end_of_another_creatures_turn"
				if slices.Contains(legendary.Cooldowns, id) {
					cooldown := id + "-cooldown"
					m.Resources = append(m.Resources, turnResource(cooldown, 1))
					act.Activation.Costs = append(act.Activation.Costs, &v2.Cost{Resource: cooldown, Amount: fixed(1)})
				}
			}
			if raw := obj(a["usage"]); raw != nil {
				if r := usage(id, raw); r != nil {
					m.Resources = append(m.Resources, r)
					act.Activation.Costs = append(act.Activation.Costs, &v2.Cost{Resource: r.Id, Amount: fixed(1)})
				}
			}
			conditionFact := conditions[id]
			addActionEvents(&act.Events, a, attacks[id], conditionFact.DCIsEscape)
			for _, nested := range objects(a["attacks"]) {
				addActionEvents(&act.Events, nested, monsterAttackFact{}, false)
			}
			addMonsterConditions(act, conditionFact)
			fact := multi[id]
			for _, use := range objects(a["actions"]) {
				act.Sequence = append(act.Sequence, fact.use(use))
			}
			if choice := obj(a["action_options"]); choice != nil {
				c := &v2.Choice{Id: "action_options", Count: integer(choice["choose"]), Requirement: proto.CloneOf(fact.Choice.rule)}
				for i, op := range objects(obj(choice["from"])["options"]) {
					s := &v2.Selection{Requirement: proto.CloneOf(fact.Options[i].rule)}
					for _, item := range objects(op["items"]) {
						s.Actions = append(s.Actions, fact.use(item))
					}
					if op["action_name"] != nil {
						s.Actions = append(s.Actions, fact.use(op))
					}
					c.Options = append(c.Options, s)
				}
				act.Choices = append(act.Choices, c)
			}
			for _, key := range []string{"options", "damage"} {
				for _, options := range objects(a[key]) {
					if options["choose"] == nil {
						continue
					}
					c := &v2.Choice{Id: key, Count: integer(options["choose"])}
					for index, op := range objects(obj(options["from"])["options"]) {
						s := &v2.Selection{Name: str(op["name"]), Note: str(op["notes"])}
						if op["dc"] != nil {
							addActionEvents(&s.Events, op, monsterAttackFact{}, false)
							if fact := breaths[id][index]; fact != nil && len(s.Events) > 0 {
								proto.Merge(s.Events[0], fact)
							}
						} else if key == "damage" {
							addActionEvents(&s.Events, object{"attack_bonus": a["attack_bonus"], "damage": op}, attacks[id], false)
						}
						c.Options = append(c.Options, s)
					}
					act.Choices = append(act.Choices, c)
				}
			}
			if casting := obj(a["spellcasting"]); casting != nil {
				projectCasting(m, act, casting)
			}
			m.Actions = append(m.Actions, act)
		}
	}
}

var damageTypeAliases = map[string]string{
	"acido": "acid", "contundente": "bludgeoning", "freddo": "cold", "fuoco": "fire", "forza": "force", "fulmine": "lightning", "necrotico": "necrotic", "perforante": "piercing", "veleno": "poison", "psichico": "psychic", "radiante": "radiant", "radioso": "radiant", "tagliente": "slashing", "tuono": "thunder",
}

func damageDefenses(raw any) []string {
	defenses := stringList(raw)
	for i, defense := range defenses {
		if slug := damageTypeAliases[defense]; slug != "" {
			defenses[i] = slug
		}
	}
	return defenses
}

func stringList(v any) []string {
	var out []string
	for _, a := range arr(v) {
		if s := str(a); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func addActionEvents(events *[]*v2.Event, a object, fact monsterAttackFact, dcIsEscape bool) {
	event := &v2.Event{Id: fmt.Sprintf("event-%d", len(*events)+1), Partial: true}
	if b := ptr(a["attack_bonus"]); b != nil && !fact.NotAttack {
		attack := &v2.Attack{Bonus: b, Type: fact.Type, Weapon: ref("equipment", fact.Weapon)}
		if fact.Reach != nil {
			attack.Reach = measure(*fact.Reach, "ft", "length")
		}
		if fact.Range != nil {
			attack.Range = measure(*fact.Range, "ft", "length")
		}
		if fact.LongRange != nil {
			attack.LongRange = measure(*fact.LongRange, "ft", "length")
		}
		event.Check = &v2.Check{Actor: "actor", Check: &v2.Check_Attack{Attack: attack}}
	}
	save := obj(a["dc"])
	if dcIsEscape {
		save = nil
	}
	if save != nil && event.Check == nil {
		event.Check = checkSave(save, false)
	}
	outcome, success := "", ""
	if event.Check.GetAttack() != nil {
		outcome = "hit"
	} else if event.Check.GetSave() != nil {
		outcome = "failure"
		success = str(save["success_type"])
		event.Success = success
	}
	for _, raw := range objects(a["damage"]) {
		if d := damage(raw); d != nil {
			if specific := obj(raw["dc"]); specific != nil {
				*events = append(*events, &v2.Event{Id: fmt.Sprintf("damage-%d", len(*events)+1), Check: checkSave(specific, false), Effects: []*v2.Effect{hurt(d, "failure", str(specific["success_type"]))}, Partial: true})
			} else {
				event.Effects = append(event.Effects, hurt(d, outcome, success))
			}
		}
	}
	if event.Check != nil || len(event.Effects) > 0 {
		*events = append(*events, event)
	}
	if save != nil && event.Check.GetAttack() != nil {
		*events = append(*events, &v2.Event{Id: "save", Check: checkSave(save, false), Partial: true})
	}
}
func addMonsterConditions(act *v2.Action, fact monsterConditionFact) {
	var attack, save *v2.Event
	for _, event := range act.Events {
		if event.GetCheck().GetAttack() != nil {
			attack = event
		}
		if event.GetCheck().GetSave() != nil {
			save = event
		}
	}
	if fact.Save != nil {
		save = &v2.Event{Id: "condition-save", When: fact.SaveWhen, Target: fact.SaveTarget, Partial: true, Check: &v2.Check{Actor: "target", Check: &v2.Check_Save{Save: &v2.Save{Ability: fact.Save.Ability, Dc: &v2.DC{Value: &v2.DC_Fixed{Fixed: fact.Save.DC}}}}}}
		act.Events = append(act.Events, save)
	}
	if save != nil {
		for _, condition := range fact.FailureConditions {
			effect := &v2.Effect{Outcome: "failure", Effect: &v2.Effect_Condition{Condition: &v2.ConditionEffect{Condition: condition}}}
			if fact.Duration != nil {
				effect.Duration = &v2.Duration{Kind: "timed", UpTo: true, Time: measure(fact.Duration.Quantity, fact.Duration.Unit, "time")}
			}
			save.Effects = append(save.Effects, effect)
		}
	}
	if attack != nil && len(fact.HitConditions) > 0 {
		if fact.HitTarget != "" {
			attack = &v2.Event{Id: "hit-conditions", When: "hit", Target: fact.HitTarget, Partial: true}
			act.Events = append(act.Events, attack)
		}
		for _, condition := range fact.HitConditions {
			attack.Effects = append(attack.Effects, &v2.Effect{Outcome: "hit", Effect: &v2.Effect_Condition{Condition: &v2.ConditionEffect{Condition: condition}}})
		}
	}
	if fact.EscapeDC > 0 {
		act.Events = append(act.Events, &v2.Event{Id: "escape", When: "escape_attempt", Target: "grappled_creature", Partial: true,
			Check:   &v2.Check{Actor: "target", Check: &v2.Check_Ability{Ability: &v2.AbilityCheck{Dc: &v2.DC{Value: &v2.DC_Fixed{Fixed: fact.EscapeDC}}}}},
			Effects: []*v2.Effect{{Outcome: "success", Effect: &v2.Effect_Condition{Condition: &v2.ConditionEffect{Condition: "grappled", Remove: true}}}}})
	}
}

func turnResource(id string, capacity int32) *v2.Resource {
	return &v2.Resource{Id: id, Capacity: fixed(capacity), Recovery: []*v2.Recovery{{When: "start_of_turn", Amount: fixed(capacity)}}}
}

func usage(id string, o object) *v2.Resource {
	r := &v2.Resource{Id: id}
	switch str(o["type"]) {
	case "per day":
		r.Capacity = value(o["times"])
		r.Recovery = []*v2.Recovery{{When: "day", Amount: r.Capacity}}
	case "recharge on roll":
		r.Capacity = fixed(1)
		r.Recovery = []*v2.Recovery{{When: "recharge_roll", Amount: value(o["dice"]), MinimumRoll: ptr(o["min_value"])}}
	case "recharge after rest":
		r.Capacity = fixed(1)
		for _, rest := range stringList(o["rest_types"]) {
			r.Recovery = append(r.Recovery, &v2.Recovery{When: rest + "_rest", Amount: fixed(1)})
		}
	default:
		return nil
	}
	return r
}
func projectCasting(m *v2.Mechanics, act *v2.Action, o object) {
	slots := obj(o["slots"])
	for _, k := range keys(slots) {
		id := act.Id + "-slot-" + k
		c := value(slots[k])
		m.Resources = append(m.Resources, &v2.Resource{Id: id, Capacity: c, Recovery: []*v2.Recovery{{When: "long_rest", Amount: c}}})
	}
	for i, s := range objects(o["spells"]) {
		ref := ref("spells", s)
		if ref == nil {
			continue
		}
		cast := &v2.Cast{Spell: ref, Ability: refSlug(o["ability"]), AttackBonus: ptr(o["modifier"]), Level: ptr(s["level"]), Components: stringList(o["components_required"])}
		if o["dc"] != nil {
			cast.SaveDc = dc(o["dc"])
		}
		u := obj(s["usage"])
		cast.Mode = str(u["type"])
		if r := usage(fmt.Sprintf("%s-spell-%d", act.Id, i+1), u); r != nil {
			m.Resources = append(m.Resources, r)
			cast.Resource = r.Id
		} else if cast.Level != nil && *cast.Level > 0 && slots[fmt.Sprint(*cast.Level)] != nil {
			cast.Mode = "slot"
			cast.Resource = fmt.Sprintf("%s-slot-%d", act.Id, *cast.Level)
		} else if cast.Level != nil && *cast.Level == 0 {
			cast.Mode = "at_will"
		}
		g := castGrant(cast)
		g.Activation = &v2.Activation{Economy: act.Activation.Economy, Trigger: act.Activation.Trigger, Costs: append([]*v2.Cost(nil), act.Activation.Costs...)}
		if cast.Resource != "" {
			g.Activation.Costs = append(g.Activation.Costs, &v2.Cost{Resource: cast.Resource, Amount: fixed(1)})
		}
		act.Grants = append(act.Grants, g)
	}
}
