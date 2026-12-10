# P4.2 — Cohérence de la version candidate

> Ce rapport conserve l’état observé lors de la revue et de son acceptation.
> P4.2 a ensuite été intégrée et publiée à `af762ba`. Le
> [rapport du correctif reset](PROGRESS_RESET_SAFETY.md) décrit le contrat
> de suppression issu du lot suivant.

## Base et périmètre

Le 10 décembre 2026, `docs/p42-release-consistency` part d’un arbre propre
et d’un index vide. `HEAD`, `dev` et la référence locale `origin/dev`
pointent vers `d366138ccba622ca91054e7bc76de1d32cf5a7cd`.
Le mainteneur a accepté P4.1, l’a intégrée par fast-forward et publiée à
ce commit. P3.4 est dans son historique à `93e5760`. La branche locale
P4.1 a été supprimée par le mainteneur. Le worktree ShellReflex, sur
`docs/p31-i18n-architecture` à `9283a72`, est hors périmètre.

La revue compare le README EN/FR, l’état, le backlog, la spécification,
l’architecture, le référentiel P2.5 et le cadrage de lancement aux commandes,
aux ressources EN/FR, aux moteurs, au stockage et au corpus embarqué.
Les [décisions](DECISIONS.md) et les rapports antérieurs servent de
références historiques. Le checkout ne contient aucune page du Wiki projet.
Lors de la revue, l’URL publique du Wiki redirigeait vers le dépôt.
Les liens README vers Issues et le profil de l’auteur répondaient.
Voir le [complément](#acceptation-et-suite) pour les adresses actuelles.

## Commandes et options

| Appel | Comportement vérifié |
| --- | --- |
| `cli-drill` | Ouvre la TUI avec un terminal en entrée et sortie et un `TERM` différent de `dumb`. Le diagnostic de repli indique `cli-drill train`. |
| `cli-drill chapters` | Liste tous les chapitres, sans appliquer le filtre de séance. En redirection, les colonnes identifiant, titre et total localisés sont tabulées. |
| `cli-drill train [chapter-id]` | Sans identifiant, prend le premier chapitre ayant des exercices textuels éligibles. Avec un identifiant exact, sélectionne ce chapitre. Si la sélection comprend des captures, la session exige un terminal compatible. |
| `train --difficulty` | Accepte `beginner`, `intermediate` ou `advanced`. Filtre exact. Sans option, applique la préférence, initialement `beginner`. |
| `train --mode` et `train --all` | Valeurs `learn` (par défaut) et `review`. Le format court, actif par défaut, plafonne le lot à six. `--all` inclut les acquis et tient compte du niveau, des modules et du périmètre du chapitre. |
| `cli-drill stats` | Montre les acquis actifs selon le niveau par défaut et les modules activés, puis les totaux historiques. |
| `cli-drill reset --yes` | Supprime la cible de progression après confirmation explicite. Sans `--yes`, échoue. Le chemin de préférences est protégé. Voir le [risque sur une cible explicite](#écart-fonctionnel). |
| `cli-drill prefs` | Affiche la langue, le niveau et les modules. Une option de modification par appel parmi `--language en\|fr`, `--difficulty beginner\|intermediate\|advanced`, `--enable <module>` et `--disable <module>`. Les valeurs sont sensibles à la casse. Active ou désactive un module existant à la fois. |
| `--progress <chemin>` | Option globale utilisée par la TUI, `train`, `stats` et `reset`. Sans chemin, utilise `$XDG_DATA_HOME/cli-drill/progress.json` ou `~/.local/share/cli-drill/progress.json`. Le chemin du fichier de préférences reste distinct. |
| `cli-drill help [commande]`, `-h`, `--help` | Aides dans la langue enregistrée, en anglais par défaut. |
| `cli-drill completion <shell>` | Produit un script pour `bash`, `fish`, `powershell` ou `zsh`. Chaque générateur accepte `--no-descriptions`. L’exécution des scripts dans ces shells reste hors de ce contrôle. |

Les commandes V1 `init`, `scan`, `generate`, `directory`, `search`, `show`
et l’option `--config` sont rejetées dans les deux langues.
[Commandes](../internal/app/root.go) · [Aides](../internal/app/cli_localization.go)
· [Préférences CLI](../internal/app/preferences_command.go).

## Parcours et corrections documentaires

- Le README décrit les mêmes exemples et réglages en anglais et en français.
  L’accueil propose un démarrage direct. Avec les valeurs initiales,
  `00-premiers-pas` ouvre un lot de six parmi douze exercices textuels
  débutants. Si un filtre est acquis, la fiche et la CLI indiquent Réviser
  ou le format intégral. Le navigateur TUI offre `/` pour chercher et la
  fiche `d`, `m`, `a` et Entrée. Les libellés, dont **Commencer**,
  **Raccourcis clavier**, **Ma progression** et **Préférences**, suivent la
  langue enregistrée. [Libellés](../internal/i18n/catalog.go) ·
  [Navigation](../internal/i18n/interface.go).
- Apprendre en format court écarte les acquis. En Apprendre, l’ordre
  éditorial s’applique aux chapitres guidés et les autres sont mélangés.
  Réviser mélange tout le filtre. Après une réponse, la correction et
  l’explication accompagnent la suite de la séance. En capture, une réponse
  incorrecte permet d’afficher la solution et l’explication avec `s` ou
  de réessayer avec `r`. Au bilan, selon les actions proposées, `c`
  poursuit la visite, `r` reprend ses erreurs et `q` termine. La CLI
  textuelle demande Entrée après la lettre. Les menus de capture lisent
  la touche directement. Après interruption, les acquis sont relus et
  une nouvelle visite est calculée. [Visites](../internal/chapter/visit.go) ·
  [Séance CLI](../internal/app/training_session.go).
- Git seul est activé en l’absence de préférences. Au sein d’un exercice,
  tous les modules requis doivent être activés. La liste est issue du
  corpus et ne dépend d’aucune installation. Depuis l’accueil, `p`
  ouvre les préférences, Entrée change la ligne sélectionnée et `s`
  enregistre. Le choix de langue prend effet après sauvegarde. La
  progression JSON v1 est commune aux langues, séparée des préférences.
  Les nouvelles tentatives enrichissent le JSON v1. Les anciens YAML et
  TOML restent sur disque et leur contenu est ignoré par le programme. Les sauvegardes du JSON
  utilisent un remplacement atomique et supposent un écrivain par fichier.
  [Contrat de données](SPEC.md#7-progression-et-donnees-heritees).
- Corpus vérifié, **13 chapitres et 446 exercices bilingues**, dont
  **99 QCM**, **18 captures** et **3 réponses naturelles localisées**.
  Niveaux, **149 Beginner, 169 Intermediate et 128 Advanced**.
  Familles, **9 Unix & Shell Fundamentals**, **1 Keyboard Shortcuts** et
  **3 Modern CLI & macOS**. Les identifiants de module sont `atuin`,
  `bat`, `eza`, `fd`, `fzf`, `git`, `glow`, `lazygit`, `micro`,
  `rg`, `yazi`, `zoxide`. La spécification donnait `jq` comme exemple
  de cette famille. Elle indique désormais la liste embarquée. Le
  [référentiel P2.5](CURRICULUM.md#bilan-par-chapitre) conserve ses jalons et
  pointe vers le backlog courant.
- L’architecture indique le catalogue `internal/i18n` et le passage TUI
  par `tea.WithAltScreen()`. Le suivi distingue P4.1 publiée de P4.2
  locale. Les consignes et le cadrage de novembre orientent vers le
  README actuel. Le diagnostic historique du README et les exemples
  de publication restent dans la feuille de route datée.

## Écart fonctionnel

- **Suppression avec un chemin explicite, gravité modérée.**
  `reset --yes --progress <chemin>` efface la cible fournie sans vérifier
  son contenu. Sur deux cibles synthétiques, un fichier texte étranger à
  la progression et un répertoire vide ont été supprimés avec un code
  de sortie zéro. La protection de `preferences.json` est distincte.
  L’effet requiert la confirmation et la sélection explicites d’un chemin.
  Le mainteneur classe le défaut comme bloquant pour la diffusion publique.
  Le [lot applicatif prioritaire](../TODO.md#correctif-prioritaire-de-reset)
  est la prochaine mission après intégration de P4.2. [Commande](../internal/app/root.go) ·
  [Suppression](../internal/progress/progress.go).
- **Sélection par famille, gravité mineure.** La navigation cible prévoit
  le choix d’une famille ou d’un chapitre. Le navigateur général affiche
  une liste de chapitres avec recherche. Les trois familles existent dans
  les métadonnées. L’accès à l’entraînement reste disponible. Ajouter un
  filtre par famille dans un lot autonome si le mainteneur confirme le
  besoin. [Cible](SPEC.md#navigation-tui-cible) · [Navigateur](../internal/tui/tui.go).

## Preuves et limites

| Niveau de preuve | Résultat et portée |
| --- | --- |
| Inspection et tests ciblés P4.2 | Le corpus est embarqué. Aucun scan des dotfiles ni détection des outils enseignés dans les parcours inspectés. Les réponses de commande sont comparées comme du texte. Le test de non-exécution et celui de préservation des anciennes données synthétiques passent. Le build avec le cache Go et `GOPROXY=off` confirme le parcours depuis des dépendances déjà disponibles. |
| P3.4 et P4.1 réutilisés | Les projections bilingues, les identifiants, les choix QCM, les réponses, le JSON v1 et les tests d’intégration couvrent les parcours existants. P3.4 couvre le rendu PTY EN/FR avec et sans couleurs, la capture et la restauration lors des interruptions et signaux traités. P4.1 n’a changé que deux descriptifs de chapitre et le diagnostic de modules dans les sources actives. [P3.4](P34_BILINGUAL_VALIDATION.md) · [P4.1](P41_LEGACY_REFERENCES.md). |
| Essais physiques hérités | P2.6 sous macOS arm64 et Ghostty. La campagne P3 sous Ghostty est partielle et couvre notamment le redimensionnement, le défilement, la capture et la restauration. Les QCM, les trois réponses naturelles et Réviser de bout en bout n’ont pas de preuve physique P3. La capture dépend du terminal, de l’émulateur et des octets transmis. [P2.6](P26_FINAL_ACCEPTANCE.md) · [P3](P3_LOT4_RENDERING_FIX.md). |
| Compilation croisée héritée | P2.6 a compilé avec `CGO_ENABLED=0` pour Linux amd64/arm64 et FreeBSD, OpenBSD, NetBSD et DragonFly BSD sur amd64. La validation native Linux/BSD reste ouverte. La préparation de la distribution vise macOS et Linux sur amd64/arm64. Les cibles officiellement annoncées dépendront de P5. |

### Contrôles P4.2 exécutés

Sur macOS 27.2.1 arm64 avec Go 1.27.5, données de test isolées :

- `go build -mod=readonly -o "$candidate_dir/cli-drill" ./cmd/cli-drill`
  avec `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`.
- Assertions Python sur le binaire et les **11 commandes distinctes**
  `go run` du README. **12 aides et 4 scripts par langue**, compteurs,
  valeurs acceptées et refusées, défaut de TTY, rejet des appels V1, activation,
  désactivation, changement de niveau et de langue, choix du fichier de
  progression et suppression des seules cibles de test. Comparaison des
  identifiants et totaux de `chapters` dans les deux langues et relevé
  statique des types, niveaux et familles. Aucune vraie donnée utilisée.
- Tests ciblés avec `go test -mod=readonly -count=1 ./internal/app
  ./internal/chapter -run` et les cinq noms de tests
  `TestCLITrainingDoesNotExecuteSubmittedCommands`,
  `TestEmbeddedChapterLoadingPreservesLegacyData`,
  `TestCorpusNaturalAnswersUseTheSelectedLanguage`,
  `TestEmbeddedCorpusHasBothLanguageProjections` et
  `TestBilingualChoiceIdentityAndCompleteness`. Les deux packages réussissent.
- `git diff --check HEAD`, contrôle du rapport non suivi, liens locaux,
  chemins, ancres, périmètre et état Git final. Les 225 liens locaux des
  documents modifiés ou créés ont été vérifiés. Les seuls changements sont
  documentaires. Les références et les worktrees conservent leurs positions.

Les suites Go complètes, race, PTY et les essais physiques ne sont pas
rejoués dans ce lot. La compilation minimale Go 1.23.0, les recettes
natives des cibles de distribution et l’installation distante restent
à vérifier dans les phases prévues.

## Entrées pour P5.1

Pour la version revue en P4.2, le module est `github.com/benabot/cli-drill`
et la compilation locale s’exerce avec
`go build -o cli-drill ./cmd/cli-drill`. Le corpus suit le binaire.
Après le correctif de reset et le renommage P4.3, P5 s’appliquera à
Clisati. Définir en P5.1 la licence, les versions minimales (Go et systèmes),
les plateformes annoncées et la matrice native macOS/Linux sur arm64
et amd64. Toute annonce BSD requiert une recette native BSD. La chaîne
de release, les artefacts vérifiés, l’installation distante et les
paquets restent suivis en [P5](../TODO.md#p5--distribution-multiplateforme).

P6 conserve le README public EN/FR en deux fichiers, la navigation entre
langues, la documentation des canaux éprouvés en P5, le Wiki bilingue,
les démonstrations CleanShot X, les badges, la Social Preview et la
communication GitHub, sous l’identité Clisati définie en P4.3. Les
deux slogans et la palette cyan, menthe et fuchsia sont conservés.
[Backlog P6](../TODO.md#p6--readme-wiki-et-lancement-github).

## Acceptation et suite

Le mainteneur a accepté le lot documentaire P4.2 et les résultats de la
revue. Le lot reste local et non indexé, en attente d’intégration.

Le mainteneur a renommé le [dépôt GitHub](https://github.com/benabot/clisati)
et confirmé le fetch après mise à jour du remote. Le contrôle local
confirme le remote `git@github.com:benabot/clisati.git`. La page du dépôt
et sa [page Issues](https://github.com/benabot/clisati/issues) répondent.
L’[URL du Wiki](https://github.com/benabot/clisati/wiki) redirige vers le
dépôt. Le complément actualise les liens actifs et conserve le travail
documentaire et les preuves de la revue d’origine. Les vérifications
portent sur l’état Git, le diff, les liens et la cohérence du backlog.

Après intégration de P4.2, ouvrir le correctif `fix/progress-reset-safety`
avant la [transition P4.3 vers Clisati](../TODO.md#p43--renommage-et-identité-clisati).
Le renommage du dépôt et du remote est acquis. Le nom applicatif, le
module, le binaire, les ressources et les bannières relèvent de P4.3.
P5 et P6 suivront sous l’identité Clisati.
