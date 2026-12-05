package chapter

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/benabot/cli-drill/internal/exercise"
	"gopkg.in/yaml.v3"
)

type twoLanguages[T any] struct {
	EN T `yaml:"en"`
	FR T `yaml:"fr"`
}

type chapterText struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

type itemText struct {
	Prompt      string            `yaml:"prompt"`
	Explanation string            `yaml:"explanation"`
	Choices     map[string]string `yaml:"choices"`
	Answer      *exercise.Answer  `yaml:"answer"`
}

type bilingualChapter struct {
	ID            string                    `yaml:"id"`
	Family        Family                    `yaml:"family"`
	LearningOrder LearningOrder             `yaml:"learning_order"`
	Text          twoLanguages[chapterText] `yaml:"text"`
	Items         []bilingualItem           `yaml:"items"`
}

type bilingualItem struct {
	ID           string                 `yaml:"id"`
	Type         string                 `yaml:"type"`
	ExerciseType exercise.Type          `yaml:"exercise_type"`
	Difficulty   Difficulty             `yaml:"difficulty"`
	Tools        []string               `yaml:"tools"`
	Choices      []string               `yaml:"choices"`
	Text         twoLanguages[itemText] `yaml:"text"`
	Answer       struct {
		exercise.Answer `yaml:",inline"`
		Scope           string `yaml:"scope"`
		ChoiceID        string `yaml:"choice_id"`
	} `yaml:"answer"`
}

func loadBilingual(data []byte) (Chapter, error) {
	var source bilingualChapter
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&source); err != nil {
		return Chapter{}, err
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		return Chapter{}, fmt.Errorf("chapter %s: expected one YAML document", source.ID)
	}
	if len(source.Items) == 0 {
		return Chapter{}, fmt.Errorf("chapter %s: at least one exercise is required", source.ID)
	}
	var views twoLanguages[Chapter]
	for _, language := range []struct {
		name string
		text chapterText
		view *Chapter
	}{{"en", source.Text.EN, &views.EN}, {"fr", source.Text.FR, &views.FR}} {
		if blank(language.text.Title) || blank(language.text.Description) {
			return Chapter{}, fmt.Errorf("chapter %s (%s): title and description are required", source.ID, language.name)
		}
		c := Chapter{ID: source.ID, Family: source.Family, LearningOrder: source.LearningOrder,
			Title: language.text.Title, Description: language.text.Description}
		for _, raw := range source.Items {
			text := raw.Text.EN
			if language.name == "fr" {
				text = raw.Text.FR
			}
			item, err := raw.project(text)
			if err != nil {
				return Chapter{}, fmt.Errorf("chapter %s item %s (%s): %w", source.ID, raw.ID, language.name, err)
			}
			c.Items = append(c.Items, item)
		}
		if err := c.Validate(); err != nil {
			return Chapter{}, fmt.Errorf("%s: %w", language.name, err)
		}
		*language.view = c
	}
	c := views.FR
	c.localized = &views
	return c, nil
}

func (raw bilingualItem) project(text itemText) (Item, error) {
	item := Item{ID: raw.ID, Type: raw.Type, ExerciseType: raw.ExerciseType, Difficulty: raw.Difficulty,
		Tools: raw.Tools, Prompt: text.Prompt, Explanation: text.Explanation}
	if blank(text.Prompt) || blank(text.Explanation) {
		return Item{}, fmt.Errorf("prompt and explanation are required")
	}
	if raw.ExerciseType == exercise.TypeMultipleChoice {
		if err := raw.projectChoices(&item, text); err != nil {
			return Item{}, err
		}
	} else {
		if len(raw.Choices) != 0 || len(text.Choices) != 0 || raw.Answer.ChoiceID != "" {
			return Item{}, fmt.Errorf("choices require a multiple-choice exercise")
		}
		switch raw.Answer.Scope {
		case "shared":
			if text.Answer != nil {
				return Item{}, fmt.Errorf("shared answers cannot be localized")
			}
			item.Answer = raw.Answer.Answer
		case "localized":
			if text.Answer == nil || raw.Answer.Primary != "" ||
				raw.ExerciseType == exercise.TypeSimpleShellSim || raw.ExerciseType == exercise.TypeKeySequence || raw.Type == "shortcut" {
				return Item{}, fmt.Errorf("localized answer must be supplied in the language block and cannot replace a command or shortcut")
			}
			item.Answer = *text.Answer
			item.Answer.Accepted = append(slices.Clone(item.Answer.Accepted), raw.Answer.Accepted...)
		default:
			return Item{}, fmt.Errorf("answer scope must be shared or localized")
		}
	}
	if blank(item.Answer.Primary) || slices.ContainsFunc(item.Answer.Accepted, blank) {
		return Item{}, fmt.Errorf("answer and accepted variants must be non-empty")
	}
	return item, nil
}

func (raw bilingualItem) projectChoices(item *Item, text itemText) error {
	if raw.Answer.Scope != "" || raw.Answer.Primary != "" || blank(raw.Answer.ChoiceID) ||
		len(raw.Choices) < 2 || len(raw.Choices) != len(text.Choices) {
		return fmt.Errorf("multiple-choice exercise requires a choice_id and one label per choice")
	}
	item.choiceIDs, item.correctChoiceID = raw.Choices, raw.Answer.ChoiceID
	item.Answer.Accepted = slices.Clone(raw.Answer.Accepted)
	if text.Answer != nil {
		if text.Answer.Primary != "" {
			return fmt.Errorf("the QCM primary answer comes from its choice_id")
		}
		item.Answer.Accepted = append(item.Answer.Accepted, text.Answer.Accepted...)
	}
	seen := make(map[string]bool)
	for _, id := range raw.Choices {
		label := text.Choices[id]
		if blank(id) || seen[id] || blank(label) {
			return fmt.Errorf("invalid, duplicate or untranslated choice %q", id)
		}
		seen[id] = true
		item.Choices = append(item.Choices, label)
		if id == item.correctChoiceID {
			item.Answer.Primary = label
		}
	}
	if !seen[item.correctChoiceID] {
		return fmt.Errorf("unknown correct choice %q", item.correctChoiceID)
	}
	for i, label := range item.Choices {
		if item.MatchChoice(i) != item.MatchAnswer(label) {
			return fmt.Errorf("label for choice %q conflicts with the correct answer", raw.Choices[i])
		}
		for _, other := range item.Choices[:i] {
			probe := *item
			probe.Answer = exercise.Answer{Primary: other}
			if probe.MatchAnswer(label) {
				return fmt.Errorf("ambiguous choice labels %q and %q", other, label)
			}
		}
	}
	return nil
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// InLanguage returns the validated projection for the requested application language.
// Legacy fixtures retain their original unlocalized view.
func InLanguage(chapters []Chapter, language string) []Chapter {
	result := slices.Clone(chapters)
	for i, c := range result {
		if c.localized == nil {
			continue
		}
		result[i] = c.localized.EN
		if language == "fr" {
			result[i] = c.localized.FR
		}
		result[i].localized = c.localized
	}
	return result
}

// ChoiceIDs returns the canonical identifiers in display order.
func (item Item) ChoiceIDs() []string { return slices.Clone(item.choiceIDs) }

func (item Item) MatchChoice(index int) bool {
	if index < 0 || index >= len(item.Choices) {
		return false
	}
	if len(item.choiceIDs) != 0 {
		return item.choiceIDs[index] == item.correctChoiceID
	}
	return item.MatchAnswer(item.Choices[index])
}
