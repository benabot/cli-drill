# P3.4 — Validation bilingue de la version candidate

## Base et périmètre

Le 7 décembre 2026, `test/p34-bilingual-validation` part d’un checkout
propre, avec `HEAD`, `dev` et la référence locale `origin/dev` à
`dc97f1be7274363155529cb2f847b7ff4bb490f2`. Le mainteneur a intégré
et poussé le correctif éditorial P3.3 (`07edd91`) et les règles de
collaboration (`dc97f1b`). Les validations Go après cette intégration
ont été annoncées comme réussies.

Le lot P3.4 ajoute des tests, une fixture synthétique et le suivi.
Le corpus actif, les dépendances, les moteurs et leurs comportements
restent ceux de la base. Le worktree documentaire ShellReflex est hors
du périmètre. [État du projet](../PROJECT_STATE.md) · [Rapport P3.3](P33_EDITORIAL_FIXES.md)

## Matrice EN/FR avant et après intervention

| Comportement | Preuves existantes et couverture initiale | Couverture de la version candidate |
| --- | --- | --- |
| Catalogue, menus, navigation, aides, état vide, feedback, bilans et statistiques | Complétude des groupes `Home`, `UI`, `Preferences`, `Navigation`, `Capture` et `CLI` dans les tests [i18n](../internal/i18n/interface_test.go). Usages vérifiés dans `TestInterfaceSurfacesInBothLanguages`, `TestLocalizedHomeNavigation`, `TestCLIHelpLanguageBeforeExecution` et `TestCLIReadOnlyOutputsAndExplicitChanges`. Les tests vérifiaient certains paramètres seulement. | Vérification du maintien des paramètres, des fragments `fd + fzf`, `rg`, `--difficulty` et `cli-drill prefs` dans leurs propres contextes, de la présence symétrique des aides longues et de la distinction des diagnostics EN/FR. Les mêmes contrôles de rendu et de petite fenêtre sont réutilisés. [CLI](../internal/i18n/cli_test.go) · [TUI et capture](../internal/i18n/interface_test.go) |
| Premier lancement et préférences v1 | Déjà couvert par `TestPreferencesOptionalFieldsAndInvalidFiles`, `TestPreferencesLanguageCLI`, `TestPreferencesLanguageCLIPermissions`, `TestLanguageDraftSaveCancelAndFailure` et `TestTUILanguageStoragePreservesPreferencesAndProgress`. Le PTY couvre le démarrage sans dépendance au réglage régional, la sauvegarde, l’annulation par Échap, l’échec d’écriture et le changement FR → EN → FR. | Preuves réutilisées. Les tests de stockage et de résolution des chemins vérifient la lecture sans réécriture, les historiques v1, les erreurs et la séparation des fichiers. [Préférences CLI](../internal/app/preferences_test.go) · [Préférences TUI](../internal/tui/interface_localization_test.go) · [Progression](../internal/progress/progress_test.go) · [Chemins](../internal/xdg/xdg_test.go) |
| Apprendre CLI et TUI | Les tests `TestCLISessionDifficultyAndModules`, `TestShortTrainingContinuesAndReviewsOnlyErrors`, `TestChapterDetailSessionChoicesAndStableRetry`, `TestTextSessionAndCaptureMessagesBilingual` et `TestVisitSummaryRetriesOnlyMissesAndContinues` couvrent filtre, correction, reprise et lots. `TestCorpusLanguageChangeKeepsAcquiredExercise` vérifie que l’acquis anglais est reconnu en français sans réécriture du JSON. | Preuves réutilisées. Le rejeu du rendu dans quatre variantes PTY couvre la sélection, la consigne, le feedback et l’explication paginée. [CLI bilingue](../internal/app/interface_localization_test.go) · [Lots TUI](../internal/tui/visit_test.go) · [Acquis EN/FR](../internal/app/corpus_language_test.go) |
| Réviser CLI et TUI | Couverture partielle du filtre et du mélange dans `TestSessionFilters` et `TestSessionOrder`. `TestAllAcquiredOffersReviewWithoutChangingProgress` et `TestVisitSummaryRetriesOnlyMissesAndContinues` vérifiaient l’accès au mode sans parcourir le filtre complet dans les deux langues. | `TestBilingualCLIReviewVisit` par `--mode review` et `TestBilingualTUIReviewVisit` par fiche et touche `m`. Une fixture commune couvre sept exercices éligibles, dont un acquis et un module activé. Un autre module et un autre niveau sont exclus. Lots 6 + 1 via `c`, puis parcours intégral après relance. Les assertions portent sur l’ensemble visité, les feedbacks, les bilans et les tentatives enregistrées dans le JSON v1. [CLI](../internal/app/bilingual_review_test.go) · [TUI](../internal/tui/bilingual_review_test.go) · [Fixture](../testdata/p34-review.yaml) |
| QCM | `TestBilingualChoiceIdentityAndCompleteness` valide le chargeur. `TestCLIChoicesKeepCorrectionAndV1Recording` couvre les réponses textuelles. `TestMultipleChoiceEveryEmbeddedOption` couvre les sélections TUI. | Assertions exhaustives sur les deux projections et les 99 QCM, avec 303 libellés par langue et 57 identiques. Le QCM représentatif passe par les deux interfaces en Réviser avec choix affichés dans l’ordre, réponse erronée puis correcte, feedback et enregistrement. [Corpus](../internal/chapter/localized_test.go) · [QCM CLI](../internal/app/choices_cli_test.go) · [QCM TUI](../internal/tui/choices_test.go) |
| Trois réponses naturelles | `TestCorpusNaturalAnswersUseTheSelectedLanguage` et `TestEditorialCorpusCorrections` vérifiaient des formes individuelles et quelques refus, notamment `-l` à la place de `-L`. | Les trois exercices ont leurs réponses principales, variantes et rejets vérifiés en EN/FR. `TestBilingualNaturalAnswersKeepV1Identity` fait passer chacun par le moteur de séance CLI, avec les deux feedbacks, puis vérifie que les quatre tentatives EN/FR utilisent la même identité v1. La fixture Réviser vérifie aussi la saisie et l’enregistrement de cette famille de réponses en TUI. [Matcher](../internal/chapter/localized_test.go) · [Séance et données](../internal/app/corpus_language_test.go) |
| Diagnostics, interruptions et sorties | `TestCLIDiagnosticsInBothLanguages`, `TestCLITerminalDiagnosticsAndContext`, `TestCLIInvalidPreferencesUseEnglishWithoutPartialLanguage`, `TestPreferencesFailuresRemainVisible` et les suites PTY couvrent les erreurs de saisie, de préférences, l’indisponibilité du mode interactif, les signaux, Échap, le retour à l’accueil et la sortie. L’erreur de progression en petite fenêtre était vérifiée en anglais. | Ajout du filtre vide bilingue et de la progression invalide ou inaccessible en CLI. `TestNarrowProgressErrorRemainsReadable` couvre maintenant en EN/FR la lecture, le refus d’enregistrement, la pagination à 40 × 12 et la préservation des octets. Les causes techniques restent visibles. [CLI](../internal/app/cli_localization_test.go) · [TUI](../internal/tui/readable_test.go) |
| Capture et restauration du terminal | `TestCaptureAcceptsHorizontalArrowsForCursorExercises`, `TestSavedTUILanguageReachesDedicatedCaptureAndReturn`, capture PTY et rejeu du rendu avec xterm.js. | Scripts existants réexécutés. Capture, séquences, signaux, retour, restauration du terminal et rendu EN/FR avec/sans couleurs. [Capture](../testdata/capture_pty.py) · [Rendu](../testdata/tui_render_pty.py) · [Procédure](P3_LOT4_RENDERING_FIX.md#non-régression-reproductible) |

## Équivalence et contrôles bloquants

L’acceptation automatisée exige la réussite cumulative des contrôles suivants.

1. **Ressources et usages.** Les tests `internal/i18n`, `internal/app`
   et `internal/tui` doivent valider la complétude, les paramètres, les
   diagnostics et les principales surfaces EN/FR. L’inspection des points
   d’affichage distingue les textes propres à l’application des commandes,
   noms de touche, noms d’outil et causes techniques remontées.
2. **Corpus et fragments techniques.** Le chargeur doit accepter toutes les
   ressources bilingues et refuser les fixtures invalides. Les projections
   doivent préserver identités, ordre éditorial, familles, niveaux, modules,
   types, réponses communes et choix. Pour ce checkout, le diff avec
   `dc97f1b` du corpus, des dépendances et des sources applicatives est vide.
   Les commandes, options, chemins, expressions régulières, fragments
   Markdown et séquences de touches du corpus intégré restent donc ceux de
   la base. Les tests `internal/exercise` et éditoriaux vérifient la
   sensibilité technique, dont `-L` et `-l`.
3. **Correction et compatibilité.** Les 99 QCM et les trois réponses
   naturelles doivent satisfaire les assertions de la matrice. Apprendre
   et Réviser doivent respecter les filtres et le contrat du JSON v1.
   Les préférences v1 gardent leur champ `language` facultatif, `en` par
   défaut, `s` pour enregistrer et Échap pour annuler le brouillon.
4. **Régression et terminal.** Les suites Go, race, vet, le build et les deux
   suites PTY doivent réussir. La TUI utilise toujours `tea.WithAltScreen()`.
   Le diff et les liens internes des documents modifiés doivent être valides.

Le [rapport P3.3](P33_EDITORIAL_FIXES.md) établit la revue sémantique
ciblée sur 26 exercices et relate l’audit statique précédent du corpus.
P3.4 réutilise cette preuve éditoriale. Les contrôles ci-dessus prouvent
la structure commune et le comportement de la correction, avec des
échantillons d’interface. Ils ne mesurent pas la qualité de chacune des
traductions. La tolérance Markdown aux espaces de bord reste documentée
dans P3.3.

## Corrections et limites

Les nouveaux contrôles n’ont révélé aucun défaut produit nécessitant
une correction. Les cas de test tiennent compte de la variante
`execution` explicitement admise dans les deux langues et du défilement
automatique vers la fin d’un diagnostic TUI après un échec d’enregistrement.

Les essais physiques Ghostty du mainteneur couvrent le redimensionnement,
le défilement, la capture et la restauration du terminal, les feedbacks
et un acquis reconnu dans les deux langues. Les QCM, les trois réponses
naturelles et Réviser de bout en bout n’ont pas de preuve physique dans
cette campagne. Les tests d’intégration couvrent maintenant leur logique,
l’affichage, la sélection ou la saisie, le feedback et le stockage. Le PTY
couvre séparément le rendu, les touches et la restauration du terminal.
Le lot modifie les tests et la documentation. Ces preuves ne laissent
pas d’incertitude significative qui justifierait une nouvelle campagne
physique pour P3.4. Aucune validation native Linux/BSD ni dans un autre
émulateur physique n’a été réalisée pendant cette mission.
[Preuves historiques Ghostty](P3_LOT4_RENDERING_FIX.md#recette-physique-partielle-du-corpus-p33) ·
[Politique de validation](../AGENTS.md#politique-de-validation)

## Commandes exécutées et résultats

Environnement de validation. macOS 27.2.1 arm64, Go 1.27.4,
Python 3.15.2, Node 26.14.0, npm 11.21.3 et `@xterm/headless` 6.0.0.
Les sessions CLI/TUI utilisent des fichiers temporaires synthétiques.

| Commande | Résultat |
| --- | --- |
| `go test -count=1 ./...` | Réussi |
| `go test -race -count=1 ./...` | Réussi |
| `go vet ./...` | Réussi |
| `go build ./...` | Réussi |
| `gofmt -l internal/{app/bilingual_review,app/cli_localization,app/corpus_language,chapter/localized,i18n/cli,i18n/interface,tui/bilingual_review,tui/readable}_test.go` | Aucun fichier signalé |
| `git diff --exit-code HEAD -- data/chapters go.mod go.sum` | Diff vide. Le statut Git confirme le périmètre tests, fixture et docs. |
| `git diff --check HEAD` et contrôle des fichiers non suivis | Réussis |
| `python3 -B -` avec vérification des chemins et des ancres Markdown des sept documents modifiés ou créés | 169 liens locaux validés |

Filtre ciblé, réussi sur dix exécutions. Il couvre la matrice Réviser
avec mélange, les nouveaux diagnostics et les contrôles du catalogue
et du corpus.

```sh
go test -count=10 ./internal/{app,tui,chapter,i18n} \
  -run 'Bilingual|BothLanguage|CatalogueComplete|CatalogCompleteness|CorpusNaturalAnswers|NarrowProgressError|CLIDiagnosticsInBothLanguages'
```

Le build du binaire temporaire et l’aide `train --help` ont réussi.
Le rendu PTY a réussi dans les quatre combinaisons EN/FR et couleur,
avec redimensionnement, défilement et retour à l’écran initial.
La capture PTY a réussi, y compris les signaux, les changements de langue
et la restauration du terminal. Le composant Node reste dans le dossier
temporaire. npm a signalé un avertissement non bloquant sur une clé de
configuration utilisateur.

```sh
render_check_dir="$(mktemp -d)"
go build -o "$render_check_dir/cli-drill" ./cmd/cli-drill
mkdir "$render_check_dir/help-fixture"
XDG_DATA_HOME="$render_check_dir/help-fixture" "$render_check_dir/cli-drill" train --help
npm install --prefix "$render_check_dir/tools" --no-audit --no-fund \
  --ignore-scripts --package-lock=false @xterm/headless@6.0.0
NODE_PATH="$render_check_dir/tools/node_modules" \
  python3 -B testdata/tui_render_pty.py "$render_check_dir/cli-drill" \
  --artifacts "$render_check_dir/frames"
python3 -B testdata/capture_pty.py "$render_check_dir/cli-drill"
```

## Verdict

**Validation automatisée P3.4 réussie et acceptée le 7 décembre 2026.**
Le mainteneur accepte le corpus P3.3 corrigé à `07edd91`, le lot P3.4
et les limites décrites dans ce rapport. Les tests d’intégration et PTY
couvrent les comportements concernés avec le code applicatif de la base.
Le mainteneur juge ces preuves suffisantes pour ce lot, sans nouvelle
recette physique.

Le lot P3.4 reste local, non indexé et non commité, avec `HEAD`, `dev`
et la référence locale `origin/dev` à `dc97f1b`. La clôture de P3 prendra
effet à son intégration par le mainteneur. P4.1 sera la prochaine mission.
[Décision de clôture](DECISIONS.md#cloture-p3).
