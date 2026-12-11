package i18n

import (
	"fmt"
	"strings"
)

// CommandText describes one command without changing its technical name.
type CommandText struct{ Short, Long string }

type CLIText struct {
	Root, Chapters, Train, Stats, Reset, Prefs, Help, Completion           CommandText
	ProgressFlag, DifficultyFlag, ModeFlag, AllFlag, YesFlag               string
	EnableFlag, DisableFlag, DefaultDifficultyFlag, LanguageFlag, HelpFlag string
	VersionFlag                                                            string
	Usage, Commands, Flags, GlobalFlags                                    string
	Language, DefaultDifficulty, Modules, Enabled, Disabled                string
	PreferencesSaved, PreferencesUnchanged, ProgressReset                  string
}

func (c Catalog) CLI() CLIText {
	if c.french {
		return CLIText{
			Root:           CommandText{"Apprendre le terminal par la pratique", "Pratique les commandes et raccourcis du terminal avec des chapitres intégrés, en local et hors ligne."},
			Chapters:       CommandText{"Lister les chapitres disponibles", ""},
			Train:          CommandText{"S’entraîner sur un chapitre dans le terminal", "Entraînement par lots de six au maximum. learn privilégie les exercices non acquis. review mélange tous les exercices éligibles. --all lance le chapitre filtré entier. Sans identifiant, le premier chapitre textuel éligible est choisi. Au bilan, utilise c pour continuer, r pour revoir les erreurs ou q pour terminer."},
			Stats:          CommandText{"Afficher la progression locale", ""},
			Reset:          CommandText{"Réinitialiser la progression locale", "Avec --yes, réinitialise un fichier de progression JSON v1 reconnu. Les liens symboliques et les fichiers à plusieurs liens physiques sont refusés. Une progression absente est déjà réinitialisée."},
			Prefs:          CommandText{"Afficher ou modifier les préférences", "Afficher ou enregistrer les préférences pour les séances futures. Les modules proviennent des exercices intégrés et ne nécessitent aucune installation. Les séances en cours sont conservées."},
			Help:           CommandText{"Afficher l’aide d’une commande", "Afficher l’aide de clisati ou d’une de ses commandes."},
			Completion:     CommandText{"Générer un script d’autocomplétion", "Générer un script d’autocomplétion pour le shell indiqué."},
			ProgressFlag:   "chemin du fichier JSON de progression",
			DifficultyFlag: "niveau de séance (beginner, intermediate, advanced), selon les préférences par défaut",
			ModeFlag:       "learn (défaut) ou review",
			AllFlag:        "s’entraîner sur tous les exercices éligibles en un lot",
			YesFlag:        "confirmer la réinitialisation de la progression",
			EnableFlag:     "activer un module CLI", DisableFlag: "désactiver un module CLI",
			DefaultDifficultyFlag: "définir le niveau par défaut (beginner, intermediate, advanced)",
			LanguageFlag:          "enregistrer la langue préférée (en ou fr)",
			HelpFlag:              "afficher l’aide de cette commande",
			VersionFlag:           "afficher la version et le SHA de compilation",
			Usage:                 "Utilisation", Commands: "Commandes disponibles", Flags: "Options", GlobalFlags: "Options globales",
			Language: "Langue", DefaultDifficulty: "Difficulté par défaut", Modules: "Modules CLI (sans installation)",
			Enabled: "activé", Disabled: "désactivé",
			PreferencesSaved: "Préférences enregistrées.", PreferencesUnchanged: "Préférences inchangées.", ProgressReset: "Progression réinitialisée.",
		}
	}
	return CLIText{
		Root:     CommandText{"Learn the terminal by doing", "Learn the terminal by doing. Practise commands and keyboard shortcuts with built-in chapters, locally and offline."},
		Chapters: CommandText{"List available chapters", ""},
		Train:    CommandText{"Train from a chapter in the terminal", "Train in batches of up to six. Learn focuses on exercises you have not acquired. Review mixes all eligible exercises. Use --all for the full filtered chapter in one batch. Without an ID, start the first eligible text chapter. At the summary, use c to continue, r to review mistakes or q to finish."},
		Stats:    CommandText{"Show local progress", ""}, Reset: CommandText{"Reset local progress", "With --yes, reset a recognized JSON v1 progress file. Symbolic links and files with multiple hard links are refused. Missing progress is already reset."},
		Prefs:          CommandText{"Show or change learning preferences", "Show or save preferences for future sessions. Modules come from the built-in exercises and do not need to be installed. Current sessions are unchanged."},
		Help:           CommandText{"Help about any command", "Help about clisati or one of its commands."},
		Completion:     CommandText{"Generate a completion script", "Generate a completion script for the specified shell."},
		ProgressFlag:   "path to progress JSON",
		DifficultyFlag: "session difficulty (beginner, intermediate, advanced), defaults to preferences",
		ModeFlag:       "learn (default) or review", AllFlag: "train on all eligible exercises in one batch", YesFlag: "confirm progress reset",
		EnableFlag: "enable a CLI module", DisableFlag: "disable a CLI module",
		DefaultDifficultyFlag: "set the default difficulty (beginner, intermediate, advanced)", LanguageFlag: "save the preferred language (en or fr)",
		HelpFlag: "help for this command", Usage: "Usage", Commands: "Available Commands", Flags: "Flags", GlobalFlags: "Global Flags",
		VersionFlag: "show the version and build SHA",
		Language:    "Language", DefaultDifficulty: "Default difficulty", Modules: "CLI modules (no installation required)",
		Enabled: "enabled", Disabled: "disabled", PreferencesSaved: "Preferences saved.", PreferencesUnchanged: "Preferences unchanged.", ProgressReset: "Progress reset.",
	}
}

