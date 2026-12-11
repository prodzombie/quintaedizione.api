//go:build e2e

package e2e_test

import (
	"encoding/json"
	"slices"
	"testing"
)

type catalogEventChoice struct {
	Pool  string `json:"pool"`
	Count int    `json:"count"`
}

type catalogEvent struct {
	Type   string `json:"type"`
	Grants struct {
		SavingThrows []struct{ Slug string } `json:"saving_throws"`
	} `json:"grants"`
	Choices     []catalogEventChoice `json:"choices"`
	Eligibility *struct {
		Prerequisites []struct {
			AbilityScore struct {
				Slug string `json:"slug"`
			} `json:"ability_score"`
			MinimumScore int `json:"minimum_score"`
		} `json:"prerequisites"`
		PrerequisiteOptions *struct {
			Choose int `json:"choose"`
			From   struct {
				Options []struct {
					AbilityScore struct {
						Slug string `json:"slug"`
					} `json:"ability_score"`
					MinimumScore int `json:"minimum_score"`
				} `json:"options"`
			} `json:"from"`
		} `json:"prerequisite_options"`
	} `json:"eligibility"`
}

func assertSelectedClassEventGrants(t *testing.T, body []byte, edition, class string) {
	t.Helper()
	if !slices.Contains([]string{"bard", "cleric", "druid", "fighter"}, class) {
		return
	}
	var detail struct {
		Progression struct {
			Events []catalogEvent `json:"events"`
		} `json:"progression"`
	}
	if err := json.Unmarshal(body, &detail); err != nil {
		t.Fatalf("decode class events: %v", err)
	}
	var starting, multiclass *catalogEvent
	for i := range detail.Progression.Events {
		event := &detail.Progression.Events[i]
		switch event.Type {
		case "starting_class":
			starting = event
		case "multiclass_entry":
			multiclass = event
		}
	}
	if starting == nil || multiclass == nil {
		t.Fatalf("missing starting_class or multiclass_entry event for %s", class)
	}

	type expected struct {
		saves               []string
		choicePool          string
		choiceCount         int
		ability             string
		abilityAlternatives []string
	}
	expectedByClass := map[string]expected{
		"bard":    {[]string{"dex", "cha"}, "skill_proficiencies", 3, "cha", nil},
		"cleric":  {[]string{"wis", "cha"}, "skill_proficiencies", 2, "wis", nil},
		"druid":   {[]string{"int", "wis"}, "skill_proficiencies", 2, "wis", nil},
		"fighter": {[]string{"str", "con"}, "skill_proficiencies", 2, "", []string{"str", "dex"}},
	}
	want := expectedByClass[class]
	var saves []string
	for _, ability := range starting.Grants.SavingThrows {
		saves = append(saves, ability.Slug)
	}
	if !slices.Equal(saves, want.saves) {
		t.Errorf("starting_class saving throws = %v, want %v", starting.Grants.SavingThrows, want.saves)
	}
	if !hasEventChoice(starting.Choices, want.choicePool, want.choiceCount) {
		t.Errorf("starting_class choices = %+v, want %s count %d", starting.Choices, want.choicePool, want.choiceCount)
	}
	if multiclass.Eligibility == nil {
		t.Fatalf("%s has no multiclass eligibility object", class)
	}
	if len(want.abilityAlternatives) > 0 {
		options := multiclass.Eligibility.PrerequisiteOptions
		if options == nil {
			t.Fatalf("%s multiclass eligibility has no prerequisite options", class)
		}
		if options.Choose != 1 {
			t.Errorf("%s prerequisite choice count = %d, want 1", class, options.Choose)
		}
		var got []string
		for _, option := range options.From.Options {
			if option.MinimumScore == 13 {
				got = append(got, option.AbilityScore.Slug)
			}
		}
		if !slices.Equal(got, want.abilityAlternatives) {
			t.Errorf("%s multiclass ability alternatives = %v, want %v", class, got, want.abilityAlternatives)
		}
	}
	if want.ability == "" {
		if len(multiclass.Eligibility.Prerequisites) != 0 {
			t.Errorf("%s multiclass prerequisites = %+v, want none (edition %s)", class, multiclass.Eligibility.Prerequisites, edition)
		}
		return
	}
	for _, prerequisite := range multiclass.Eligibility.Prerequisites {
		if prerequisite.AbilityScore.Slug == want.ability && prerequisite.MinimumScore == 13 {
			return
		}
	}
	t.Errorf("%s multiclass prerequisites = %+v, want %s 13", class, multiclass.Eligibility.Prerequisites, want.ability)
}

func hasEventChoice(choices []catalogEventChoice, pool string, count int) bool {
	for _, choice := range choices {
		if choice.Pool == pool && choice.Count == count {
			return true
		}
	}
	return false
}
