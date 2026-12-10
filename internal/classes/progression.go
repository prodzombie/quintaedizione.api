package classes

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Feature struct {
	ID          string
	Name        string
	Description string
	Resource    *FeatureResource
	Scales      []FeatureScale
}

type FeatureResource struct {
	Name     string             `json:"name"`
	Recovery []ResourceRecovery `json:"recovery"`
}

type ResourceRecovery struct {
	Rest   string `json:"rest"`
	Amount string `json:"amount"`
}

type FeatureScale struct {
	ClassLevel  int  `json:"class_level"`
	MaximumUses *int `json:"maximum_uses,omitempty"`
	Unlimited   bool `json:"unlimited"`
	DamageBonus *int `json:"damage_bonus,omitempty"`
}

type LevelReferences struct {
	Number          int
	SubclassID      string
	FeatureIDs      []string
	RageCount       *int
	RageDamageBonus *int
}

type ClassProgressionSource struct {
	Levels     []LevelReferences
	Subclasses []Subclass
	Features   map[string]Feature
}

func (row LevelReferences) Resolve(features map[string]Feature) (Level, error) {
	level := Level{Number: row.Number}
	for _, id := range row.FeatureIDs {
		feature, found := features[id]
		if !found {
			return Level{}, fmt.Errorf("level %d references missing feature %q", row.Number, id)
		}
		level.Features = append(level.Features, feature)
	}
	return level, nil
}

func (s *Service) GetClassDetail(ctx context.Context, id, language string) (*Class, error) {
	class, err := s.getClass(ctx, id, language)
	if err != nil {
		return nil, err
	}
	source, err := s.repo.LoadClassProgression(ctx, id, language)
	if err != nil {
		s.logger.Error("failed to load class progression", "id", id, "error", err)
		return nil, shared.NewInternalError(err)
	}
	class.Events = append(class.Events, startingClassEvent(class))
	if class.MultiClassing != nil {
		class.Events = append(class.Events, multiclassEntryEvent(class.MultiClassing))
	}
	featureIDs := make([]string, 0, len(source.Features))
	for featureID := range source.Features {
		featureIDs = append(featureIDs, featureID)
	}
	sort.Strings(featureIDs)
	class.FeatureDefinitions = make([]Feature, 0, len(featureIDs))
	for _, featureID := range featureIDs {
		feature := source.Features[featureID]
		addFeatureScales(&feature, source.Levels)
		class.FeatureDefinitions = append(class.FeatureDefinitions, feature)
	}

	class.Progression = &Progression{Subclasses: source.Subclasses}
	subclassPositions := make(map[string]int, len(class.Progression.Subclasses))
	for i, subclass := range class.Progression.Subclasses {
		subclassPositions[subclass.Slug] = i
	}
	for _, row := range source.Levels {
		level, err := row.Resolve(source.Features)
		if err != nil {
			s.logger.Error("invalid class progression", "id", id, "error", err)
			return nil, shared.NewInternalError(err)
		}
		if row.SubclassID == "" {
			class.Progression.Levels = append(class.Progression.Levels, level)
		} else {
			position, found := subclassPositions[row.SubclassID]
			if !found {
				err := fmt.Errorf("level %d references missing subclass %q", row.Number, row.SubclassID)
				s.logger.Error("invalid class progression", "id", id, "error", err)
				return nil, shared.NewInternalError(err)
			}
			subclass := &class.Progression.Subclasses[position]
			subclass.Levels = append(subclass.Levels, level)
		}
		class.Events = append(class.Events, ClassEvent{
			Type: ClassLevelEvent, Level: row.Number, SubclassSlug: row.SubclassID,
			Grants: ClassEventGrants{
				SavingThrows: []string{}, Proficiencies: []Reference{}, SkillProficiencies: []string{},
				Equipment: []StartingItem{}, FeatureIDs: append([]string{}, row.FeatureIDs...),
			}, Choices: []ClassEventChoice{},
		})
	}
	return class, nil
}

func addFeatureScales(feature *Feature, levels []LevelReferences) {
	var recovery []ResourceRecovery
	switch feature.ID {
	case "rage":
		recovery = []ResourceRecovery{{Rest: "long_rest", Amount: "all"}}
	case "barbarian-rage":
		recovery = []ResourceRecovery{{Rest: "short_rest", Amount: "one"}, {Rest: "long_rest", Amount: "all"}}
	default:
		return
	}
	feature.Resource = &FeatureResource{Name: "rage", Recovery: recovery}
	feature.Scales = make([]FeatureScale, 0)
	for _, level := range levels {
		if level.SubclassID != "" {
			continue
		}
		if level.RageCount == nil && level.RageDamageBonus == nil {
			continue
		}
		scale := FeatureScale{ClassLevel: level.Number}
		if level.RageCount != nil {
			uses := *level.RageCount
			if uses == 9999 {
				scale.Unlimited = true
			} else {
				scale.MaximumUses = &uses
			}
		}
		if level.RageDamageBonus != nil {
			damage := *level.RageDamageBonus
			scale.DamageBonus = &damage
		}
		feature.Scales = append(feature.Scales, scale)
	}
}

