# P3.3 — Corrections éditoriales EN/FR

**État au 7 décembre 2026.** Le mainteneur a commité le correctif P3.3
à `07edd91`, puis l’a intégré par fast-forward et poussé sur `dev`.
Les règles de collaboration portent la base de P3.4 à `dc97f1b`.
Les résultats ci-dessous retracent la revue et les validations du lot
sur sa branche locale avant cette intégration.

## Base intégrée et origine du lot

La localisation de l’interface et des 13 chapitres a été intégrée et poussée
sur `dev` à `579f0e4`. Le corpus comprend 446 exercices, 99 QCM et 18 captures.
Le correctif `tea.WithAltScreen()` et les preuves de recette physique partielle
sont décrits dans le [rapport Ghostty](P3_LOT4_RENDERING_FIX.md).

Le compte rendu d’audit transmis par le mainteneur indique une relecture
statique EN/FR de tous les titres, descriptions, consignes, explications,
réponses déclarées et QCM, avec priorité aux trois réponses naturelles.
Il a relevé des variantes incorrectement acceptées ou refusées, des QCM
ambigus et des préconditions insuffisamment précises. Aucun changement
n’avait été appliqué pendant cet audit.

Le lot correctif actuel porte sur **26 exercices dans dix YAML et deux
fichiers de tests**. Les documents de suivi actualisés avec ce rapport
s’ajoutent à ce périmètre fonctionnel. Les améliorations purement facultatives
de l’audit restent hors de ce lot.

## Exercices concernés

Les identifiants ci-dessous sont ceux du diff local comparé à `579f0e4`.

| Chapitre | Exercices modifiés | Objet principal |
| --- | --- | --- |
| [01](../data/chapters/01-raccourcis-terminal.yaml) | `ctrl-b-character-left`, `ctrl-f-character-right` | Consignes cohérentes avec l’acceptation des flèches. |
| [05](../data/chapters/05-outils-quotidiens.yaml) | `atuin-search-date-window`, `atuin-cwd-period-failure`, `lazygit-staged-vs-unstaged` | Variantes `--after`, version Atuin et bornes temporelles explicites ; distinction entre modifications indexées et contenu d’un instantané. |
| [06](../data/chapters/06-recherche-fichiers-contenu.yaml) | `rg-count-lines-per-file` | Périmètre du décompte limité aux fichiers avec correspondance. |
| [08](../data/chapters/08-micro.yaml) | `nano-start-forward-search`, `nano-move-line-by-cut-paste`, `micro-open-file`, `micro-save`, `micro-quit`, `micro-replace-literal-dots` | Recherche Nano, distracteur de déplacement, Micro nommé explicitement, combinaisons Ctrl et préconditions de vue/sélection. |
| [09](../data/chapters/09-markdown-glow.yaml) | `markdown-add-section-heading`, `markdown-missing-fence-swallows-heading`, `markdown-select-preview` | Variante ATX, fin d’un bloc non fermé et périmètre de recherche fd. |
| [10](../data/chapters/10-workflows-dotfiles.yaml) | `dotfiles-status-shell`, `git-show-last-commit`, `git-unstage-keep-edit`, `git-show-commit-file-list`, `git-status-two-columns`, `git-stash-inspect-patch` | Désindexation, deux comparaisons de `MM`, fichiers suivis et commits hors fusion. |
| [11](../data/chapters/11-flux-shell.yaml) | `pipefail-head-sigpipe` | Tentative d’écriture dans un tube sans lecteur ; bonne réponse inchangée. |
| [12](../data/chapters/12-fichiers-permissions.yaml) | `missing-directory-search` | Variante anglaise `execute permission`. |
| [13](../data/chapters/13-processus-environnement.yaml) | `inspect-pid`, `wait-specific-child` | Processus zombie et hypothèse d’absence de suspension pendant l’attente. |
| [14](../data/chapters/14-recherche-texte-unix.yaml) | `find-link-type-with-follow` | Variantes `only with -L` et `avec -L`, sans assimiler `-l` à `-L`. |

## Arbitrages et portée des corrections

- Les variantes Atuin utilisent `--after` ; les deux scénarios de dates
  nomment **Atuin 18.24.6** et le fuseau configuré. Le compte rendu de
  correction distingue cette version de 18.0.0, examinée initialement par
  l’audit : l’hypothèse de fuseau n’a donc pas été supprimée indistinctement.
- La consigne Nano vise **GNU nano 9.3** ; `^W` est ajouté à côté de `^F`.
- Pour Micro, les alternatives F2/F4/F10 relevées par l’audit n’ont pas
  conduit à étendre les réponses ou la capture : les consignes demandent
  désormais une combinaison avec Ctrl.
