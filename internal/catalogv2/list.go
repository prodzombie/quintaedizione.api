package catalogv2

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func number(v any) *float64 {
	switch n := v.(type) {
	case float64:
		return &n
	case int:
		f := float64(n)
		return &f
	case string:
		a, b, ok := strings.Cut(n, "/")
		if ok {
			x, e := strconv.ParseFloat(a, 64)
			y, f := strconv.ParseFloat(b, 64)
			if e == nil && f == nil && y != 0 {
				n := x / y
				return &n
			}
		}
		f, e := strconv.ParseFloat(n, 64)
		if e == nil {
			return &f
		}
	}
	return nil
}
func integer(v any) *int32 {
	if n := number(v); n != nil {
		i := int32(*n)
		return &i
	}
	return nil
}
func boolean(v any) *bool {
	if b, ok := v.(bool); ok {
		return &b
	}
	return nil
}

func invariant(v any) string {
	if m := object(v); m != nil {
		if slug := str(m["slug"]); slug != "" {
			return slug
		}
		v = m["name"]
	}
	s := strings.ToLower(str(v))
	switch s {
	case "comune":
		return "common"
	case "non comune":
		return "uncommon"
	case "raro", "rara":
		return "rare"
	case "molto raro", "molto rara":
		return "very-rare"
	case "leggendario", "leggendaria":
		return "legendary"
	case "artefatto":
		return "artifact"
	}
	return strings.ReplaceAll(s, " ", "-")
}

func summarize(r, canonical Record) *pb.Summary {
	d := r.Data
	out := &pb.Summary{Reference: reference(r), Name: recordName(r)}
	switch r.Kind {
	case "spells":
		out.Details = &pb.Summary_Spell{Spell: &pb.SpellSummary{Level: integer(d["level"]), School: refSlug(d["school"]), CastingTime: str(d["casting_time"]), Concentration: boolean(d["concentration"]), Ritual: boolean(d["ritual"])}}
	case "magic-items":
		out.Details = &pb.Summary_MagicItem{MagicItem: &pb.MagicItemSummary{Rarity: invariant(canonical.Data["rarity"]), RequiresAttunement: r.Resource.GetMechanics().Attunement}}
	case "monsters":
		m := &pb.MonsterSummary{ChallengeRating: number(d["challenge_rating"]), HitPoints: integer(d["hit_points"]), Size: invariant(canonical.Data["size"]), Type: invariant(canonical.Data["type"])}
		for _, ac := range array(d["armor_class"]) {
			a := object(ac)
			m.ArmorClasses = append(m.ArmorClasses, &pb.ArmorClass{Value: integer(a["value"]), Type: str(a["type"]), Note: str(a["desc"])})
		}
		if n := integer(d["armor_class"]); n != nil {
			m.ArmorClasses = append(m.ArmorClasses, &pb.ArmorClass{Value: n})
		}
		out.Details = &pb.Summary_Monster{Monster: m}
	}
	return out
}

var filterKinds = map[string][]string{
	"source": nil, "type": nil,
	"level": {"spells", "features", "levels"}, "school": {"spells"}, "class": {"spells", "subclasses", "features", "levels", "proficiencies"},
	"ritual": {"spells"}, "concentration": {"spells"}, "rarity": {"magic-items"}, "requires_attunement": {"magic-items"}, "challenge_rating": {"monsters"}, "min_cr": {"monsters"}, "max_cr": {"monsters"},
	"category": {"equipment", "magic-items", "backgrounds", "feats"}, "size": {"races", "species", "monsters", "subraces", "subspecies"}, "ability": {"skills"}, "parent": {"rules"},
	"language_type": {"languages"}, "casting_time": {"spells"}, "saving_throw_ability": {"spells", "monsters"}, "saving_throw": {"spells", "monsters", "classes"}, "damage_type": {"spells", "monsters", "equipment"}, "half_on_save": {"spells", "monsters"},
	"rare": {"languages"}, "feat": {"backgrounds"},
}

