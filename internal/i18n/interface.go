package i18n

import (
	"fmt"
	"strings"
)

// InterfaceText contains application chrome; chapter text still comes from the corpus.
type InterfaceText struct {
	Actions, Tagline, FilterPrompt, NoChapters, NoMatches                    string
	NoChapter, NoExercise, Session, Progress, CurrentProgress, GlobalHistory string
	Question, Choices, Answer, Explanation, Chapter, Training                string
	OtherLevels, NoEligible, AllAcquired, CaptureMode, ModulesHelp           string
	BasedOnFilters, HistoryRetained, ToReview, YourAnswer, EmptyAnswer       string
	Help, HelpBody, DetailFooter, Continue, Review, Finish                   string
	PasteWithTerminal, PasteUnavailable, PasteControls                       string
}

func (c Catalog) UI() InterfaceText {
	if c.french {
		return InterfaceText{
			PasteWithTerminal: "Colle avec le raccourci de ton terminal.",
			PasteUnavailable:  "Collage indisponible ici.",
			PasteControls:     "Collage refusé : caractères de contrôle.",
			Actions:           "Actions", Tagline: "Apprendre le terminal par la pratique.", FilterPrompt: "Filtre : ", NoChapters: "Aucun chapitre disponible.", NoMatches: "Aucun chapitre correspondant.",
			NoChapter: "Aucun chapitre sélectionné.", NoExercise: "Aucun exercice disponible.", Session: "Ma séance", Progress: "Ma progression", CurrentProgress: "Progression actuelle", GlobalHistory: "Historique global",
			Question: "Question", Choices: "Choix", Answer: "Réponse", Explanation: "Explication", Chapter: "Chapitre", Training: "Entraînement",
			OtherLevels: "Autres niveaux", NoEligible: "Aucun exercice éligible à ce niveau.", AllAcquired: "Tous les exercices de ce filtre sont acquis. Choisis Réviser avec m, ou le parcours intégral avec a.", CaptureMode: "Capture réelle des raccourcis dans un mode dédié.",
			ModulesHelp:    "Depuis l’accueil, ouvre Préférences (p), active les modules avec Entrée puis enregistre avec s.",
			BasedOnFilters: "Selon le niveau et les modules activés", HistoryRetained: "Les acquis restent dans l’historique après désactivation d’un module.", ToReview: "À revoir", YourAnswer: "Ta réponse : ", EmptyAnswer: "(vide)",
			Help: "Aide", HelpBody: "enter sélectionner/démarrer\nj/k ou flèches naviguer dans les listes\n/ chercher ou coller dans le filtre\nPgUp/PgDn lire les contenus longs\nesc retour\ng accueil\nq quitter",
			DetailFooter: "d Niveau · m Mode · a Format", Continue: "c Continuer", Review: "r Revoir mes erreurs", Finish: "q Terminer",
		}
	}
	return InterfaceText{
		PasteWithTerminal: "Paste with your terminal shortcut.",
		PasteUnavailable:  "Paste is unavailable here.",
		PasteControls:     "Paste rejected: control characters.",
		Actions:           "Actions", Tagline: "Learn the terminal by doing.", FilterPrompt: "Filter: ", NoChapters: "No chapters available.", NoMatches: "No matching chapters.",
		NoChapter: "No chapter selected.", NoExercise: "No exercise available.", Session: "My session", Progress: "My progress", CurrentProgress: "Current progress", GlobalHistory: "Overall history",
		Question: "Question", Choices: "Choices", Answer: "Answer", Explanation: "Explanation", Chapter: "Chapter", Training: "Training",
		OtherLevels: "Other levels", NoEligible: "No eligible exercises at this difficulty.", AllAcquired: "All exercises in this filter are acquired. Choose Review with m, or the full chapter with a.", CaptureMode: "Live shortcut capture in a dedicated mode.",
		ModulesHelp:    "From the home screen, open Preferences (p), enable modules with Enter, then save with s.",
		BasedOnFilters: "Based on difficulty and enabled modules", HistoryRetained: "Acquired exercises remain in history after disabling a module.", ToReview: "To review", YourAnswer: "Your answer: ", EmptyAnswer: "(empty)",
		Help: "Help", HelpBody: "enter select/start\nj/k or arrows move in lists\n/ search or paste in chapter filter\nPgUp/PgDn read long content\nesc back\ng home\nq quit",
		DetailFooter: "d Difficulty · m Mode · a Format", Continue: "c Continue", Review: "r Review mistakes", Finish: "q Finish",
	}
}

