// Package i18n holds localized interface text, independent of navigation and scoring.
package i18n

import "fmt"

// Catalog is a value for one interface language. Its zero value uses English.
type Catalog struct {
	french bool
}

// New selects a catalog from a validated preference or the English default.
func New(language string) Catalog {
	return Catalog{french: language == "fr"}
}

type ActionText struct {
	Title       string
	Description string
}

type HomeText struct {
	StartTraining ActionText
	Browse        ActionText
	Shortcuts     ActionText
	Progress      ActionText
	Preferences   ActionText
	Quit          ActionText
}

func (c Catalog) Home() HomeText {
	if c.french {
		return HomeText{
			StartTraining: ActionText{"Commencer", "Démarrer un chapitre intégré sans configuration."},
			Browse:        ActionText{"Parcourir les chapitres", "Choisir un chapitre et consulter ses exercices."},
			Shortcuts:     ActionText{"Raccourcis clavier", "Pratiquer les raccourcis avec la capture réelle des touches."},
			Progress:      ActionText{"Ma progression", "Consulter la progression enregistrée sur cet appareil."},
			Preferences:   ActionText{"Préférences", "Choisir les modules CLI, la difficulté par défaut et la langue."},
			Quit:          ActionText{"Quitter", "Fermer cli-drill."},
		}
	}
	return HomeText{
		StartTraining: ActionText{"Start training", "Begin a built-in chapter. No setup required."},
		Browse:        ActionText{"Browse chapters", "Choose a chapter and inspect its exercises."},
		Shortcuts:     ActionText{"Keyboard shortcuts", "Practise keyboard shortcuts with real key capture."},
		Progress:      ActionText{"My progress", "Review local training progress."},
		Preferences:   ActionText{"Preferences", "Choose CLI modules, a default difficulty and a language."},
		Quit:          ActionText{"Quit", "Close cli-drill."},
	}
}

func (c Catalog) CorrectAnswer() string {
	return "Correct."
}

func (c Catalog) ChaptersTitle() string {
	if c.french {
		return "Chapitres"
	}
	return "Chapters"
}

func (c Catalog) IncorrectAnswer() string {
	if c.french {
		return "Réponse incorrecte."
	}
	return "Incorrect answer."
}

func (c Catalog) ExpectedAnswerLabel() string {
	if c.french {
		return "Réponse attendue :"
	}
	return "Expected answer:"
}

func (c Catalog) EligibleExercises(eligible, total int, chapterID string) string {
	if c.french {
		return fmt.Sprintf("Exercices éligibles : %d/%d · %s", eligible, total, chapterID)
	}
	return fmt.Sprintf("Eligible exercises: %d/%d · %s", eligible, total, chapterID)
}

func (c Catalog) NoEligibleShortcuts(difficulty string) string {
	if c.french {
		return fmt.Sprintf("Aucun raccourci éligible au niveau %s.\nVérifie les modules CLI activés ou choisis un autre niveau en parcourant les chapitres.", difficulty)
	}
	return fmt.Sprintf("No eligible keyboard shortcuts at %s difficulty.\nCheck enabled CLI modules or choose another level via Browse chapters.", difficulty)
}

func (c Catalog) CaptureUnavailable() string {
	if c.french {
		return "La capture des raccourcis nécessite un terminal en entrée et en sortie. Choisis un chapitre textuel pour continuer."
	}
	return "Keyboard capture requires a terminal for input and output. Choose a text chapter to continue."
}
