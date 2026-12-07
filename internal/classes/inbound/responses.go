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
	Page          int                      `json:"page"`
	NumberOfItems int                      `json:"number_of_items"`
	Subclasses    []subclassDetailResponse `json:"subclasses"`
}

type classDetailResponse struct {
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	HitDie int    `json:"hit_die"`
	classes.ClassFields
	Progression *classProgressionResponse `json:"progression,omitempty"`
	Features    []classFeatureResponse    `json:"features"`
	Events      []classEventResponse      `json:"events"`
}

type classEventResponse struct {
	Type         string                     `json:"type"`
	Level        int                        `json:"level,omitempty"`
	SubclassSlug string                     `json:"subclass_slug,omitempty"`
	Grants       classes.ClassEventGrants   `json:"grants"`
	Choices      []classes.ClassEventChoice `json:"choices"`
	Eligibility  *classes.ClassEligibility  `json:"eligibility,omitempty"`
}

type classProgressionResponse struct {
	Subclasses []subclassDetailResponse `json:"subclasses"`
}

type classFeatureResponse struct {
	Slug        string                   `json:"slug"`
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	Resource    *classes.FeatureResource `json:"resource,omitempty"`
	Scales      []classes.FeatureScale   `json:"scales,omitempty"`
}

type subclassDetailResponse struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	classes.SubclassFields
}

func classResponse(class classes.Class) classDetailResponse {
	return classDetailResponse{
		Slug: class.Slug, Name: class.Name, HitDie: class.HitDie,
		ClassFields: class.ClassFields,
	}
}

func classDetail(class classes.Class) classDetailResponse {
	response := classResponse(class)
	response.SavingThrows = nil
	response.Proficiencies = nil
	response.ProficiencyChoices = nil
	response.StartingEquipment = nil
	response.StartingEquipmentOptions = nil
	response.MultiClassing = nil
	response.Features = make([]classFeatureResponse, 0, len(class.FeatureDefinitions))
	for _, feature := range class.FeatureDefinitions {
		response.Features = append(response.Features, classFeatureResponse{
			Slug: feature.ID, Name: feature.Name, Description: feature.Description,
			Resource: feature.Resource, Scales: feature.Scales,
		})
	}
	response.Events = make([]classEventResponse, 0, len(class.Events))
	for _, event := range class.Events {
		choices := make([]classes.ClassEventChoice, 0, len(event.Choices))
		for _, choice := range event.Choices {
			choice.EligibleIDs = append([]string{}, choice.EligibleIDs...)
			choices = append(choices, choice)
		}
		response.Events = append(response.Events, classEventResponse{
			Type: event.Type, Level: event.Level, SubclassSlug: event.SubclassSlug,
			Grants: eventGrants(event.Grants), Choices: choices, Eligibility: event.Eligibility,
		})
	}
	if class.Progression != nil {
		progression := &classProgressionResponse{
			Subclasses: make([]subclassDetailResponse, 0, len(class.Progression.Subclasses)),
		}
		for _, subclass := range class.Progression.Subclasses {
			subclass.SubclassFields.Features = nil
			entry := subclassResponse(subclass)
			progression.Subclasses = append(progression.Subclasses, entry)
		}
		response.Progression = progression
	}
	return response
}

func eventGrants(grants classes.ClassEventGrants) classes.ClassEventGrants {
	return classes.ClassEventGrants{
		SavingThrows:       append([]string{}, grants.SavingThrows...),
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
	subclassDetailResponse
	Levels []subclassLevelResponse `json:"levels"`
}

func subclassDetail(subclass classes.Subclass) subclassWithLevelsResponse {
	response := subclassWithLevelsResponse{
		subclassDetailResponse: subclassResponse(subclass),
		Levels:                 make([]subclassLevelResponse, 0, len(subclass.Levels)),
	}
	for _, level := range subclass.Levels {
		row := subclassLevelResponse{Level: level.Number, Features: make([]classFeatureResponse, 0, len(level.Features))}
		for _, feature := range level.Features {
			row.Features = append(row.Features, classFeatureResponse{Slug: feature.ID, Name: feature.Name, Description: feature.Description})
		}
		response.Levels = append(response.Levels, row)
	}
	return response
}