type PreferencesText struct {
	Details, NoChanges, Unsaved, LoadFailed, SaveFailed, ReadOnlyFooter, Removed string
}

func (c Catalog) Preferences() PreferencesText {
	if c.french {
		return PreferencesText{
			Details: "Pour les séances futures. Les modules ne nécessitent aucune installation.", NoChanges: "Aucune modification en attente.", Unsaved: "Modifications non enregistrées. Esc annule.", LoadFailed: "Préférences indisponibles ; valeurs par défaut affichées.", SaveFailed: "Modifications non enregistrées. Enregistrement impossible : ", ReadOnlyFooter: "↑/↓ j/k · esc retour", Removed: "retiré du corpus (choix conservé)",
		}
	}
	return PreferencesText{Details: "For future sessions. Modules need no installation.", NoChanges: "No unsaved changes.", Unsaved: "Unsaved changes. Esc discards.", LoadFailed: "Preferences unavailable; showing defaults.", SaveFailed: "Unsaved changes. Could not save: ", ReadOnlyFooter: "↑/↓ j/k · esc back", Removed: "removed from corpus (choice kept)"}
}

// Language reports the effective language, never the presence of a stored choice.
func (c Catalog) Language() string {
	if c.french {
		return "fr"
	}
	return "en"
}
func (c Catalog) LanguageChoice(saved string) string {
	name := "English"
	if saved == "fr" {
		name = "Français"
	}
	return c.CLI().Language + ": " + name
}
func (c Catalog) LevelLabel(level string) string {
	if c.french {
		switch level {
		case "beginner":
			return "Débutant"
		case "intermediate":
			return "Intermédiaire"
		case "advanced":
			return "Avancé"
		}
	}
	switch level {
	case "beginner":
		return "Beginner"
	case "intermediate":
		return "Intermediate"
	case "advanced":
		return "Advanced"
	}
	return level
}
func (c Catalog) DifficultyLine(level string, change bool) string {
	if c.french {
		if change {
			return "Niveau : " + c.LevelLabel(level) + " · d Changer"
		}
		return "Niveau : " + c.LevelLabel(level)
	}
	if change {
		return "Difficulty: " + c.LevelLabel(level) + " · d Change"
	}
	return "Difficulty: " + c.LevelLabel(level)
}
func (c Catalog) SessionMode(review, guided bool) string {
	if c.french {
		if review {
			return "Mode : Réviser (ordre aléatoire) · m Changer"
		}
		if guided {
			return "Mode : Apprendre (ordre du chapitre) · m Changer"
		}
		return "Mode : Apprendre (ordre aléatoire) · m Changer"
	}
	if review {
		return "Mode: Review (random order) · m Change"
	}
	if guided {
		return "Mode: Learn (chapter order) · m Change"
	}
	return "Mode: Learn (random order) · m Change"
}
func (c Catalog) SessionFormat(full bool, count, batchSize int) string {
	if c.french {
		if full {
			return fmt.Sprintf("Parcours intégral (%d) · a Lot court", count)
		}
		if count > 0 {
			return fmt.Sprintf("Taille du lot : %d · a Parcours intégral", min(batchSize, count))
		}
		return "Lot court · a Parcours intégral"
	}
	if full {
		return fmt.Sprintf("Full chapter (%d) · a Short batch", count)
	}
	if count > 0 {
		return fmt.Sprintf("Batch size: %d · a Full chapter", min(batchSize, count))
	}
	return "Short batch · a Full chapter"
}
func (c Catalog) EligibleCount(count int) string {
	if c.french {
		return fmt.Sprintf("Exercices éligibles : %d", count)
	}
	return fmt.Sprintf("Eligible exercises: %d", count)
}
func (c Catalog) Acquired(acquired, total int) string {
	unit := "eligible exercises"
	if total == 1 {
		unit = "eligible exercise"
	}
	if c.french {
		unit = "exercices éligibles"
		if total == 1 {
			unit = "exercice éligible"
		}
		return fmt.Sprintf("Acquis : %d sur %d %s", acquired, total, unit)
	}
	return fmt.Sprintf("Acquired: %d of %d %s", acquired, total, unit)
}
func (c Catalog) HistoricalScore(correct, attempts int) string {
	if c.french {
		return fmt.Sprintf("Score historique : %d/%d (bonnes réponses / tentatives)", correct, attempts)
	}
	return fmt.Sprintf("Historical score: %d/%d (correct answers / attempts)", correct, attempts)
}
func (c Catalog) ChapterTotal(count int) string {
	if c.french {
		return fmt.Sprintf("Chapitre · Exercices au total : %d", count)
	}
	return fmt.Sprintf("Chapter · Total exercises: %d", count)
}
func (c Catalog) ModulesToEnable(groups []string) string {
	if c.french {
		return "Modules à activer (un groupe suffit) : " + strings.Join(groups, " ou ")
	}
	return "Modules to enable (one group is enough): " + strings.Join(groups, " or ")
}
func (c Catalog) NoTextExercises(level string) string {
	if c.french {
		return fmt.Sprintf("Aucun exercice textuel éligible au niveau %s.\nVérifie les modules CLI activés ou ouvre un chapitre pour choisir un autre niveau.", level)
	}
	return fmt.Sprintf("No eligible text exercises at %s difficulty.\nCheck enabled CLI modules or open a chapter to choose another level.", level)
}
func (c Catalog) ExercisePosition(index, total int) string {
	if c.french {
		return fmt.Sprintf("Exercice %d/%d", index, total)
	}
	return fmt.Sprintf("Exercise %d/%d", index, total)
}
func (c Catalog) SummaryTitle(review bool) string {
	if c.french {
		if review {
			return "Bilan de la reprise"
		}
		return "Bilan du lot"
	}
	if review {
		return "Review summary"
	}
	return "Batch summary"
}
func (c Catalog) SummaryCounts(correct, total, missed, acquired int) string {
	if c.french {
		return fmt.Sprintf("Bonnes réponses : %d/%d\nExercices réalisés : %d\nErreurs : %d\nAcquis cumulés (historique) : %d", correct, total, total, missed, acquired)
	}
	return fmt.Sprintf("Correct answers: %d/%d\nExercises completed: %d\nErrors: %d\nCumulative acquired (history): %d", correct, total, total, missed, acquired)
}
func (c Catalog) InitialBatch(correct, total int) string {
	if c.french {
		return fmt.Sprintf("Lot initial : %d/%d bonnes réponses", correct, total)
	}
	return fmt.Sprintf("Initial batch: %d/%d correct answers", correct, total)
}
func (c Catalog) ImmediateRetries(correct, total int) string {
	if c.french {
		return fmt.Sprintf("Réessais immédiats : %d/%d bonnes réponses", correct, total)
	}
	return fmt.Sprintf("Immediate retries: %d/%d correct answers", correct, total)
}
func (c Catalog) MoreToReview(count int) string {
	if c.french {
		return fmt.Sprintf("Autres réponses à revoir : %d", count)
	}
	return fmt.Sprintf("Other answers to review: %d", count)
}
func (c Catalog) HistoryTotals(acquired, chapters int) string {
	if c.french {
		return fmt.Sprintf("Exercices acquis au total : %d\nChapitres pratiqués : %d", acquired, chapters)
	}
	return fmt.Sprintf("Total acquired exercises: %d\nChapters practised: %d", acquired, chapters)
}
func (c Catalog) ProgressProblem(saving bool, err error) string {
	if c.french {
		if saving {
			return "Impossible d’enregistrer la progression : " + c.StorageCause(err)
		}
		return "Impossible de charger la progression : " + c.StorageCause(err)
	}
	if saving {
		return "Progress could not be saved: " + c.StorageCause(err)
	}
	return "Progress could not be loaded: " + c.StorageCause(err)
}
func (c Catalog) PasteRejected() string {
	if c.french {
		return "Collage refusé : saisis le texte sur une seule ligne."
	}
	return "Paste rejected: enter the text on a single line."
}