func allowedFilter(kind, field string) bool {
	if field == "name" || field == "source" || field == "type" {
		return true
	}
	return slices.Contains(filterKinds[field], kind)
}
func values(v any) []string {
	if a := array(v); a != nil {
		out := []string{}
		for _, x := range a {
			out = append(out, values(x)...)
		}
		return out
	}
	if m := object(v); m != nil {
		if slug := str(m["slug"]); slug != "" {
			return []string{slug}
		}
		return []string{invariant(m)}
	}
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok {
		return []string{invariant(s)}
	}
	return []string{fmt.Sprint(v)}
}
func fieldValues(r Record, field string) []string {
	d := r.Data
	switch field {
	case "name":
		return []string{strings.ToLower(recordName(r))}
	case "source":
		if r.Edition == "5e" {
			return []string{"dnd-2014"}
		}
		return []string{"dnd-2024"}
	case "class":
		return append(values(d["class"]), values(d["classes"])...)
	case "category":
		return slices.Concat(values(d["category"]), values(d["equipment_category"]), values(d["equipment_categories"]))
	case "ability":
		return values(d["ability_score"])
	case "saving_throw":
		return values(d["saving_throws"])
	case "requires_attunement":
		if b := r.Resource.GetMechanics().Attunement; b != nil {
			return []string{strconv.FormatBool(*b)}
		}
		return nil
	case "casting_time":
		var result []string
		for _, a := range r.Resource.GetMechanics().GetActivations() {
			if !a.GetRitual() && a.GetEconomy() != "" {
				result = append(result, a.GetEconomy())
			}
		}
		return result
	case "language_type":
		return values(d["type"])
	case "rare":
		return values(d["is_rare"])
	case "challenge_rating":
		if n := number(d[field]); n != nil {
			return []string{fmt.Sprint(*n)}
		}
		return nil
	case "rarity":
		return []string{invariant(d["rarity"])}
	}
	return values(d[field])
}
func listValues(l protoreflect.List) []string {
	out := make([]string, 0, l.Len())
	for i := 0; i < l.Len(); i++ {
		out = append(out, fmt.Sprint(l.Get(i).Interface()))
	}
	return out
}
func validFilters(kind string, f *pb.Filters) error {
	if f == nil {
		return nil
	}
	var err error
	f.ProtoReflect().Range(func(d protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		name := string(d.Name())
		if !allowedFilter(kind, name) {
			err = status.Errorf(codes.InvalidArgument, "filters.%s: unsupported for %s", name, kind)
			return false
		}
		if d.IsList() && d.Kind() == protoreflect.StringKind {
			for _, s := range listValues(v.List()) {
				if strings.TrimSpace(s) == "" {
					err = status.Errorf(codes.InvalidArgument, "filters.%s: empty value", name)
					return false
				}
			}
		}
		return true
	})
	for _, v := range f.GetLevel() {
		if v < 0 || v > 20 || (kind == "spells" && v > 9) {
			return status.Error(codes.InvalidArgument, "filters.level: out of range")
		}
	}
	for _, v := range f.GetChallengeRating() {
		if v < 0 || v > 30 || math.IsNaN(v) || math.IsInf(v, 0) {
			return status.Error(codes.InvalidArgument, "filters.challenge_rating: out of range")
		}
	}
	for _, v := range []*float64{f.MinCr, f.MaxCr} {
		if v != nil && (*v < 0 || *v > 30 || math.IsNaN(*v) || math.IsInf(*v, 0)) {
			return status.Error(codes.InvalidArgument, "filters.challenge_rating: out of range")
		}
	}
	for _, ability := range slices.Concat(f.Ability, f.SavingThrow, f.SavingThrowAbility) {
		if !slices.Contains([]string{"str", "dex", "con", "int", "wis", "cha"}, ability) {
			return status.Error(codes.InvalidArgument, "filters.ability: invalid abbreviation")
		}
	}
	if f.MinCr != nil && f.MaxCr != nil && *f.MinCr > *f.MaxCr {
		return status.Error(codes.InvalidArgument, "filters.min_cr: exceeds max_cr")
	}
	return err
}
func choiceEvents(choices []*pb.Choice) []*pb.Event {
	var events []*pb.Event
	var addSelection func(*pb.Selection)
	addSelection = func(s *pb.Selection) {
		events = append(events, s.GetEvents()...)
		for _, item := range s.GetItems() {
			addSelection(item)
		}
		for _, option := range s.GetChoice().GetOptions() {
			addSelection(option)
		}
	}
	for _, choice := range choices {
		for _, option := range choice.GetOptions() {
			addSelection(option)
		}
	}
	return events
}