// Diagnostic identifies an application or command-line failure independently of its text.
type Diagnostic uint8

const (
	UnknownCommand Diagnostic = iota
	UnknownFlag
	MissingFlagValue
	InvalidFlagValue
	ExtraArguments
	IncompatiblePreferences
	InvalidDifficulty
	InvalidMode
	InvalidLanguage
	UnknownModule
	ChapterNotFound
	ResetConfirmation
	ResetInvalidTarget
	ResetInvalidFormat
	ResetTargetChanged
	ResetUnavailable
	ResetPermissionDenied
	ResetIOFailed
	NoTTY
	DumbTerminal
	StartTUI
	PreferencesUnavailable
	PreferencesSaveFailed
	ProgressCollision
	OperationFailed
	EmptySelection
	RawCaptureFailed
	RestoreTerminalFailed
	CaptureInterrupted
	CaptureNotAvailable
	CapturePasteIncomplete
	CaptureSequenceIncomplete
	InvalidCompletionInput
	TerminalPasteIncomplete
)

func (c Catalog) Diagnostic(kind Diagnostic, value, context string) string {
	return TerminalValue(c.diagnostic(kind, value, context))
}

func (c Catalog) diagnostic(kind Diagnostic, value, context string) string {
	if c.french {
		switch kind {
		case TerminalPasteIncomplete:
			return "saisie arrêtée après un collage incomplet"
		case InvalidCompletionInput:
			return "autocomplétion refusée : caractères de contrôle ou texte invalide"
		case UnknownCommand:
			return fmt.Sprintf("commande inconnue %q pour %q", value, context)
		case UnknownFlag:
			return fmt.Sprintf("option inconnue : %s", value)
		case MissingFlagValue:
			return fmt.Sprintf("l’option %s nécessite une valeur", value)
		case InvalidFlagValue:
			return fmt.Sprintf("valeur invalide %q pour l’option %s", value, context)
		case ExtraArguments:
			return fmt.Sprintf("arguments inattendus pour %s : %s", context, value)
		case IncompatiblePreferences:
			return fmt.Sprintf("les options %s sont incompatibles, choisis une seule opération de préférences", value)
		case InvalidDifficulty:
			return fmt.Sprintf("difficulté invalide %q, choisir beginner, intermediate ou advanced", value)
		case InvalidMode:
			return fmt.Sprintf("mode invalide %q, choisir learn ou review", value)
		case InvalidLanguage:
			return "language doit valoir en ou fr"
		case UnknownModule:
			return fmt.Sprintf("module inconnu %q, utilise clisati prefs pour lister les modules", value)
		case ChapterNotFound:
			return fmt.Sprintf("chapitre introuvable : %s", value)
		case ResetConfirmation:
			return "reset nécessite --yes"
		case ResetInvalidTarget:
			return "reset exige un chemin valide vers un fichier ordinaire à lien unique"
		case ResetInvalidFormat:
			return "le fichier n’est pas reconnu comme une progression JSON v1"
		case ResetTargetChanged:
			return "le fichier a changé pendant la réinitialisation"
		case ResetUnavailable:
			return "la réinitialisation sécurisée est indisponible sur cette plateforme"
		case ResetPermissionDenied:
			return "permissions insuffisantes pour lire ou supprimer la progression"
		case ResetIOFailed:
			return "impossible de vérifier ou de supprimer la progression"
		case NoTTY:
			return "l’interface interactive nécessite un terminal en entrée et en sortie. Utilise clisati train pour un entraînement textuel"
		case DumbTerminal:
			return "l’interface interactive est indisponible avec TERM=dumb. Utilise clisati train pour un entraînement textuel"
		case StartTUI:
			return "impossible de démarrer l’interface interactive. Utilise clisati train pour un entraînement textuel"
		case PreferencesUnavailable:
			return "Préférences indisponibles. Valeurs par défaut appliquées."
		case PreferencesSaveFailed:
			return "Impossible d’enregistrer les préférences"
		case ProgressCollision:
			return "--progress ne peut pas viser le fichier de préférences"
		case OperationFailed:
			return fmt.Sprintf("échec de %s", value)
		case EmptySelection:
			return fmt.Sprintf("%s : aucun exercice éligible au niveau %s. Essaie --difficulty ou vérifie clisati prefs.", context, value)
		case RawCaptureFailed:
			return "impossible d’activer la capture clavier brute"
		case RestoreTerminalFailed:
			return "impossible de restaurer le terminal après la capture"
		case CaptureNotAvailable:
			return c.CaptureUnavailable()
		case CaptureInterrupted:
			return fmt.Sprintf("capture clavier interrompue (%s)", value)
		case CaptureSequenceIncomplete:
			return "capture arrêtée après une séquence terminal incomplète ou trop longue"
		case CapturePasteIncomplete:
			return "capture arrêtée après un collage incomplet"
		}
	}
	switch kind {
	case TerminalPasteIncomplete:
		return "input stopped after an incomplete paste"
	case InvalidCompletionInput:
		return "completion rejected: control characters or invalid text"
	case UnknownCommand:
		return fmt.Sprintf("unknown command %q for %q", value, context)
	case UnknownFlag:
		return fmt.Sprintf("unknown flag: %s", value)
	case MissingFlagValue:
		return fmt.Sprintf("flag needs an argument: %s", value)
	case InvalidFlagValue:
		return fmt.Sprintf("invalid argument %q for %s flag", value, context)
	case ExtraArguments:
		return fmt.Sprintf("unexpected arguments for %s: %s", context, value)
	case IncompatiblePreferences:
		return fmt.Sprintf("flags %s are mutually exclusive; none of the others can be set", value)
	case InvalidDifficulty:
		return fmt.Sprintf("invalid difficulty %q; choose beginner, intermediate or advanced", value)
	case InvalidMode:
		return fmt.Sprintf("invalid mode %q; choose learn or review", value)
	case InvalidLanguage:
		return "language must be en or fr"
	case UnknownModule:
		return fmt.Sprintf("unknown module %q; run clisati prefs to list available modules", value)
	case ChapterNotFound:
		return fmt.Sprintf("chapter not found: %s", value)
	case ResetConfirmation:
		return "reset requires --yes"
	case ResetInvalidTarget:
		return "reset requires a valid path to a regular file with a single link"
	case ResetInvalidFormat:
		return "the file is not recognized as JSON v1 progress"
	case ResetTargetChanged:
		return "the file changed during reset"
	case ResetUnavailable:
		return "secure reset is unavailable on this platform"
	case ResetPermissionDenied:
		return "insufficient permission to read or delete progress"
	case ResetIOFailed:
		return "could not verify or remove progress"
	case NoTTY:
		return "the interactive interface requires a terminal for input and output. Run clisati train for text training"
	case DumbTerminal:
		return "the interactive interface is unavailable with TERM=dumb. Run clisati train for text training"
	case StartTUI:
		return "could not start the interactive interface. Run clisati train for text training"
	case PreferencesUnavailable:
		return "Preferences unavailable. Using defaults."
	case PreferencesSaveFailed:
		return "Could not save preferences"
	case ProgressCollision:
		return "--progress cannot point to the preferences file"
	case EmptySelection:
		return fmt.Sprintf("%s: No eligible exercises at %s difficulty. Try --difficulty or check clisati prefs.", context, value)
	case RawCaptureFailed:
		return "could not activate raw keyboard capture"
	case RestoreTerminalFailed:
		return "could not restore terminal after keyboard capture"
	case CaptureNotAvailable:
		return c.CaptureUnavailable()
	case CaptureInterrupted:
		return fmt.Sprintf("keyboard capture interrupted (%s)", value)
	case CaptureSequenceIncomplete:
		return "capture stopped after an incomplete or oversized terminal sequence"
	case CapturePasteIncomplete:
		return "capture stopped after an incomplete paste"
	default:
		return fmt.Sprintf("%s failed", value)
	}
}

