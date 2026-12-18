package inbound

import "github.com/prodzombie/quintaedizione.api/internal/classes"

type classListResponse struct {
	Items      []classListItemResponse `json:"items"`
	NextCursor string                  `json:"next_cursor,omitempty"`
}

type classListItemResponse struct {
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	HitDie int    `json:"hit_die"`
	classes.ClassFields
}

type ListSubclassesResponse struct {
	NextCursor string                   `json:"next_cursor,omitempty"`
	Subclasses []subclassDetailResponse `json:"subclasses"`
}

type classDetailResponse struct {
	Slug           string                   `json:"slug"`
	Name           string                   `json:"name"`
	HitDie         int                      `json:"hit_die"`
	PrimaryAbility *classes.PrimaryAbility  `json:"primary_ability,omitempty"`
	Spellcasting   *classSpellcasting       `json:"spellcasting,omitempty"`
	Progression    classProgressionResponse `json:"progression"`
}

type classSpellcasting struct {
	*classes.Spellcasting
	Spells string `json:"spells,omitempty"`
}

type classEventResponse struct {
	ProficiencyBonus int                        `json:"proficiency_bonus,omitempty"`
	Spellcasting     *classes.LevelSpellcasting `json:"spellcasting,omitempty"`
	Type             string                     `json:"type"`
	Level            int                        `json:"level,omitempty"`
	SubclassSlug     string                     `json:"subclass_slug,omitempty"`
	Grants           classes.ClassEventGrants   `json:"grants"`
	Choices          []classes.ClassEventChoice `json:"choices"`
	Eligibility      *classes.ClassEligibility  `json:"eligibility,omitempty"`
}

type classProgressionResponse struct {
	References *[]classes.Reference     `json:"subclass_references,omitempty"`
	Features   []classFeatureResponse   `json:"features"`
	Events     []classEventResponse     `json:"events"`
	Subclasses []subclassDetailResponse `json:"subclasses"`
}

type classFeatureResponse struct {
	Slug        string                   `json:"slug"`
	Name        string                   `json:"name"`
	Description []string                 `json:"description"`
	Resource    *classes.FeatureResource `json:"resource,omitempty"`
	Scales      []classes.FeatureScale   `json:"scales,omitempty"`
}

type subclassDetailResponse struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	classes.SubclassFields
}

func classDetail(class classes.Class) classDetailResponse {
	response := classDetailResponse{Slug: class.Slug, Name: class.Name, HitDie: class.HitDie, PrimaryAbility: class.PrimaryAbility}
	if class.Spellcasting != nil || class.Spells != "" {
		response.Spellcasting = &classSpellcasting{Spellcasting: class.Spellcasting, Spells: class.Spells}
	}
	response.Progression.References = class.Subclasses
	response.Progression.Subclasses = []subclassDetailResponse{}
	response.Progression.Features = make([]classFeatureResponse, 0, len(class.FeatureDefinitions))
	for _, feature := range class.FeatureDefinitions {
		response.Progression.Features = append(response.Progression.Features, classFeatureResponse{
			Slug: feature.ID, Name: feature.Name, Description: feature.Description,
			Resource: feature.Resource, Scales: feature.Scales,
		})
	}
	response.Progression.Events = make([]classEventResponse, 0, len(class.Events))
	for _, event := range class.Events {
		choices := make([]classes.ClassEventChoice, 0, len(event.Choices))
		for _, choice := range event.Choices {
			choice.EligibleIDs = append([]string{}, choice.EligibleIDs...)
			choices = append(choices, choice)
		}
		response.Progression.Events = append(response.Progression.Events, classEventResponse{
			Type: event.Type, Level: event.Level, SubclassSlug: event.SubclassSlug,
			ProficiencyBonus: event.ProficiencyBonus, Spellcasting: event.Spellcasting,
			Grants: eventGrants(event.Grants), Choices: choices, Eligibility: event.Eligibility,
		})
	}
	if class.Progression != nil {

		for _, subclass := range class.Progression.Subclasses {
			subclass.SubclassFields.Features = nil
			entry := subclassResponse(subclass)
			response.Progression.Subclasses = append(response.Progression.Subclasses, entry)
		}
	}
	return response
}

func eventGrants(grants classes.ClassEventGrants) classes.ClassEventGrants {
	return classes.ClassEventGrants{
		SavingThrows:       append([]classes.Reference{}, grants.SavingThrows...),
		Proficiencies:      append([]classes.Reference{}, grants.Proficiencies...),
		SkillProficiencies: append([]string{}, grants.SkillProficiencies...),
		Equipment:          append([]classes.StartingItem{}, grants.Equipment...),
		FeatureIDs:         append([]string{}, grants.FeatureIDs...),
	}
}

func subclassResponse(subclass classes.Subclass) subclassDetailResponse {
	return subclassDetailResponse{Slug: subclass.Slug, Name: subclass.Name, SubclassFields: subclass.SubclassFields}
}

type subclassLevelResponse struct {
	Level    int                    `json:"level"`
	Features []classFeatureResponse `json:"features"`
}

type subclassWithLevelsResponse struct {
	Slug           string                     `json:"slug"`
	Name           string                     `json:"name"`
	Class          classes.Reference          `json:"class"`
	Flavor         string                     `json:"flavor,omitempty"`
	Summary        string                     `json:"summary,omitempty"`
	Description    []string                   `json:"description,omitempty"`
	Spells         *[]classes.SubclassSpell   `json:"spells,omitempty"`
	SubclassLevels string                     `json:"subclass_levels,omitempty"`
	Features       *[]classes.SubclassFeature `json:"features,omitempty"`
	Progression    subclassProgression        `json:"progression"`
}

type subclassProgression struct {
	Levels []subclassLevelResponse `json:"levels"`
}

func subclassDetail(subclass classes.Subclass) subclassWithLevelsResponse {
	response := subclassWithLevelsResponse{
		Slug: subclass.Slug, Name: subclass.Name, Class: subclass.Class, Flavor: subclass.Flavor,
		Summary: subclass.Summary, Spells: subclass.Spells, Features: subclass.Features, SubclassLevels: subclass.SubclassLevels,
		Progression: subclassProgression{Levels: make([]subclassLevelResponse, 0, len(subclass.Levels))},
	}
	if subclass.Desc != nil {
		response.Description = append(response.Description, (*subclass.Desc)...)
	}
	if subclass.Description != "" {
		response.Description = append(response.Description, subclass.Description)
	}
	for _, level := range subclass.Levels {
		row := subclassLevelResponse{Level: level.Number, Features: make([]classFeatureResponse, 0, len(level.Features))}
		for _, feature := range level.Features {
			row.Features = append(row.Features, classFeatureResponse{Slug: feature.ID, Name: feature.Name, Description: feature.Description})
		}
		response.Progression.Levels = append(response.Progression.Levels, row)
	}
	return response
}