func mechanicEvents(m *pb.Mechanics) []*pb.Event {
	events := slices.Clone(m.GetEvents())
	events = append(events, choiceEvents(m.GetChoices())...)
	for _, a := range m.GetActions() {
		events = append(events, a.GetEvents()...)
		events = append(events, choiceEvents(a.GetChoices())...)
	}
	return events
}

func eventsMatch(m *pb.Mechanics, f *pb.Filters) bool {
	save := slices.Concat(f.GetSavingThrowAbility(), f.GetSavingThrow())
	for _, e := range mechanicEvents(m) {
		if len(save) > 0 && !slices.Contains(save, e.GetCheck().GetSave().GetAbility()) {
			continue
		}
		if len(f.GetDamageType()) == 0 && f.HalfOnSave == nil {
			return true
		}
		for _, effect := range e.GetEffects() {
			if effect.GetDamage() == nil {
				continue
			}
			if len(f.GetDamageType()) > 0 && !slices.Contains(f.GetDamageType(), effect.GetDamage().GetType()) {
				continue
			}
			if f.HalfOnSave != nil && (e.GetCheck().GetSave() == nil || effect.GetSuccess() == "" || (effect.GetSuccess() == "half") != *f.HalfOnSave) {
				continue
			}
			return true
		}
	}
	if len(save) == 0 && f.HalfOnSave == nil {
		return slices.Contains(f.GetDamageType(), m.GetEquipment().GetDamage().GetType()) ||
			slices.Contains(f.GetDamageType(), m.GetEquipment().GetTwoHandedDamage().GetType())
	}
	return false
}
func facetValues(r Record, field string, filters *pb.Filters) []string {
	m := r.Resource.GetMechanics()
	var candidates []string
	switch field {
	case "saving_throw", "saving_throw_ability":
		if r.Kind == "classes" {
			return fieldValues(r, field)
		}
		for _, e := range mechanicEvents(m) {
			candidates = append(candidates, e.GetCheck().GetSave().GetAbility())
		}
	case "damage_type":
		for _, e := range mechanicEvents(m) {
			for _, effect := range e.GetEffects() {
				candidates = append(candidates, effect.GetDamage().GetType())
			}
		}
		candidates = append(candidates, m.GetEquipment().GetDamage().GetType(), m.GetEquipment().GetTwoHandedDamage().GetType())
	case "half_on_save":
		candidates = []string{"true", "false"}
	default:
		return fieldValues(r, field)
	}
	query := &pb.Filters{SavingThrowAbility: slices.Concat(filters.GetSavingThrow(), filters.GetSavingThrowAbility()), DamageType: filters.GetDamageType()}
	if filters != nil {
		query.HalfOnSave = filters.HalfOnSave
	}
	var results []string
	for _, candidate := range candidates {
		if candidate == "" || slices.Contains(results, candidate) {
			continue
		}
		switch field {
		case "saving_throw", "saving_throw_ability":
			query.SavingThrowAbility = []string{candidate}
		case "damage_type":
			query.DamageType = []string{candidate}
		case "half_on_save":
			query.HalfOnSave = proto.Bool(candidate == "true")
		}
		if eventsMatch(m, query) {
			results = append(results, candidate)
		}
	}
	return results
}