- Les variantes naturelles sont ajoutées dans leur langue. La sensibilité
  des fragments techniques, notamment `-L`, reste préservée.
- Les libellés de certains QCM changent, avec conservation des IDs, de leur
  ordre et de l’identité de la bonne réponse. Les préconditions ou
  explications techniques sont précisées dans les deux langues.

La revue ciblée a confirmé ces choix de correction et relevé trois écarts
de formulation ou de préconditions, corrigés ci-dessous.

Références versionnées associées au compte rendu de correction :
[options Atuin 18.24.6](https://github.com/atuinsh/atuin/blob/v18.24.6/crates/atuin/src/command/client/search.rs#L33-L53),
[documentation de recherche Atuin 18.24.6](https://github.com/atuinsh/atuin/blob/v18.24.6/docs/docs/reference/search.md),
[filtrage Atuin 18.0.0](https://github.com/atuinsh/atuin/blob/v18.0.0/atuin-client/src/database.rs#L458-L474),
[manuel GNU nano 9.3](https://www.nano-editor.org/dist/v9/nano.html),
[raccourcis Micro 2.0.15 sur macOS](https://github.com/micro-editor/micro/blob/v2.0.15/internal/action/defaults_darwin.go#L85-L91)
et [titres ATX CommonMark](https://spec.commonmark.org/0.31.2/#atx-headings).

## Tests modifiés et validations annoncées

[localized_test.go](../internal/chapter/localized_test.go) ajoute
`TestEditorialCorpusCorrections` dans les deux langues. Il couvre notamment :

- les variantes Atuin corrigées et le rejet de leurs anciennes formes `-a` ;
- `Ctrl+W` pour Nano et la variante ATX `## Installation ##` ;
- les réponses naturelles localisées et le rejet de `-l` à la place de `-L` ;
- l’identité, l’ordre et la correction des choix de cinq QCM concernés.

[p25_expansion_test.go](../internal/chapter/p25_expansion_test.go) adapte
uniquement deux anciens libellés attendus, pour `SIGPIPE` et `MM`.

Le compte rendu d’implémentation annonçait les résultats ci-dessous.
Ils avaient été repris lors du suivi documentaire sans nouvelle exécution.
Les résultats de la validation finale figurent dans une section distincte.

| Contrôle | Résultat annoncé |
| --- | --- |
| `go test -count=1 ./...` | PASS |
| `go test -race -count=1 ./...` | PASS |
| `go vet ./...` | PASS |
| Formatage Go et `git diff --check` | PASS |
| Suite de capture PTY sur données jetables | PASS |

Le compte rendu indique que les premiers contrôles de mise en page avaient
signalé des textes trop longs. Les textes concernés ont été raccourcis avant
le résultat final annoncé. Aucun de ces résultats ne constitue un nouvel
essai physique Ghostty.

## Vérifications documentaires du 7 décembre 2026

La lecture du diff et une comparaison textuelle avec la base Git confirment
le périmètre de 26 exercices dans dix chapitres modifiés. Les 13 chapitres,
446 exercices, 99 QCM et 18 captures sont présents. Les identifiants, leur
ordre, les métadonnées pédagogiques, les réponses principales, les listes
d’IDs QCM et les `choice_id` sont inchangés.

Le comparateur général, le code de capture, les préférences, la progression
JSON v1, les dépendances et `tea.WithAltScreen()` ne font pas partie du diff
correctif. Les deux fichiers Go modifiés sont des tests.

Les empreintes des fichiers fonctionnels préexistants et du worktree
documentaire séparé sont contrôlées avant/après la mise à jour. La vérification
documentaire ne lance ni build, ni suite Go, ni scénario PTY.

## Revue ciblée du 7 décembre 2026 et corrections appliquées

Aucun défaut bloquant. Deux constats majeurs touchent trois exercices et
un constat mineur touche un quatrième exercice. La revue a confirmé les
invariants structurels et les bonnes réponses des cinq QCM concernés.

| Gravité | Exercices | Correction appliquée en EN et FR |
| --- | --- | --- |
| Majeur | `atuin-search-date-window`, `atuin-cwd-period-failure` | Rechercher `docker` ou `deploy` dans les entrées enregistrées, avec le mode configuré, flou par défaut. Le scénario avancé précise que le dossier et le code de sortie figurent dans les entrées. |
| Majeur | `micro-replace-literal-dots` | Préciser qu’aucune sélection n’est active et que `ignorecase` est désactivé. Le remplacement de `v1.2` doit préserver `V1.2` et `v1x2`. |
| Mineur | `rg-count-lines-per-file` | Limiter le décompte aux fichiers parcourus par défaut sous `logs` et contenant une correspondance. Compter une fois chaque ligne qui contient `retry`. |

Références des constats. [Mode de recherche Atuin 18.24.6](https://github.com/atuinsh/atuin/blob/v18.24.6/docs/docs/configuration/config.md#search_mode) ·
[Recherche Atuin 18.24.6](https://github.com/atuinsh/atuin/blob/v18.24.6/crates/atuin-client/src/database.rs#L773-L816) ·
[Réglages Micro 2.0.15](https://github.com/micro-editor/micro/blob/v2.0.15/internal/config/settings.go#L73) ·
[Remplacement Micro 2.0.15](https://github.com/micro-editor/micro/blob/v2.0.15/internal/action/command.go#L1015-L1045) ·
[Filtrage ripgrep 16.0.0](https://github.com/BurntSushi/ripgrep/blob/16.0.0/crates/core/flags/doc/template.rg.1)

Les réponses principales et les variantes validées sont conservées. Les
tests existants couvrent le contrat de correction, et les retouches de cette
étape portent uniquement sur les consignes des quatre exercices.

## Validation automatisée finale du lot local

Contrôles exécutés le 7 décembre 2026 sur macOS arm64 avec Go 1.27.4.

| Commande ou contrôle exécuté | Résultat |
| --- | --- |
| `go test -count=1 ./...` | Réussi |
| `go test -race -count=1 ./...` | Réussi |
| `go vet ./...` | Réussi |
| `go build ./...` | Réussi |
| `gofmt -l internal/chapter/localized_test.go internal/chapter/p25_expansion_test.go` | Aucun fichier signalé |
| `git diff --check HEAD` | Réussi |
| `go test -count=1 -v ./internal/chapter -run 'Test(LoadBilingualChapter\|BilingualChoiceIdentityAndCompleteness\|EmbeddedCorpusHasBothLanguageProjections\|CorpusNaturalAnswersUseTheSelectedLanguage\|EditorialCorpusCorrections\|P25Milestone[12]Exercises)$'` | Réussi. Chargement bilingue, variantes admises et refusées, distinction `-L` et `-l`, ordre et bonnes réponses des cinq QCM. |
| `ruby -rpsych -ropen3 -` avec comparaison YAML à `git show HEAD:<chemin>` | Réussi. 13 chapitres, 446 exercices, 99 QCM, trois réponses naturelles localisées et 18 captures. Identifiants, ordre, métadonnées et réponses principales conservés. Toujours 26 exercices modifiés. |
| `go build -o "$render_check_dir/cli-drill" ./cmd/cli-drill`, puis aide `prefs --help` avec un `XDG_DATA_HOME` temporaire | Réussi. Option `--language` présente. |
| `npm install --prefix "$render_check_dir/tools" --no-audit --no-fund --ignore-scripts --package-lock=false @xterm/headless@6.0.0` | Composant de test installé dans le dossier temporaire. |
| `NODE_PATH="$render_check_dir/tools/node_modules" python3 -B testdata/tui_render_pty.py "$render_check_dir/cli-drill" --artifacts "$render_check_dir/frames"` | Quatre variantes réussies. EN et FR, avec et sans couleurs. Redimensionnement, défilement du feedback et restauration du terminal contrôlés. |
| `python3 -B testdata/capture_pty.py "$render_check_dir/cli-drill"` | Réussi sur données jetables. Capture, signaux, restauration du terminal, préférences bilingues et progression synthétique préservée. |

Le diff supplémentaire, comparé au checkout avant intervention, se limite
aux consignes autorisées et aux cinq documents de suivi. Les suites PTY
suivent la [procédure du lot 4](P3_LOT4_RENDERING_FIX.md#non-régression-reproductible).
Le contrôle des chemins et des ancres Markdown a validé 125 liens internes
dans les cinq documents de suivi.

## Limites et statut

La variante `## Installation ##` est un titre ATX de niveau 2 valide.
Le comparateur retire les espaces aux extrémités, comme avant ce lot. Il
peut ainsi admettre cette variante précédée de quatre espaces, alors qu’une
telle ligne isolée peut être interprétée comme du code indenté par
CommonMark. Cette limite préexistante reste hors du lot. [CommonMark ATX](https://spec.commonmark.org/0.31.2/#atx-headings)

Les preuves physiques restent celles communiquées par le mainteneur dans
Ghostty. Elles ne couvrent pas les QCM ni les trois réponses naturelles.
La campagne manuelle est arrêtée. Aucune validation native Linux/BSD n’a
été réalisée ici. [Résultats physiques](P3_LOT4_RENDERING_FIX.md#recette-physique-partielle-du-corpus-p33)

Le lot correctif est publié sur `dev`. Le 7 décembre, le mainteneur a
accepté le corpus bilingue P3.3 et ses limites documentées. La validation
bilingue de la version candidate est consignée dans le [rapport P3.4](P34_BILINGUAL_VALIDATION.md).
