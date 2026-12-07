# P4.1 — Nettoyage des références V1

Le 7 décembre 2026, `fix/p41-legacy-references` part d’un arbre propre et
d’un index vide. `HEAD`, `dev` et la référence locale `origin/dev` pointent
vers `93e576005ca2d6508fc128efd817c14c4cafd4e0`. Ce commit intègre P3.4,
publié par le mainteneur. Le lot P4.1 est local et non indexé. Le worktree
ShellReflex est hors périmètre. [État du projet](../PROJECT_STATE.md).

## Inventaire et corrections

La recherche a couvert `cmd/`, `internal/`, `data/`, `testdata/`, le README
et les documents actifs de `docs/`. L’inventaire tient compte des usages
des chaînes dans Cobra, la CLI et la TUI.

| Catégorie | Résultat |
| --- | --- |
| Références publiques actives | Le descriptif de Git essentiel citait les anciens workflows de dotfiles et la conservation de sa clé. Il décrit désormais le dépôt simulé, l’arbre de travail, l’index, l’historique et les branches en EN/FR. Le diagnostic CLI « Modules manquants » demande désormais d’activer tous les modules d’un groupe dans les préférences. Il garde les deux paramètres, les noms de modules et l’exemple avec `cli-drill prefs --enable`. La spécification et l’architecture datent les retraits P0, décrivent les préférences et renvoient à la politique Git et au format bilingue actuels. [Chapitre](../data/chapters/10-workflows-dotfiles.yaml) · [Messages](../internal/i18n/cli.go) · [Spécification](SPEC.md) · [Architecture](ARCHITECTURE.md) |
| Usages techniques légitimes | Le catalogue i18n, les contrôles du terminal, la génération des scripts de complétion, les diagnostics de compatibilité et le vocabulaire shell ou Git gardent leur sens actuel. Les aides Cobra présentent l’entraînement et les commandes disponibles. [Catalogue](../internal/i18n/catalog.go) · [Commandes et aides](../internal/app/cli_localization.go) |
| Identifiants persistants | `10-workflows-dotfiles`, son nom de fichier et `dotfiles-status-shell` restent utilisés pour la progression. Le titre reste **Git Essentials** / **Git essentiel**. Les clés `chapter-id/item-id`, les choix QCM, les réponses, l’ordre, les niveaux, les modules et le stockage restent identiques. |
| Historique | Les décisions, audits, rapports de migration et de recette ainsi que les fixtures V1 sont conservés. Les tests de rejet couvrent les six commandes retirées et `--config`. Le diagnostic du README de novembre dans la feuille de route porte sur un instantané daté. [Décisions](DECISIONS.md) · [Fixtures](../testdata/README.md) · [Tests de rejet](../internal/app/surface_test.go) · [Feuille de route](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md#diagnostic-issu-du-fichier-readme-examiné) |
| Documentation avant publication | Le README du checkout présente déjà l’entraînement local, le démarrage depuis les sources et les commandes disponibles. Les instructions V1 mentionnées dans le cadrage concernent l’ancien README. Les écarts de présentation et les travaux de publication figurent ci-dessous. [README](../README.md) |

## Validations

macOS 27.2.1 arm64, Go 1.27.4. Les contrôles applicatifs ont utilisé des
préférences et des répertoires de données synthétiques isolés.

| Contrôle exécuté | Résultat |
| --- | --- |
| `go test ./...`, `go vet ./...`, `go build ./...` | Réussis. |
| `go test -count=1 ./internal/{app,chapter,i18n,tui} -run 'CLICatalog\|InterfaceCatalogue\|Help\|MissingModules\|Bilingual\|V2Corpus\|V2Metadata\|V2HistoricalKey\|EmbeddedCorpus\|RemovedInterface\|CorpusLanguage\|ChaptersKeepDescription'` | Réussi dans les quatre packages. Couverture des catalogues et interpolations, des aides et diagnostics, du rejet des anciens appels, de la fiche TUI, de la structure bilingue et des clés historiques. |
| `go build -o "$p41_cli_dir/cli-drill" ./cmd/cli-drill` et assertions `python3 -B -` | Réussis. Douze pages d’aide par langue, commandes et options vérifiées, dont `help`, `completion` et ses quatre shells. Les sept anciens appels sont rejetés dans chaque langue. Le diagnostic EN/FR conserve `fd + fzf`, `rg` et `cli-drill prefs --enable fd`. Le diagnostic de démarrage sans TTY indique `cli-drill train`. Le titre Git et sa clé figurent dans `chapters`. Les fichiers synthétiques gardent leurs octets. |
| Comparaison octet par octet du corpus avec `git show HEAD:<chemin>` et contrôle du diff | Seuls les deux descriptifs de chapitre diffèrent. Structure, ordre, réponses, identifiants et fixtures préservés. Les tests confirment 13 chapitres, 446 exercices, 99 QCM, 18 captures et les trois réponses naturelles localisées. `tea.WithAltScreen()` est toujours présent. |
| `gofmt -l internal/i18n/cli.go`, `git diff --check HEAD`, contrôle des liens locaux et de l’index | Aucun fichier Go à reformater. Diff vérifié, y compris le rapport non suivi, 147 liens locaux contrôlés dans six documents et index vide. |

L’essai du binaire couvre des sorties textuelles. Les tests TUI existants
couvrent la fiche et ses contraintes de rendu. Le lot ne touche qu’aux textes
et ne justifie pas de relancer les campagnes race, PTY ou Ghostty de P3.
Aucun essai physique, Linux ou BSD n’a été réalisé pour P4.1.

## Travaux reportés

- **P4.2** Vérifier les aides, options, libellés, exemples, chiffres et limites
  d’environnement sur la version candidate EN/FR. Harmoniser le README, la
  spécification et les guides alors disponibles avec le binaire vérifié.
- **P6** Préparer le README anglais et `README.fr.md`, actualiser les exemples
  depuis les sources et le parcours de démarrage selon l’installation validée
  en P5, et orienter vers les preuves de validation pertinentes pour le public.
  Préparer les démonstrations et le Wiki bilingue sur la version candidate.
  Conserver la bannière et l’identité visuelle. [Backlog P6](../TODO.md#p6--readme-wiki-et-lancement-github).

**Verdict.** Prêt pour acceptation et commit par le mainteneur.