func (c Catalog) RemovedModule(tool string) string {
	if c.french {
		return fmt.Sprintf("Le module %q ne figure plus dans le corpus, le choix enregistré est conservé.", tool)
	}
	return fmt.Sprintf("Module %q is no longer in the corpus; saved choice kept.", tool)
}
func (c Catalog) AllAcquired(title string) string {
	if c.french {
		return fmt.Sprintf("%s : tous les exercices de ce filtre sont acquis. Choisis Réviser avec --mode review, ou utilise --all.", title)
	}
	return fmt.Sprintf("%s: all exercises in this filter are acquired. Choose review with --mode review, or use --all.", title)
}
func (c Catalog) MissingModules(groups []string, example string) string {
	if c.french {
		return fmt.Sprintf("Active tous les modules de l’un de ces groupes : %s. Active chaque module séparément, par exemple : clisati prefs --enable %s.", strings.Join(groups, " ou "), example)
	}
	return fmt.Sprintf("Enable all modules in one of these groups: %s. Enable each module separately, for example: clisati prefs --enable %s.", strings.Join(groups, " or "), example)
}
func (c Catalog) Statistics(level string, acquired, total, completed, chapters, streak int) string {
	if c.french {
		return fmt.Sprintf("Acquis actifs (%s, modules CLI activés) : %d/%d\nTotaux historiques (toutes séances)\nExercices acquis : %d\nChapitres avec tentatives : %d\nSérie : %d\n", level, acquired, total, completed, chapters, streak)
	}
	return fmt.Sprintf("Active acquired (%s, enabled CLI modules): %d/%d\nHistorical totals (all sessions)\nCompleted exercises: %d\nChapters with attempts: %d\nStreak: %d\n", level, acquired, total, completed, chapters, streak)
}
func (c Catalog) ChapterColumns() (id, title, total, compact string) {
	if c.french {
		return "Identifiant", "Chapitre", "Total", "Identifiant (total) et chapitre"
	}
	return "ID", "Chapter", "Total", "ID (total) and chapter"
}
func (c Catalog) ExerciseCount(count int) string {
	unit := "exercise"
	if c.french {
		unit = "exercice"
	}
	if count != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s", count, unit)
}

func (c Catalog) CompletionFor(shell string) string {
	if c.french {
		return fmt.Sprintf("Générer le script d’autocomplétion pour %s", shell)
	}
	return fmt.Sprintf("Generate the autocompletion script for %s", shell)
}

func (c Catalog) ErrorPrefix() string {
	if c.french {
		return "Erreur:"
	}
	return "Error:"
}
func (c Catalog) NoDescriptions() string {
	if c.french {
		return "omettre les descriptions dans les complétions"
	}
	return "disable completion descriptions"
}

func (c Catalog) HelpFor(commandPath string) string {
	if c.french {
		return fmt.Sprintf("Utilise %s [command] --help pour obtenir l’aide d’une commande.", commandPath)
	}
	return fmt.Sprintf("Use %s [command] --help for more information about a command.", commandPath)
}
