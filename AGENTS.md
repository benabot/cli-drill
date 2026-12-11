# AGENTS.md

Consignes communes pour les agents travaillant sur ce dépôt.

## Lecture obligatoire

Avant toute modification, lire :

- [README.md](README.md) pour le logiciel disponible ;
- [AGENTS.md](AGENTS.md), [PROJECT_STATE.md](PROJECT_STATE.md) et [TODO.md](TODO.md) ;
- [docs/SPEC.md](docs/SPEC.md), [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
  et [docs/DECISIONS.md](docs/DECISIONS.md) ;
- [.codex/skills/cli-drill-spec/SKILL.md](.codex/skills/cli-drill-spec/SKILL.md).

Lire les instructions plus proches et éventuels fichiers d'override applicables.
Examiner le code courant avant de décrire un comportement implémenté.

## Direction produit et transition V2

**Clisati — Make your terminal second nature.** La V2 vise l'entraînement par
corpus intégré vérifié, saisie de commandes simulées et capture réelle des
raccourcis compatibles. La [spécification](docs/SPEC.md) définit le périmètre.

P4 et la transition Clisati sont clôturées. Consulter [PROJECT_STATE.md](PROJECT_STATE.md)
pour les travaux intégrés, les limites de validation et la préparation de la distribution.
Distinguer code existant, choix futurs et preuves réellement obtenues.
Le README présente l’entraînement disponible depuis les sources. Sa refonte
publique relève de P6.1. La [charte](docs/BRAND.md) décrit l’identité intégrée.

Ne pas ajouter ni réintroduire scan des dotfiles, détection des outils installés,
parsing utilisateur, génération ou catalogue. Ne pas recréer de configuration
dotfiles, importer automatiquement d'anciens YAML ou anticiper IA/MCP/multi-shell.
Les suppressions Go se feront uniquement dans les tâches explicitement autorisées.

L'abandon de l'introspection ne concerne pas les vérifications techniques du
terminal. Conserver les contrôles nécessaires à la TUI, aux couleurs et à la
capture, et traiter les capacités indisponibles sans les supposer. Le premier
entraînement cible est textuel et immédiatement accessible sans configuration.
Conserver l'identité graphique et réutiliser les composants existants.

P2 est cadrée par la [décision du 8 novembre 2026](docs/DECISIONS.md#2026-11-08--p20--evolution-pedagogique)
et la spécification : commandes Unix, shells, raccourcis du terminal et outils CLI,
sans leçons sur des logiciels graphiques pour leur seule présence sur macOS.
La sélection manuelle des modules tiers et les niveaux par exercice sont
disponibles. L’ordre de séance dépend du mode et de l’ordre pédagogique du
chapitre.
Les préférences pédagogiques restent distinctes de la progression JSON v1.
Elles n’autorisent ni réintroduction du scanner/catalogue, ni import automatique,
ni implémentation hors d'une tâche explicitement consacrée à la sous-phase.

<a id="regles-de-securite"></a>

## Règles de sécurité

- Ne pas lire de secrets ni afficher de variables sensibles.
- Ne pas scanner ou lire `~/.config/secrets`, `~/.ssh`, `~/.gnupg`,
  `~/.config/gh/hosts.yml` ou `~/.config/zed/settings.json`.
- Ne pas exécuter d'alias, fonctions shell utilisateur ou commandes saisies
  pour les exercices. Le simulateur compare du texte.
- Ne pas lancer Docker, Colima, Ollama ou n8n.
- Ne pas modifier un repo dotfiles utilisateur ni `.zshrc`.
- Préserver intégralement les anciennes données utilisateur JSON, YAML et TOML :
  aucune purge, conversion, réécriture ou déplacement automatiques par migration.
  Les entraînements enrichissent la progression sans supprimer ses résultats
  historiques ; `reset --yes` ne doit jamais être une étape implicite.
- Ne pas lire ni modifier les vraies données utilisateur pour tester la migration ;
  utiliser des fixtures synthétiques isolées.
- Ne pas ajouter réseau applicatif nécessaire, télémétrie, compte, sync, IA ou MCP.
- Vérifier le terminal avant usage de la TUI ou du mode brut et restaurer son état
  après capture, interruption ou erreur traitée ; prévoir le mode sans couleur.
- Garder le MVP simple et local. Ne pas ajouter de dépendance ou abstraction
  spéculative pour remplacer les fonctionnalités retirées.

## Structure du projet

Le module Go `github.com/benabot/clisati` est à la racine. Le point d’entrée
est `cmd/clisati/` et la commande publique est `clisati`. Le dépôt est
[benabot/clisati](https://github.com/benabot/clisati), avec le remote SSH
`git@github.com:benabot/clisati.git`.
Le minimum déclaré est Go 1.26.0. Utiliser un correctif maintenu et
consulter la [matrice de compatibilité](docs/COMPATIBILITY.md) pour les
versions testées et les conditions de distribution.
Le code interne vit dans `internal/`, les chapitres intégrés et l'embarquement
dans `data/`, les fixtures dans `testdata/` et la documentation dans `docs/`.
Le périmètre courant comprend `app`, `chapter`, `exercise`, `i18n`,
`progress`, `storage`, `terminalinput`, `tui` et `xdg`.
L'état des retraits et du stockage est décrit dans `PROJECT_STATE.md` ; ne pas
planifier à nouveau un retrait déjà réalisé ni déclarer toute la V2 terminée.
Ne pas créer de répertoires réservés à des intégrations futures.

## État, backlog et documentation

`PROJECT_STATE.md` décrit l'implémentation et la transition ; `TODO.md` porte
le backlog actif. La spécification porte le produit, l'architecture les
frontières techniques et `docs/DECISIONS.md` les décisions datées.
Préserver les anciennes décisions ; ajouter la décision qui les remplace.
Éviter les copies concurrentes ; préférer les liens vers les documents de référence.

Ne pas utiliser `docs/llm/scratch/`, `docs/llm/runs/`,
`docs/llm/transcripts/` ou `docs/llm/context/` comme mémoire durable du projet.
Ces dossiers restent locaux et ignorés par Git. Ne pas publier d'historiques
d'agents sans autorisation explicite.

## Politique de changement et Git

Avant un changement important : résumer l'intention, lister les fichiers,
expliquer les risques et proposer les validations. Préserver les changements
existants ; ne pas faire de reset destructif ou de stash automatique.

Travailler sur la branche préparée par le mainteneur, normalement depuis
`dev` propre et à jour. Une branche porte un objectif cohérent
(`feat/`, `fix/`, `refactor/`, `docs/`, `test/` ou `audit/`).
Réserver `release/` aux besoins de stabilisation identifiés.

<a id="integration-protegee"></a>

### Intégration dans dev sous protections GitHub

Les neuf checks GitHub Actions sont obligatoires sur `dev` et `main`.
L’intégration courante dans `dev` se fait par fast-forward, sans PR obligatoire.

1. Créer une branche temporaire depuis `dev` à jour.
2. Effectuer les modifications et validations locales prévues pour le lot.
3. Faire créer le commit par le mainteneur.
4. Le mainteneur pousse la branche temporaire.
5. Vérifier la réussite des [neuf checks obligatoires](docs/DECISIONS.md#protections-p522)
   sur le SHA exact du commit à intégrer.
6. Le mainteneur intègre ce même SHA dans `dev` par fast-forward.
7. Le mainteneur pousse `dev`.
8. Vérifier la CI, le workflow Snapshot et l’attestation de ses quatre
   archives sur ce SHA dans `dev`.
9. Le mainteneur supprime la branche temporaire distante et locale après
   vérification de son intégration complète et de l’absence de worktree associé,
   sauf raison explicite de la conserver.

Si le SHA à intégrer change, obtenir les neuf checks sur le nouveau SHA
depuis la branche temporaire distante avant de pousser `dev`. Le job
`Attest qualified dev snapshot` s’exécute après le push dans `dev`.

Le mainteneur réserve `main` aux versions stables destinées à la distribution.
Seule une release validée autorise l’intégration de `dev` dans `main`.
Les mises à jour de `main` relèvent exclusivement du mainteneur selon la
politique de travail. GitHub protège les branches permanentes et les tags
de version. L’historique linéaire reste une pratique d’intégration courante,
avec l’exception documentée pour les correctifs urgents.
Toute publication requiert l’autorisation explicite du mainteneur. Le tag
stable SemVer pointe vers le commit exact autorisé de `main`. Un push de
branche ne déclenche aucune release publique. Aucun force push, aucune
réécriture destructive de l’historique, aucun déplacement ni suppression
de tag publié.
Clisati est en prérelease. `v1.0.0-rc.1` est une étape obligatoire,
publiée comme Pre-release GitHub à la convergence de P5.2 et P5.3.
Le tap Homebrew stable évolue lors de la publication de `v1.0.0` en P6.6.
[Politique et correctifs urgents](docs/DECISIONS.md#decision-p50-versionnement) ·
[Protections actives](docs/DECISIONS.md#protections-p522) ·
[Cycle de la première release](docs/DECISIONS.md#cycle-v1) ·
[Publication](TODO.md#p66-publication-officielle).

Laisser les modifications locales non indexées et non commitées.
L’indexation, les commits, les merges et les pushs relèvent du mainteneur.
Une mission documentaire n'autorise pas de refactorisation Go ni de changement
des chapitres, dépendances ou du README hors du périmètre validé.

Après modification, vérifier le résultat et indiquer limites et validations :

- Documentation seule : cohérence, liens, diff, `git diff --check` et périmètre.
- Code Go : tests pertinents, `go test ./...`, `go vet ./...`, contrôle du
  formatage et aide CLI concernée ; ne pas confondre tests et validation terminal réelle.
- Ne pas lancer un formateur réécrivant les sources ou `go mod tidy` dans une
  tâche exclusivement documentaire.

## Politique de validation

- Privilégier les validations automatisées, les tests d’intégration et les
  scénarios PTY reproductibles. Distinguer une simulation ou un rejeu PTY
  d’un essai physique effectivement réalisé et en préciser l’environnement.
- Réserver les essais physiques aux comportements pour lesquels les preuves
  automatisées laissent une incertitude significative. Rejouer un essai
  physique déjà réussi seulement en cas de régression démontrée ou de
  changement susceptible de l’affecter.
- Après la réussite des contrôles automatisés, regrouper les essais manuels
  nécessaires en une seule campagne de trois à cinq scénarios, idéalement
  réalisable en moins de dix minutes. Donner pour chacun la justification,
  les actions et le résultat attendu. Éviter les allers-retours.
- Attribuer et dater les résultats physiques effectivement communiqués.
  Consigner les limites de couverture, même lorsqu’aucun essai
  supplémentaire ne se justifie.

## Agent workflow

### Skills

-   Identify, read and apply the relevant available skills before starting a task.

-   Select skills according to the actual scope and complexity of the task.

-   Use Superpowers when it provides meaningful value, particularly for complex debugging, architecture, planning or implementation.

-   Do not introduce unnecessary workflows for straightforward editorial or documentation changes.


### Documentation

Documentation is part of the definition of done.

At the end of every implementation or corrective task:

-   Update `PROJECT_STATE.md`.

-   Update `TODO.md`.

-   Update the relevant technical documentation when necessary.

-   Record architectural decisions in `docs/DECISIONS.md` when applicable.

-   Distinguish implemented changes, planned work, verified results and remaining limitations.

-   Record the validations actually performed and their results.

-   Clearly identify the next actionable step.


For read-only reviews, report the required documentation updates without modifying files.

Do not consider an implementation task complete until the relevant documentation reflects the actual project state.

### Git and repository ownership

The project maintainer retains control over Git integration and publication.

Agents may inspect the repository, branches, history, status and diffs.

Staging, commits, merges and pushes belong to the maintainer. Routine
integration into `dev` uses fast-forward without mandatory pull requests.
Agents do not rebase or perform destructive Git operations.

Pour la suppression des branches, appliquer la [procédure d’intégration
sous protections](#integration-protegee). Seul le mainteneur supprime les
branches temporaires. Conserver `main`, `dev` et les branches avec des
commits non intégrés.

Preserve existing local changes, untracked files and separate worktrees.

Follow the atomic branching strategy and remain within the assigned scope.

At the end of an implementation task, provide:

-   A summary of changes.

-   Validation results.

-   Updated documentation.

-   Remaining limitations.

-   A proposed commit message.

-   An explicit readiness verdict.


Leave the working tree uncommitted and unstaged for the maintainer's review and integration.