func (c Catalog) PasteTooLong(runes, bytes int) string {
	if c.french {
		return fmt.Sprintf("Collage refusé : limite du champ de %d caractères et %d octets.", runes, bytes)
	}
	return fmt.Sprintf("Paste rejected: field limit of %d characters and %d bytes.", runes, bytes)
}
func (c Catalog) InputTooLong(runes, bytes int) string {
	if c.french {
		return fmt.Sprintf("Saisie refusée : limite de %d caractères et %d octets.", runes, bytes)
	}
	return fmt.Sprintf("Input rejected: limit of %d characters and %d bytes.", runes, bytes)
}

func (c Catalog) PasteTimedOut() string {
	if c.french {
		return "Collage refusé : délai de réception dépassé. La saisie reprend à la fin du collage."
	}
	return "Paste rejected: paste timed out. Input resumes when the paste ends."
}

func (c Catalog) SessionInterrupted() string {
	if c.french {
		return "Session interrompue."
	}
	return "Session interrupted."
}
func (c Catalog) EmptyChapter(id string) string {
	if c.french {
		return fmt.Sprintf("le chapitre %s ne contient aucun exercice", id)
	}
	return fmt.Sprintf("chapter %s has no exercises", id)
}

type NavigationText struct{ Home, Preferences, ReadOnly, FilterInput, FilteredList, ChapterDetail, CaptureDetail, TextInput, ChoiceInput, Feedback, Summary, Navigation string }