func matches(r, canonical Record, f *pb.Filters) bool {
	if f == nil {
		return true
	}
	valid := true
	f.ProtoReflect().Range(func(d protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		name := string(d.Name())
		switch name {
		case "saving_throw":
			if r.Kind != "classes" {
				return true
			}
			fallthrough
		default:
			options := fieldValues(canonical, name)
			if name == "name" || name == "requires_attunement" {
				options = fieldValues(r, name)
			}
			valid = false
			for _, wanted := range listValues(v.List()) {
				if name == "name" && strings.Contains(strings.ToLower(recordName(r)), strings.ToLower(wanted)) || slices.Contains(options, invariant(wanted)) {
					valid = true
					break
				}
			}
		case "saving_throw_ability", "damage_type", "half_on_save":
			return true
		case "min_cr", "max_cr":
			n := number(r.Data["challenge_rating"])
			valid = n != nil && ((name == "min_cr" && *n >= v.Float()) || (name == "max_cr" && *n <= v.Float()))

		}
		return valid
	})
	if !valid {
		return false
	}
	if r.Kind == "classes" {
		return true
	}
	if len(f.SavingThrow) == 0 && len(f.SavingThrowAbility) == 0 && len(f.DamageType) == 0 && f.HalfOnSave == nil {
		return true
	}
	return eventsMatch(canonical.Resource.GetMechanics(), f)
}

func (s *Service) List(ctx context.Context, req *pb.ListRequest) (*pb.ListResponse, error) {
	kind := req.GetKind()
	if !knownKind(kind) {
		return nil, status.Error(codes.InvalidArgument, "kind: unknown resource kind")
	}
	if err := validFilters(kind, req.GetFilters()); err != nil {
		return nil, err
	}
	order := req.GetSort()
	if order != "" && order != "name" && order != "-name" && order != "slug" && order != "-slug" && order != "asc" && order != "desc" {
		return nil, status.Error(codes.InvalidArgument, "sort: expected name, -name, slug or -slug")
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	lang := cataloglanguage.FromContext(ctx)
	rows := []Record{}
	for _, r := range p.records[lang] {
		if r.Kind == kind && matches(r, p.canonicalRecord(r), req.GetFilters()) {
			rows = append(rows, r)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if strings.HasSuffix(order, "slug") || recordName(a) == recordName(b) {
			if strings.HasPrefix(order, "-") {
				return a.Slug > b.Slug
			}
			return a.Slug < b.Slug
		}
		if order == "-name" || order == "desc" {
			return recordName(a) > recordName(b)
		}
		return recordName(a) < recordName(b)
	})
	scope := proto.Clone(req).(*pb.ListRequest)
	scope.PageToken = ""
	scope.PageSize = 0
	if scope.Filters != nil && proto.Size(scope.Filters) == 0 {
		scope.Filters = nil
	}
	if scope.Sort == "name" || scope.Sort == "asc" {
		scope.Sort = ""
	}
	if scope.Sort == "desc" {
		scope.Sort = "-name"
	}
	start, end, next, err := page(p, "list:"+lang, scope, req.GetPageSize(), req.GetPageToken(), len(rows))
	if err != nil {
		return nil, err
	}
	out := &pb.ListResponse{Revision: p.revision, NextPageToken: next, TotalCount: int32(len(rows))}
	counts := map[string]map[string]int32{}
	for field := range filterKinds {
		if !allowedFilter(kind, field) {
			continue
		}
		counts[field] = map[string]int32{}
		for _, r := range rows {
			seen := map[string]bool{}
			canonical := p.canonicalRecord(r)
			if field == "requires_attunement" {
				canonical = r
			}
			for _, v := range facetValues(canonical, field, req.GetFilters()) {
				if v != "" && !seen[v] {
					counts[field][v]++
					seen[v] = true
				}
			}
		}
	}
	for field, values := range counts {
		for value, count := range values {
			out.FilterCounts = append(out.FilterCounts, &pb.FilterCount{Field: field, Value: value, Count: count})
		}
	}
	sort.Slice(out.FilterCounts, func(i, j int) bool {
		a, b := out.FilterCounts[i], out.FilterCounts[j]
		return a.Field+":"+a.Value < b.Field+":"+b.Value
	})
	for _, r := range rows[start:end] {
		out.Items = append(out.Items, summarize(r, p.canonicalRecord(r)))
	}
	return out, nil
}