func startingClassEvent(class *Class) ClassEvent {
	grants := ClassEventGrants{
		SavingThrows:       referenceIDs(class.SavingThrows),
		Proficiencies:      startingProficiencies(class.Proficiencies),
		SkillProficiencies: skillProficiencyIDs(class.Proficiencies),
		Equipment:          append([]StartingItem{}, valueOrEmpty(class.StartingEquipment)...),
		FeatureIDs:         []string{},
	}
	choices := startingProficiencyChoices(class.ProficiencyChoices)
	if class.StartingEquipmentOptions != nil {
		for i := range *class.StartingEquipmentOptions {
			choice := (*class.StartingEquipmentOptions)[i]
			choices = append(choices, ClassEventChoice{
				Pool: "starting_equipment", Count: choice.Choose, Source: &choice,
			})
		}
	}
	return ClassEvent{
		Type: StartingClassEvent, Grants: grants, Choices: choices,
	}
}

func multiclassEntryEvent(multiclassing *MultiClassing) ClassEvent {
	prerequisites := make([]MultiClassPrerequisite, 0)
	if multiclassing.Prerequisites != nil {
		prerequisites = append(prerequisites, (*multiclassing.Prerequisites)...)
	}
	skillIDs := skillProficiencyIDs(multiclassing.Proficiencies)
	return ClassEvent{
		Type: MulticlassEntryEvent,
		Grants: ClassEventGrants{
			SavingThrows:       []string{},
			Proficiencies:      startingProficiencies(multiclassing.Proficiencies),
			SkillProficiencies: skillIDs,
			Equipment:          []StartingItem{},
			FeatureIDs:         []string{},
		},
		Choices: startingProficiencyChoices(multiclassing.ProficiencyChoices),
		Eligibility: &ClassEligibility{
			Prerequisites: prerequisites, PrerequisiteOptions: multiclassing.PrerequisiteOptions,
		},
	}
}

func referenceIDs(references *[]Reference) []string {
	ids := make([]string, 0)
	if references != nil {
		for _, reference := range *references {
			ids = append(ids, reference.Slug)
		}
	}
	return ids
}

func startingProficiencies(references *[]Reference) []Reference {
	proficiencies := make([]Reference, 0)
	if references != nil {
		for _, reference := range *references {
			if strings.HasPrefix(reference.Slug, "skill-") || strings.HasPrefix(reference.Slug, "saving-throw-") {
				continue
			}
			proficiencies = append(proficiencies, reference)
		}
	}
	return proficiencies
}

func startingProficiencyChoices(source *[]Choice) []ClassEventChoice {
	choices := make([]ClassEventChoice, 0)
	if source == nil {
		return choices
	}
	for _, choice := range *source {
		eligibleIDs := make([]string, 0)
		allSkills := len(optionValues(choice.From.Options)) > 0
		for _, option := range optionValues(choice.From.Options) {
			if option.Item == nil {
				allSkills = false
				break
			}
			id := option.Item.Slug
			if strings.HasPrefix(id, "skill-") {
				id = strings.TrimPrefix(id, "skill-")
			} else {
				allSkills = false
				break
			}
			eligibleIDs = append(eligibleIDs, id)
		}
		pool := "proficiencies"
		if allSkills && len(eligibleIDs) > 0 {
			pool = "skill_proficiencies"
			choices = append(choices, ClassEventChoice{Pool: pool, Count: choice.Choose, EligibleIDs: eligibleIDs})
			continue
		}
		choices = append(choices, ClassEventChoice{Pool: pool, Count: choice.Choose, EligibleIDs: []string{}, Source: choicePointer(choice)})
	}
	return choices
}

func choicePointer(choice Choice) *Choice {
	return &choice
}

func optionValues(options *[]Option) []Option {
	if options == nil {
		return nil
	}
	return *options
}

func valueOrEmpty[T any](items *[]T) []T {
	if items == nil {
		return []T{}
	}
	return *items
}

func skillProficiencyIDs(proficiencies *[]Reference) []string {
	skillIDs := make([]string, 0)
	if proficiencies != nil {
		for _, entry := range *proficiencies {
			if id, found := skillID(entry); found {
				skillIDs = append(skillIDs, id)
			}
		}
	}
	return skillIDs
}

func skillID(reference Reference) (string, bool) {
	if !strings.HasPrefix(reference.Slug, "skill-") {
		return "", false
	}
	return strings.TrimPrefix(reference.Slug, "skill-"), true
}