func (c Catalog) Navigation() NavigationText {
	if c.french {
		return NavigationText{
			Home:        "enter sélectionner · j/k · p préférences · esc retour · g accueil · h aide · q quitter",
			Preferences: "↑/↓ j/k · enter modifier · s enregistrer · esc retour", ReadOnly: "esc retour · g accueil · h aide · q quitter",
			FilterInput: "saisir pour filtrer · enter appliquer · esc annuler · ctrl+c quitter", FilteredList: "enter sélectionner · / rechercher · j/k naviguer · esc effacer le filtre · g accueil · h aide · q quitter",
			ChapterDetail: "enter démarrer · esc chapitres · g accueil · h aide · q quitter", CaptureDetail: "enter capturer · esc chapitres · g accueil · h aide · q quitter",
			TextInput: "enter valider · esc chapitre · ctrl+c quitter", ChoiceInput: "↑/↓ j/k naviguer · enter valider · esc chapitre · ctrl+c quitter", Feedback: "enter suivant · esc chapitre · ctrl+c quitter", Summary: "esc chapitre · g accueil · q terminer",
			Navigation: "enter sélectionner · / rechercher · j/k naviguer · esc retour · g accueil · h aide · q quitter",
		}
	}
	return NavigationText{Home: "enter select · j/k · p preferences · esc back · g home · h help · q quit", Preferences: "↑/↓ j/k · enter change · s save · esc back", ReadOnly: "esc back · g home · h help · q quit", FilterInput: "type to filter · enter apply · esc cancel · ctrl+c quit", FilteredList: "enter select · / search · j/k move · esc clear filter · g home · h help · q quit", ChapterDetail: "enter start · esc chapters · g home · h help · q quit", CaptureDetail: "enter capture · esc chapters · g home · h help · q quit", TextInput: "enter submit · esc chapter · ctrl+c quit", ChoiceInput: "↑/↓ j/k move · enter submit · esc chapter · ctrl+c quit", Feedback: "enter next · esc chapter · ctrl+c quit", Summary: "esc chapter · g home · q finish", Navigation: "enter select · / search · j/k move · esc back · g home · h help · q quit"}
}

type CaptureText struct{ Waiting, Help, HelpAction, HideHelpAction, Quit, Next, Retry, SolutionAction, Received, Solution, NotYet, Backspace string }

func (c Catalog) Capture() CaptureText {
	if c.french {
		return CaptureText{Waiting: "En attente d’une touche…", Help: "Aide : appuie sur le raccourci demandé. Les touches ordinaires comptent comme réponses. Les collages signalés par le terminal sont ignorés.", HelpAction: "h aide", HideHelpAction: "h masquer l’aide", Quit: "Esc quitter", Next: "Enter suivant", Retry: "r réessayer", SolutionAction: "s solution", Received: "Reçu :", Solution: "Solution :", NotYet: "Pas encore.", Backspace: "DEL (Retour arrière)"}
	}
	return CaptureText{Waiting: "Waiting for key...", Help: "Help: press the requested shortcut. Normal keys count as answers. Pastes marked by the terminal are ignored.", HelpAction: "h help", HideHelpAction: "h hide help", Quit: "Esc quit", Next: "Enter next", Retry: "r retry", SolutionAction: "s solution", Received: "Received:", Solution: "Solution:", NotYet: "Not yet.", Backspace: "DEL (Backspace)"}
}
func (c Catalog) CapturePosition(index, total int) string {
	if c.french {
		return fmt.Sprintf("Progression: %d/%d", index, total)
	}
	return fmt.Sprintf("Progress: %d/%d", index, total)
}
