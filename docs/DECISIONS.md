# Decisions

## 2026-06-06 — Root Go Module

The Go module lives at the repository root. The executable entrypoint is
`cmd/cli-drill/`, internal packages live under `internal/`, default chapters
live under `data/chapters/`, and fixtures live under `testdata/`.

This supports the target installation command:

```bash
go install github.com/benabot/cli-drill/cmd/cli-drill@latest
```

## 2026-06-06 — Static MVP

The MVP is intentionally static and local:

- ZSH only.
- No AI.
- No MCP implementation.
- No telemetry.
- No network access.
- No execution of user aliases, functions or shell commands.

The shell simulator compares accepted answers only.

## 2026-06-06 — Editable Chapters

Generated and default lessons use YAML chapters. Generation should remain
transparent and editable rather than opaque or magical.

## 2026-06-06 — Catalog Cleanup P1

Catalog entries are deduplicated by `(type, id)`. Duplicate entries merge
sources and tags while keeping the first command/name as the canonical display
value.

Markdown headings are filtered before becoming concepts. Single-word or generic
headings are not enough to create training material.

Absolute configured scan paths are rejected by default when they point outside
`dotfiles_path`. A future explicit allowlist can relax this without changing the
default safe behavior.

## 2026-06-06 — CLI UX P2.1

The CLI stays minimal and file-based. `scan` supports summary and type-filtered
views without storing scan state. `directory`, `search` and `show` keep using
the active catalog source selected by config presence.

When no config exists, `directory` and `search` use embedded chapters. `show`
may fall back to the default scan paths for direct lookup, which keeps audit
commands like `show tool-rg` useful without introducing scan storage.

List-style output is stable and tabular: `type`, `id`, `name`, `summary`.
Detailed output from `show` includes source and tags when present.

`init --print` prints the default TOML config without writing to disk.

## 2026-06-06 — Default Training Chapters P2.2

Default chapters are short, topic-separated YAML drills intended for daily
terminal practice. They favor realistic macOS/ZSH power-user workflows while
remaining static and non-executing.

Exercises may reference detected aliases and functions when they are present in
the catalog. Generic concepts stay explicit as concepts or workflows rather
than pretending to be user-specific shell definitions.

The embedded chapter set now covers terminal shortcuts, navigation, aliases,
functions, daily tools, search, reading/preview, Micro, Markdown and dotfiles
workflows with a mix of `free-answer`, `multiple-choice`, `scenario` and
`simple-shell-sim` exercises.

## 2026-06-06 — Raw Shortcut Training P2.4/P2.4b/P2.4c

Shortcut drills use raw key capture through `key-sequence`; text answers remain
for other exercise types.

Only `key-sequence` exercises enter raw terminal mode. The training loop
restores the terminal state with `defer` after each captured key, maps control
bytes to canonical `Ctrl+<letter>` notation and treats `Esc` or `Ctrl+C` as a
clean session exit.

`key-sequence` uses raw key capture with a lightweight command bar, not a full
TUI. After each captured answer, `Enter` advances, `r` retries the same
exercise, and `Esc` or `Ctrl+C` quits cleanly.

The command bar is intentionally contextual. Correct answers only offer next or
quit. Missed answers offer next, retry or solution. `key-sequence` uses a
lightweight drill loop with session review for missed shortcuts; the review
list is in-memory only and does not add persistent storage.

## 2026-08-08 — TUI Text Input Shortcuts

TUI footers are selected by interaction context. While typing a free-text
answer, global single-key shortcuts are disabled so every printable key reaches
the text input. `Enter` submits, `Esc` returns to the chapter detail, and
`Ctrl+C` quits the TUI.

List-based screens hide the built-in Bubbles help when cli-drill renders its
centralized contextual footer. Home, Chapters and Directory therefore show one
footer source without changing their existing navigation shortcuts.

## 2026-08-09 — TUI Chapter Completion

Text chapter completion uses a session-only summary. It shows the score and
available missed answers without changing persistent scoring. Retry restarts
the chapter and is offered only when the completed session has misses. `g`
returns Home from that summary; a session without misses returns Home directly.

<a id="2026-11-07--cli-drill-v2--corpus-integre-et-retrait-des-dotfiles"></a>

## 2026-11-07 — CLI-Drill V2 : corpus intégré et retrait des dotfiles

**Statut : décision produit validée ; migration fonctionnelle non réalisée.**
La présente livraison modifie la conception et le backlog, sans changement Go,
YAML pédagogique, dépendance, README public ou donnée utilisateur.

### Contexte et motivation

La V1 transforme des dotfiles en catalogue puis en leçons. Ce pipeline ajoute
configuration, parsing, filtrage de chemins, choix de sources et génération,
sans garantir la qualité pédagogique : un nom de fonction ou une mention
d'outil ne suffisent pas à produire une question discriminante.
Il lie aussi les leçons à des alias et workflows personnels.

L'objectif devient **CLI-Drill — Learn the terminal by doing.** La valeur
principale est l'entraînement : saisir des commandes, pratiquer les raccourcis,
comprendre ses erreurs et mémoriser par des sessions courtes répétables.
Un corpus intégré écrit et vérifié permet de concentrer l'effort sur cette valeur,
de commencer sans configuration et de fonctionner sans outils tiers installés.

### Décision

- Conserver Go, Cobra, Bubble Tea, Bubbles, Lip Gloss, l'identité graphique,
  les chapitres YAML intégrés, les exercices et la progression JSON locale.
- Maintenir comme activités centrales la saisie de commandes simulées sans
  exécution et la capture réelle des raccourcis compatibles avec le terminal.
- Organiser le corpus en Unix & Shell Fundamentals, Keyboard Shortcuts et
  Modern CLI & macOS, avec contexte de portabilité et préconditions explicites.
- Retirer scan des dotfiles, détection d'outils installés, parsing utilisateur,
  génération, catalogue, TOML dotfiles et leurs commandes/écrans/options.
- Conserver `chapters`, `train`, `stats`, `reset --yes` et `--progress`.
- Utiliser exclusivement le corpus intégré ; arrêter le chargement automatique
  des anciens YAML utilisateur, sans ajout d'import personnalisé dans ce MVP.
- Conserver les moteurs textuel et clavier dédié, les packages nécessaires et
  les composants réutilisables ; aucun nouveau framework ou moteur universel.

### Données et compatibilité

Préserver intégralement les anciennes données utilisateur : progression JSON,
chapitres YAML et configuration TOML. Le retrait de leur usage n'autorise aucun
nettoyage, déplacement, conversion ou réécriture automatique. Le premier
lancement V2 et les consultations ne déclenchent aucune migration écrite.

La progression garde son chemin, son schéma version 1, ses champs et ses clés
`chapter-id/item-id`. Les entraînements peuvent l'enrichir, sans purger les
anciens résultats. Conserver un identifiant si l'apprentissage reste identique ;
utiliser une nouvelle clé pour un contenu différent. Les indicateurs du corpus
actif filtrent les identifiants présents sans modifier le stockage historique.

Une progression invalide ou non prise en charge ne doit jamais être remplacée
silencieusement par un état vide. Prévoir sauvegarde atomique et erreurs visibles.
`reset --yes` demeure une suppression explicitement demandée, jamais une étape
implicite de mise à niveau.

### Terminal et sécurité

L'introspection abandonnée désigne le scan des dotfiles et la détection des
outils installés. Les vérifications techniques de TUI, TTY, dimensions,
couleurs et capture clavier restent nécessaires. Conserver notamment les usages
appropriés de `x/term`, `TERM` et `NO_COLOR` sans inventorier l'environnement
personnel ni afficher de variables sensibles.

Le premier chapitre cible sera textuel, sans configuration et sans capture
brute imposée. Vérifier les capacités avant activation de la TUI ou de la capture,
traiter leurs erreurs et guider vers une CLI textuelle sans couleur lorsque
nécessaire. Ne pas promettre la capture de toute combinaison macOS et ne pas
créditer une capture indisponible.

Les autres interdictions de sécurité demeurent : pas de lecture de secrets,
exécution des commandes entraînées, modification des dotfiles, télémétrie,
réseau applicatif nécessaire, IA ou MCP.

### Compromis et décisions remplacées

Accepter la perte de personnalisation automatique et la rupture des commandes
retirées ; conserver les données ne signifie pas conserver ces fonctionnalités.
Le corpus demande une maintenance éditoriale et doit distinguer portable,
BSD/macOS, GNU/Linux et outils tiers. Viser cinq à dix minutes par chapitre,
sans minuteur, aléatoire, préférences multiples ou reprise persistante au curseur.

Cette décision remplace, pour les travaux actifs, le pipeline dotfiles, le
catalogue, le TOML et les orientations de génération des décisions du
6 juin 2026, dont Catalog Cleanup P1, CLI UX P2.1 et la référence aux éléments
personnels dans Default Training Chapters P2.2. Editable Chapters reste valable
pour l'édition des sources intégrées, sans génération ni surcharge utilisateur.
La restriction ZSH comme format de scan disparaît ; ZSH sous macOS reste un
contexte pédagogique de référence, sans architecture multi-shell à anticiper.
La persistance textuelle TUI attendue en V2 remplace la limite historique de
bilan de session seul décrite le 9 août 2026. Les décisions de module racine,
fonctionnement local, saisie contextuelle et moteur clavier dédié restent utiles.
Aucun texte historique ci-dessus n'est supprimé ni réécrit.

La [spécification V2](SPEC.md), l'[architecture cible](ARCHITECTURE.md),
l'[état actuel](../PROJECT_STATE.md) et le [backlog](../TODO.md) distinguent
la décision de sa réalisation. Le README sera actualisé après migration.


<a id="2026-11-08--p20--evolution-pedagogique"></a>

## 2026-11-08 — P2.0 : évolution de la feuille de route pédagogique

**Statut : décisions produit fournies après validation de l'audit pédagogique
des 68 exercices ; cadrage documentaire approuvé le 8 novembre 2026,
implémentation P2 non réalisée.**
La demande du 8 novembre 2026 constitue la référence de cette validation ;
cette mission ne refait ni l'audit pédagogique ni une revue exhaustive de P1.
La base vérifiée est `dev` à `ef9b0a5`, avec P1 terminée et validée.
La validation de finalisation du 8 novembre 2026 autorise le commit documentaire,
l'intégration par fast-forward dans `dev` et la publication de `origin/dev`, en
conservant `docs/p2-roadmap`. Elle ne vaut pas validation fonctionnelle P2 et
n'autorise aucune implémentation P2.1.

### Ce qui change par rapport à la décision du 7 novembre

- Le périmètre explicite est commandes Unix, shells, raccourcis du terminal
  et outils CLI. La famille Modern CLI & macOS ne couvre pas les logiciels
  graphiques pour leur seule présence sur macOS ; leurs questions héritées
  devront sortir du corpus actif. Le cas `Marked 2` reporté par P1.3 est traité
  éditorialement, sans assouplissement global des réponses de workflow.
- La personnalisation manuelle devient un objectif P2 : socle Unix toujours
  disponible, modules tiers activables individuellement, même sans installation.
  Aucun scan, lecture de dotfiles, ancien scanner ou catalogue ne revient.
- Le corpus court est un premier lot, suivi d'une cible indicative de 100 à
  120 exercices au total dans les trois familles. Commandes saisies, scénarios
  autonomes et captures compatibles priment sur la répétition de noms d'outils.
- Beginner, Intermediate et Advanced qualifient chaque exercice. Le niveau
  d'une séance peut être choisi au lancement, notamment depuis une fiche chapitre.
  Les YAML historiques sans difficulté restent lisibles sans conversion.
- L'ordre aléatoire devient prévu pour chaque nouvelle séance ordinaire et
  les révisions. L'apprentissage initial suit un ordre guidé lorsqu'il est
  nécessaire. Filtrer avant de mélanger, conserver l'ordre pendant la séance
  et présenter une fois chaque exercice éligible dans le parcours initial.
  Les retries volontaires restent de nouvelles tentatives légitimes selon P1.2.

Ces choix remplacent les exclusions de l'aléatoire et des préférences
pédagogiques minimales du 7 novembre. Ils ne rétablissent ni la personnalisation
automatique ni les autres préférences différées. Les décisions historiques
ci-dessus sont conservées comme historique, y compris leurs anciens libellés P2 V1.

### Choix de conception minimaux retenus pour le cadrage

La demande fixe les objectifs ; les précisions suivantes constituent le contrat
minimal retenu dans P2.0, sans prétendre décrire le logiciel actuel :

- YAML additif : `difficulty` et `tools` sur l'exercice, `family` et
  `learning_order` sur le chapitre. Niveau absent : Beginner en mémoire ;
  ordre absent : guidé par prudence. Les sources révisées déclareront ces valeurs.
  Les préconditions de portabilité restent textuelles, sans nouveau schéma complexe.
- Par défaut, aucun module tiers activé et niveau Beginner. Le filtre de niveau
  est exact ; un exercice multi-outils exige tous ses modules. Aucun résultat
  n'entraîne une activation ou un changement automatique de niveau.
- Préférences locales facultatives dans un futur `preferences.json`, distinct
  du JSON de progression : version propre, outils activés et niveau par défaut.
  Écriture uniquement sur enregistrement explicite, défauts en mémoire sinon,
  erreurs visibles et aucune réparation automatique d'un fichier invalide.
  Les chemins et cas d'erreur sont définis dans la spécification.
- Ordre et options ponctuelles de séance en mémoire ; aucun marqueur de première
  séance, graine persistante ou curseur. Sur un chapitre guidé, proposer Apprendre
  par défaut et laisser choisir Réviser explicitement. Deux permutations
  successives peuvent être identiques ; le mélange n'est pas une promesse d'alternance.

### Garanties maintenues et limites

Le JSON de progression reste en version 1, mêmes champs, chemins, clés et
compteurs, avec `progress.RecordAnswer` et les protections de stockage P1.
Ni module, ni difficulté, ni ordre n'est stocké dans la progression. Les acquis
sont projetés sur le corpus sélectionné sans effacer les résultats historiques.
Déplacer un exercice vers une autre famille n'autorise pas à changer sa clé
`chapter-id/item-id`. Un nouvel apprentissage reçoit une nouvelle clé.
Les anciens JSON, YAML et TOML ne sont ni purgés, ni déplacés, ni convertis
par migration ; les YAML utilisateur ne sont toujours pas chargés automatiquement.

Conserver les deux moteurs, les six packages, Go/Cobra/Bubble Tea, l'identité
visuelle, le fonctionnement local hors ligne, les contrôles terminal et
l'interdiction d'exécuter les réponses. La capture indisponible ne donne aucun
acquis fictif. Aucun moteur adaptatif, répétition espacée, base de données,
framework de configuration ou nouvelle dépendance spéculative n'est prévu.
Les limites P1 de concurrence et de durabilité restent inchangées.

La [spécification](SPEC.md) est la référence des contrats ; le
[backlog](../TODO.md#p2--feuille-de-route-pedagogique) définit l'ordre des
sous-phases et leurs critères. L'[architecture](ARCHITECTURE.md) précise leur
répartition minimale ; l'[état courant](../PROJECT_STATE.md) distingue cadrage
P2.0 et fonctions réellement disponibles. Aucun Go, YAML, README ou fichier
utilisateur/configuration n'est modifié par cette mission.

## 2026-11-10 — P3, choix de langue français/anglais

Le choix de langue rejoint le [backlog P3](../TODO.md#p3--internationalisation-fren)
après P2.6. Les libellés traduits se rattachent aux mêmes exercices et les clés
restent indépendantes de la langue. P3 décidera de la stratégie de localisation,
du défaut et de l'évolution des préférences.

## 2026-11-11 — P2.5, recentrage sur la pratique du terminal

Le parcours envisagé « Shell Scripting POSIX puis Bash approfondi » est
abandonné. P2.5 privilégie les commandes indispensables, leur composition
et les diagnostics utiles au terminal. Une construction shell courte est
pertinente si elle sert directement une tâche interactive. Les usages
quotidiens de `grep`, `find`, `sed` et `awk` restent au programme.

Le volume et la répartition par niveau suivent les compétences à acquérir.
Tout nouveau chapitre requiert une validation explicite de son périmètre.
Les vagues d'outils CLI modernes et les phases P2.6 et P3 restent prévues.
[Spécification](SPEC.md) · [Référentiel P2.5](CURRICULUM.md#enrichissement-par-lots)

## 2026-11-11 — P2.6, lots courts et progression

Les séances ordinaires sont découpées en lots de six. Apprendre part des
exercices non acquis, Réviser tire parmi tous les éligibles et le parcours
intégral reste explicite. La visite et ses erreurs restent en mémoire. Le
JSON v1 garde ses clés, son schéma et son contrat à un seul écrivain.
L'absence de fichier de préférences active Git par défaut. Les choix
enregistrés restent prioritaires.
[Parcours utilisateur](SPEC.md#4-parcours-utilisateur)

<a id="p30-politique-linguistique-et-lancement"></a>

## 2026-11-12 — P3.0, politique linguistique et lancement public

Le mainteneur valide la politique linguistique et les objectifs de la première
version publique. P2.6 est clôturée sur `dev` à `91efab0` après la
[recette macOS avec Ghostty](P26_FINAL_ACCEPTANCE.md). P3.0 formalise la suite
dans les documents de référence. Les travaux P3.1 à P6 restent à réaliser.

### Langues et données

CLI-Drill prendra en charge l'anglais (`en`) et le français (`fr`). L'anglais
sera le défaut universel, y compris pour les installations existantes dont
le fichier de préférences valide ne contient pas de langue. Le démarrage
reste direct, sans détection régionale ni étape obligatoire de sélection.
Le choix explicite dans les préférences CLI ou TUI persiste après relance.
Cette décision clôt la question du défaut laissée ouverte le 10 novembre
et remplace l'hypothèse du français par défaut du backlog.

Le champ logique `language` est facultatif. L'absence de fichier ou de champ
donne `en` en mémoire, sans écriture. Une valeur explicite invalide donne un
diagnostic visible, sans réparation ni écrasement automatiques. Une
consultation est en lecture seule. Le choix enregistré préserve les modules
activés et la difficulté par défaut.

Le corpus garde une seule identité pédagogique. La progression conserve
son schéma JSON v1 et ses clés `chapter-id/item-id`. Changer de langue
préserve acquis, scores, tentatives et historique, sans migration.
La [spécification P3](SPEC.md#politique-linguistique-p3) fixe la couverture
des interfaces et des 446 exercices, l'équivalence des réponses et
l'intégrité des commandes et des raccourcis.

### Travaux et conditions de lancement

La [roadmap de travail du 10 novembre](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md)
reste la référence du cadrage éditorial et de distribution. Le
[backlog](../TODO.md#lancement-public-p3-p6) en décline les lots selon les
décisions du 12 novembre.

- **P3** localisera les deux interfaces et tout le corpus. **P4** assainira les
  références publiques à la V1, avec un nettoyage éditorial préalable à P3.3
  et une revue finale sur la version candidate. Les identifiants persistants
  et les archives restent préservés.
- **P5** préparera GitHub Releases, GoReleaser, GitHub Actions, les archives
  macOS et Linux sur ARM64 et AMD64, le tap Homebrew et la vérification de
  l'installation Go distante. Les paquets Debian constituent un complément.
  La licence doit être choisie avant toute diffusion officielle. La
  compatibilité annoncée repose sur une validation native des cibles.
- **P6** livrera les README anglais et français, le Wiki utilisateur bilingue,
  les démonstrations réelles avec CleanShot X et la présentation GitHub.
  La documentation utilisateur EN/FR complète fait partie du lancement.
  La communication intervient une fois l'installation et l'essai vérifiés.

Le choix de licence, l'audit V1, l'architecture de localisation,
l'inventaire des textes et la matrice de distribution peuvent avancer
en parallèle.
La traduction, la préparation des packages et les structures du README, du
Wiki et des démonstrations peuvent ensuite progresser selon leurs dépendances
propres. La sortie publique bilingue exige la validation P3, la revue finale
P4, les artefacts testés P5 et une documentation P6 fidèle à cette version,
avec licence et informations de contribution. La publication et les annonces
nécessitent l'autorisation explicite du mainteneur.

### Arbitrages ouverts

- P3.1 doit choisir les ressources de traduction, leurs interfaces d'accès
  et le schéma de préférences, selon la
  [décision du 13 novembre](#p30-compatibilite-des-preferences-en-pre-release).
- Choisir la licence, les versions minimales, la matrice de support native,
  la formule ou le Cask Homebrew et les contrôles de sécurité qui bloqueront
  une publication. L'étendue des paquets Debian reste à préciser.
- Définir les parcours précis des captures, le découpage des premières
  pages du Wiki et les moyens de recueillir les retours d'usage.
- Une bêta technique auprès de testeurs permettrait d'éprouver les
  installations et les parcours sur davantage de machines. Elle suppose
  un cycle de distribution, de retours et de corrections avant la sortie.
  Une sortie publique unique concentre la préparation sur une version et
  reporte les retours externes après publication. Le choix reste ouvert.

<a id="p30-compatibilite-des-preferences-en-pre-release"></a>

## 2026-11-13 — P3.0, compatibilité des préférences en pré-release

CLI-Drill est en pré-release et n'a pas d'utilisateurs externes. Aucune
garantie de rétrogradation vers un ancien binaire n'est exigée. Cette
décision clôt la question de la rétrogradation pour P3.1.

La langue sera enregistrée dans le fichier existant `preferences.json`,
sans fichier dédié. P3.1 comparera une
extension de la version 1 à un passage en version 2. Une version 2 est
possible si elle est techniquement justifiée. Le choix doit privilégier
un chargement et un enregistrement simples.

À la mise à niveau, la nouvelle version doit lire les préférences valides
existantes et conserver les modules activés et la difficulté par défaut.
Au lancement et à la consultation, elle applique les défauts en mémoire,
sans migration ni réécriture implicite. Seul un enregistrement explicite
peut mettre à jour le fichier. Un fichier illisible ou invalide donne lieu
à un diagnostic et reste intact. Aucune réinitialisation silencieuse.

Le [contrat linguistique du 12 novembre](SPEC.md#politique-linguistique-p3)
s'applique. La progression reste intégralement en JSON v1, avec les mêmes
identifiants, acquis, tentatives, scores et historiques. Changer de langue
ne déclenche aucune écriture de la progression.

<a id="p31-decisions-linguistiques"></a>

## 2026-11-13 — P3.1, décisions linguistiques

Le mainteneur fixe trois critères de conception. Pour l’utilisateur,
l’installation et le premier entraînement restent simples et le choix de
langue est accessible. Pour l’implémentation, réutiliser les packages et les
comparateurs existants avec le minimum de code supplémentaire. Pour la
maintenance, faciliter la relecture des exercices et des traductions et
réduire les éléments à synchroniser.

L’anglais est le défaut universel et la référence technique du projet.
Le choix explicite `en` ou `fr` est indépendant des réglages régionaux
et le premier lancement est direct. Conserver la forme usuelle des
commandes, options, identifiants, syntaxes et valeurs techniques. Rédiger
les explications françaises dans une langue naturelle et précise.

Privilégier le champ facultatif `language` dans `preferences.json` v1.
Un passage en v2 exige un problème technique concret. L’absence du champ
donne `en` en mémoire et une valeur invalide donne lieu à un diagnostic
sans réparation automatique. Le choix explicite conserve les modules et
la difficulté. Les garanties de lecture seule, de mise à niveau et de
progression JSON v1 de la décision précédente s’appliquent. Dans la TUI,
appliquer la langue après sauvegarde réussie, sans redémarrage et hors
exercice en cours.

La **politique A de correction** accepte les réponses naturelles de la
langue sélectionnée et les variantes techniques communes. Un synonyme
d’une autre langue doit être déclaré et justifié. Les règles de comparaison
des commandes et des raccourcis sont conservées. Les identifiants de
chapitre et d’exercice restent stables. Chaque choix QCM a une identité
indépendante de son libellé. Les actions TUI et le résultat d’une correction
sont aussi indépendants du texte affiché.

Le format YAML reste soumis à l’approbation du mainteneur. La syntaxe CLI
de sélection de langue reste à préciser.
[Comparaison expérimentale P3.1](P31_I18N_ARCHITECTURE_AUDIT.md#p31-comparaison-experimentale)

<a id="cloture-p3"></a>

## 2026-12-07 — Acceptation et clôture de P3

Le mainteneur accepte le corpus pédagogique bilingue P3.3, dont le
correctif éditorial `07edd91` est déjà intégré à `dev`, ainsi que le lot
de validation automatisée P3.4 et les limites consignées dans son rapport.
Les preuves d’intégration et PTY suffisent pour ce lot. Aucune nouvelle
recette physique n’est nécessaire.

La clôture de P3 prendra effet à l’intégration de P3.4 par le mainteneur.
Le nettoyage P4.1 sera la prochaine mission après cette intégration.
[Rapport P3.4](P34_BILINGUAL_VALIDATION.md#verdict) ·
[Backlog](../TODO.md#p4--nettoyage-des-références-v1)

## 2026-12-10 — Reconnaître la progression avant sa suppression

Réserver `reset --yes` aux fichiers réguliers à lien unique dont le contenu
identifie une progression CLI-Drill v1. Appliquer le même contrôle au chemin XDG
et au chemin choisi par `--progress`. Garder la lecture v1 compatible avec les
formats partiels, même lorsqu’un objet lisible manque d’indices pour autoriser
sa suppression. Préserver les préférences et les cibles refusées. Traiter
l’absence sans création.

Sous Unix, conserver le descripteur du parent, ouvrir la cible sans suivre
son lien terminal et comparer à nouveau l’identité et les métadonnées avant
la suppression. Le modèle local à un seul écrivain reste applicable. La
conformité au format sert à reconnaître le contenu du fichier. Elle ne
prouve pas sa propriété. [Rapport du correctif](PROGRESS_RESET_SAFETY.md).

## 2026-12-10 — Acceptation du correctif reset après audit

Le mainteneur accepte les conclusions de l’audit indépendant et le correctif
reset pour intégration, avec les réserves RST-01 sur la reconnaissance du
format et RST-02 sur les substitutions concurrentes. L’acceptation suppose
un répertoire local de confiance et un seul écrivain. Dans un répertoire
hostile ou partagé, une substitution reste possible entre la dernière
vérification et la suppression. L’intégration Git reste à effectuer.

Le logiciel reste en préparation avant diffusion publique. La sécurisation
des écritures et du stockage (S2) suit l’intégration de S1 et précède le
renommage Clisati. [Bilan de l’audit](SECURITY_AUDIT.md).


## 2026-12-10 — Autoriser explicitement les mutations de stockage

S1 a été intégré par fast-forward et publié à `317d1db`. S2 garde le
schéma et la lecture compatible de la progression v1. Une écriture ou
une suppression exige la forme que produisaient les sérialiseurs v1.
Les champs étrangers ou ambigus entraînent un refus qui préserve les
octets existants. Les préférences contextualisent les champs facultatifs
du schéma v1 et exigent un indice propre à ce schéma avant écriture.

Les deux stockages réutilisent des primitives concrètes de contrôle
d’identité et de publication, avec des plafonds propres aux données.
Le modèle local à un écrivain reste suffisant pour les parcours prévus.
La publication atomique s’accompagne d’un refus en cas de conflit détecté.
La fenêtre résiduelle sur un nom existant reste décrite, ainsi que les
limites des ACL, des systèmes de fichiers et de durabilité.

S2 conserve Go 1.23.0 comme minimum de compilation. Pour la future
distribution, une décision distincte devra adopter un minimum Go maintenu
et épingler une chaîne de compilation corrigée. Les primitives résiduelles
qui dépassent les garanties d’`os.Root` sont précisées dans le
[rapport S2](STORAGE_WRITE_SAFETY.md).

## 2026-12-10 — Clisati, licence MIT et chaîne de distribution

Le mainteneur choisit définitivement la licence MIT (`SPDX: MIT`).
P5.1 mettra en place le fichier `LICENSE` à la racine, vérifiera les
licences et obligations des dépendances et identifiera les notices à
inclure dans les artefacts. Les deux README publics afficheront le badge MIT.

La première diffusion vise macOS ARM64 et AMD64, ainsi que Linux ARM64 et
AMD64. Les BSD restent expérimentaux jusqu’à qualification native.
Windows est hors périmètre initial. P5 vérifiera les cibles annoncées,
les ACL triviales FreeBSD et l’alternative à l’appel Darwin déprécié.

S2 conserve Go 1.23.0. Pour la future diffusion, Go 1.26 est la version
minimale retenue sous réserve de son maintien en sécurité à cette date.
La CI/CD épinglera la version corrective stable et maintenue utilisée pour
produire les artefacts, et testera le minimum et la version stable retenue.
La modernisation de la chaîne sera l’occasion de réévaluer `os.Root`.

Le mainteneur dispose de certificats Apple Developer. P5 vérifiera les
identités Developer ID Application et Developer ID Installer, signera les
binaires macOS ARM64 et AMD64 avec Hardened Runtime lorsque applicable et
produira un installateur universel `.pkg` signé. La recette inclura la
notarisation avec `notarytool`, l’intégration du ticket avec `stapler` et
la vérification des signatures et de Gatekeeper. Les tests d’installation,
de mise à jour et de désinstallation vérifieront la préservation des
données utilisateur. L’intégration GitHub Actions et GoReleaser devra
protéger les certificats privés, clés privées et identifiants de notarisation.
Ces éléments secrets restent hors de Git. La signature et la distribution
relèvent de P5.
[Feuille de route GitHub](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md#distribution-retenue-pour-clisati)
· [Notarisation Apple](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution).

## 2026-12-10 — Acceptation définitive de S2

Le mainteneur accepte le lot `fix/storage-write-safety` depuis `317d1db`
et l’architecture `internal/storage`, après l’audit indépendant, les
corrections complémentaires et la relecture finale ciblée. La dernière
relecture n’a identifié aucun nouveau défaut bloquant. Le mainteneur a
intégré et publié S2 sur `dev` à `c4f0135`, puis supprimé sa branche de travail.

- APP-01, APP-03 pour le stockage et RST-01 sont corrigés.
- APP-04 et RST-02 sont réduits. Le mainteneur accepte les risques
  résiduels dans un répertoire local de confiance à un seul écrivain.
- S2-ACL-01 est corrigé. La validation native NetBSD est différée à P5.
- S2-TUI-01 et S2-TUI-02 sont corrigés. S2-PORT-01 est reporté à P5.

Le mainteneur accepte explicitement l’absence du RED expérimental de bout
en bout pour APP-01. Le dossier repose sur la cause racine établie par le
code, le RED de reconnaissance, les GREEN indépendants en CLI et TUI
EN/FR, la préservation des octets, des inodes et des fichiers voisins,
et la compatibilité historique vérifiée. Le RED de bout en bout reste
non exécuté.

Les orientations de distribution du 10 décembre sont confirmées. La
licence MIT et la cible Go 1.26 sous réserve de maintenance restent à
mettre en œuvre. La première diffusion vise macOS et Linux ARM64/AMD64,
avec des BSD expérimentaux. P5 prévoit le tap Homebrew, les paquets
Debian en complément, des binaires macOS signés et un installateur
universel signé et notarisé. GitHub Actions et GoReleaser serviront à la
distribution. Les certificats privés, clés privées et secrets de
notarisation restent hors de Git.
[Rapport S2](STORAGE_WRITE_SAFETY.md#suivi-et-livraison) ·
[Feuille de route](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md#distribution-retenue-pour-clisati).

## 2026-12-10 — Collage natif du terminal dans S3

Le terminal fournit le texte d’un collage par trame. La TUI réserve cette
entrée à la réponse textuelle et au filtre de chapitres actif, vérifie
l’insertion avant Bubbles et réserve la validation à une touche distincte.
Les liaisons Bubbles qui demandent le texte au presse-papiers sont
désactivées. `atotto/clipboard` demeure indirecte au travers de Bubbles.

La capture dédiée consomme une trame signalée jusqu’à son marqueur de fin,
même après une pause, ou arrête la séance en cas de perte du flux. Elle
accepte la touche réelle Ctrl+V. Le contrôle des allocations et de la
durée de réception en amont de Bubble Tea, ainsi que l’ouverture TUI
fragmentée, restent dans le périmètre S4.

Le mainteneur accepte S3 pour intégration dans `dev` et clôt APP-02.
Il valide les preuves RED → GREEN et le collage natif sous PTY, et accepte
la dépendance transitive `atotto/clipboard`. La recette physique Ghostty
est facultative et n’a pas été réalisée. S4 est la prochaine mission
après intégration de S3.

Message de commit retenu
`fix(clipboard): use native terminal paste and disable external clipboard access`.

[Rapport S3](CLIPBOARD_SAFETY.md).

## 2026-12-10 — Réception bornée et diagnostics S4

S3 est intégré dans `dev` à `e03e9e2`. Pour S4, la TUI Unix assemble le
collage en amont de Bubble Tea v1.3.4. Le lecteur garde les entrées
ordinaires réactives et laisse le modèle appliquer les contraintes de
champ. Un refus ne réinjecte aucun octet du collage dans la navigation.
Le délai total de réception est de trois secondes. Si une fermeture
tarde, la TUI maintient le brouillon et ignore la suite jusqu’à la fin
du cadre. La capture termine son parcours lorsque le cadre expire.

La CLI conserve la lecture par ligne avec des limites de taille.
Les diagnostics échappent les contrôles des valeurs dynamiques avant
application des styles, avec conservation du texte Unicode imprimable
et des catégories de refus S1/S2. Voir les [preuves et limites S4](INPUT_DIAGNOSTICS_SAFETY.md).
<a id="acceptation-s4"></a>

### Acceptation de S4

Le mainteneur accepte S4 pour intégration dans `dev`. APP-03 est corrigé
dans le périmètre retenu et APP-05 sur les parcours examinés. Le
mainteneur accepte les validations automatisées, dont l’exécution native
est limitée à macOS ARM64. Il accepte explicitement les limites
résiduelles du collage terminal consignées dans le [rapport S4](INPUT_DIAGNOSTICS_SAFETY.md#limites-et-alternatives).

S4 a été intégré et publié sur `dev` à `dc8a9c7`. Les lots S1 à S4 sont
clos. Les réserves de portabilité, les
validations natives complémentaires et la sécurité de distribution restent
planifiées en P5. Un seul audit différentiel final reste prévu avant
publication.

Message de commit retenu
`fix(security): bound terminal inputs and sanitize diagnostics`.

## 2026-12-10 — P4.3.1, stockage XDG et compatibilité Clisati

Le mainteneur a accepté P4.3.1 et a intégré et publié la correction
d’APP-06 sur `dev` à `d2e9ca74d5bfe2f951a0038a77bd9e9140d48918`.

Progression et préférences restent sous la même base de données. CLI-Drill
utilise un `XDG_DATA_HOME` absolu ou `$HOME/.local/share` si `HOME`
est absolu. Sans base valide, les opérations nécessitant un chemin par
défaut le signalent. Les chemins explicites continuent de fonctionner.
Les répertoires manquants sont demandés en `0700` et les nouveaux fichiers
en `0600`. Les règles S1 et S2 continuent de gouverner les opérations
et les métadonnées existantes.

P4.3.2 propose de sélectionner un seul répertoire pour les deux fichiers
par défaut. Le répertoire Clisati est prioritaire en cas de coexistence.
Si seul `cli-drill/` existe, son utilisation se poursuit sur place.
Les deux formats restent en JSON v1 et le choix explicite de la
progression garde la priorité. La recherche du nom à cette date
laisse ouvertes la vérification juridique et la recherche de similarités
avant diffusion.
[Contrat P4.3.1 et matrice P4.3.2](CLISATI_TRANSITION.md).

<a id="presence-publique-clisati"></a>

## 2026-12-10 — Présence publique de Clisati

La première release publique s’appuie sur les canaux GitHub du projet
en P6. Le dépôt principal accueille le code source, le README bilingue
et les contributions. GitHub Pages est le site officiel principal,
complet, bilingue, accessible et écoconçu. Il présente l’identité
visuelle, le logiciel et ses fonctionnalités en détail, les démonstrations,
les chapitres et la philosophie pédagogiques, l’installation multiplateforme
et la feuille de route. Il renvoie vers le Wiki, les Releases et les
contributions. Le Wiki reste la référence documentaire approfondie EN/FR.
GitHub Releases distribue les installateurs et
binaires préparés en P5. Les Issues servent au suivi des anomalies,
et les Discussions aux échanges communautaires. Le lancement
utilise les adresses fournies par GitHub, sans achat ni réservation
de nom de domaine.

P7 est une option à examiner après la première release. Si le mainteneur
retient cette phase, la vitrine minimaliste complémentaire sera développée dans
`benabot/clisati-website` avec Nuxt 4 et TypeScript, en génération statique
(SSG), avec internationalisation EN/FR et CSS natif. Netlify hébergera le
site et automatisera son déploiement. La vitrine soignera l’identité
visuelle Clisati et valorisera le projet dans le portfolio professionnel
du mainteneur. Elle proposera une présentation synthétique, une
démonstration principale, quelques fonctionnalités essentielles et des
liens vers GitHub Pages, le dépôt et les téléchargements. Sa conception
privilégiera l’écoconception,
l’accessibilité et la performance, avec un site statique sans backend,
base de données ni traceur tiers.

Si P7 est réalisé, GitHub Pages conserve son rôle de site officiel principal
et son périmètre complet. La première release publique relève de P6.
L’absence d’achat de nom de domaine s’applique aux deux phases.
[Feuille de route](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md#presence-publique-p6-p7).

## 2026-12-10 — P4.3.2, renommage technique en Clisati

Le nom public est Clisati, avec la commande `clisati`, le point d’entrée
`cmd/clisati/` et le module `github.com/benabot/clisati`. La TUI utilise
un titre textuel provisoire et conserve sa palette. L’identité visuelle
définitive relève de P4.3.3.

La matrice issue de P4.3.1 est appliquée. Le choix du répertoire de données
précède le chargement de la langue et reste fixe pour l’invocation. Clisati
utilise `cli-drill/` sur place s’il est seul. En coexistence de deux dossiers
distincts, `clisati/` est prioritaire même vide. Lorsque les deux chemins
désignent le même dossier physique, la résolution par défaut est refusée
pour éviter qu’un reset modifie aussi les données vues sous le chemin historique.
Les formats JSON v1, les clés pédagogiques et les chemins explicites sont conservés.
[Matrice et validation](CLISATI_TRANSITION.md#compatibilite-p432).

<a id="acceptation-p432"></a>

## 2026-12-11 — Acceptation de P4.3.2

Le mainteneur accepte le renommage technique de CLI-Drill vers Clisati
pour intégration dans `dev`. La régularisation de P4.3.1 est terminée.
Il accepte la compatibilité XDG, dont le refus par défaut des chemins qui
désignent le même dossier physique, la conservation des identifiants,
du corpus et des formats JSON v1, les références historiques résiduelles
et l’identité visuelle provisoire.

Les validations automatisées sont acceptées. Go 1.23.0 a été vérifié
avant et après le renommage. La validation native est limitée à macOS ARM64.
Les complétions Fish et PowerShell ont été vérifiées par génération des scripts.
La disponibilité juridique de Clisati reste à confirmer avant le lancement public.
[Résultats et limites](CLISATI_TRANSITION.md#validation-p432).

La prochaine mission est P4.3.3. Le mainteneur et ChatGPT concevront et
compareront ensemble plusieurs propositions de logo ASCII, de logo graphique
et de bannière. Toute intégration graphique définitive requiert leur validation
préalable.

Le message de commit retenu est `refactor: rename CLI-Drill to Clisati`.

<a id="decision-p511-shell-independence"></a>

## 2026-12-11 — P5.1.1 — Shell Independence & Runtime Dependencies Audit

La validation de P5.1.1 est une condition bloquante avant la première release
publique. Après acquisition du binaire, Clisati doit fonctionner hors ligne
et lancer ses exercices sans installation d’outil tiers, indépendamment du
shell utilisé, des dotfiles et des personnalisations du mainteneur. Les
capacités du terminal déterminent la disponibilité de la TUI et de la
capture. Le parcours textuel reste accessible lorsque la TUI est indisponible.

L’inventaire distinguera les dépendances d’exécution, de compilation, de
développement et de tests, les fonctionnalités facultatives et les outils
uniquement enseignés. La validation réutilisera les preuves natives de P5.1
et la CI de P5.2, en consignant les environnements effectivement vérifiés
et leurs limites.

**Shell-agnostic. Zero third-party runtime dependencies. Fully offline.**
Ce positionnement reste une cible dont l’usage public dépend de la validation
des artefacts distribués. Les prérequis établis alimenteront les deux README
publics et le futur Wiki. [Critères et livrables](../TODO.md#p511-shell-independence).

### 2026-12-11 — Acceptation locale de P5.1.1

L’autonomie a été démontrée sur le binaire macOS ARM64 local avec
Go 1.27.5, CGO désactivé et réseau bloqué au niveau du processus. Les
preuves incluent le lancement direct et depuis Bash, Zsh, POSIX `sh`
et Dash, la TUI et la capture sous PTY, et un parcours dans tmux. Les deux
bibliothèques système des Mach-O restent requises. L’initialisation
transitive du presse-papiers Linux peut chercher des utilitaires sans
les lancer, et les chemins applicatifs retirés en S3 restent désactivés.
Le mainteneur accepte ces preuves, dont la non-exécution des outils
enseignés, et confirme l’absence d’écart bloquant sur le binaire local.
Le mainteneur a intégré et publié le lot sur `dev` à `cae098d` le
11 décembre 2026. Les contrôles natifs des quatre artefacts,
la recherche d’utilitaires à l’initialisation sous Linux, Fish, SSH,
les terminaux supplémentaires disponibles, le hors-ligne et les
parcours d’installation sont mutualisés en P5.2/P5.3. S2-PORT-01 reste
ouverte. L’autonomie des artefacts distribués doit être qualifiée
définitivement avant la diffusion de `v1.0.0-rc.1`.
[Résultats et qualifications restantes](COMPATIBILITY.md#p511-execution).

<a id="decision-p433-identite-visuelle"></a>

## 2026-12-11 — Intégration de P4.3.2 et identité visuelle P4.3.3

Le renommage technique P4.3.2 est intégré à `a445967`, présent dans
l’historique de `dev` et de la référence locale `origin/dev`.

Le mainteneur et ChatGPT ont arrêté la direction visuelle. Le mainteneur a
validé physiquement le prototype Slant Spectrum dans Ghostty. Clisati rend ce
dessin sur son écran d’accueil, avec un changement de couleur toutes les six
colonnes. Le slogan principal reste **Make your terminal second nature.** en anglais dans les deux
interfaces. **Learn the terminal by doing.** reste le slogan secondaire.
L’accueil passe à une signature compacte, puis au menu seul selon l’espace
disponible.

Le symbole à trois couches, son lettrage et les compositions fournis
fondent la charte. Le README adopte les bannières claire et sombre. Les
ressources destinées aux futurs supports sont prêtes dans `docs/assets/brand/`.
[Charte, choix des ressources et recette physique](BRAND.md).

L’[acceptation locale de P4.3.3](#acceptation-p433) est consignée ci-dessous.
P4.3.4 suivra l’intégration Git. [P5.1.1](../TODO.md#p511-shell-independence) reste planifiée
et conditionne la première release publique.

### 2026-12-11 — Contraste de l’accueil sur fond blanc

La recette du mainteneur confirme la fidélité du dessin, de la signature,
du fond et de `NO_COLOR` sur thèmes clair et sombre. L’essai sur fond blanc
dans Terminal macOS relève un contraste insuffisant pour la bannière True
Color et certains intitulés de l’accueil.

La TUI conserve les sept RGB sombres approuvés et choisit, quand Lip Gloss
détecte un fond clair, les sept teintes plus foncées proposées par le
mainteneur. Le menu clair renforce aussi le contraste du titre, des textes
et du marqueur de sélection. Le terminal conserve la maîtrise de son fond.
La recette utilise deux répertoires isolés `bin/` et `data/` pour le binaire
et `XDG_DATA_HOME`. [Mesures et recette actualisée](BRAND.md).

<a id="acceptation-p433"></a>

### 2026-12-11 — Acceptation locale définitive de P4.3.3

Le mainteneur accepte P4.3.3 après sa recette physique dans Terminal macOS
sur fond blanc, Ghostty sur fonds colorés et iTerm sur fond noir. Ses
captures avant et après correction confirment la fidélité du Slant Spectrum
et de sa signature, la palette sombre d’origine, le meilleur contraste sur
blanc, la lisibilité du menu et de la sélection, le respect du fond et de la
transparence, le redimensionnement dynamique, la pagination et `NO_COLOR`
sur fonds clair et sombre.

Le pied de page reste légèrement pâle sur blanc. Le mainteneur juge cette
réserve non bloquante. Les limites de détection du fond au lancement,
notamment sur un terminal transparent ou qui signale mal son fond, restent
documentées dans la [charte](BRAND.md).

Lors de cette acceptation, l’intégration et la vérification des deux
bannières sur GitHub étaient encore à faire.

<a id="publication-p433"></a>

### 2026-12-11 — Publication de P4.3.3 et suivi des bannières

Le mainteneur a intégré et publié P4.3.3 sur `dev` à `2cfec30`, puis
supprimé `feat/p433-clisati-branding`. Il a validé le rendu de la
bannière claire du README sur GitHub. P4.3.4 a vérifié le balisage
et la présence des deux SVG. La validation visuelle humaine de la
bannière sombre reste ouverte.
[Charte](BRAND.md#bannières-du-readme-sur-github) · [Suivi](../TODO.md#p43--renommage-et-identité-clisati).

<a id="decision-politique-git-releases"></a>

## 2026-12-11 — Politique Git et publication des versions stables de Clisati

Le mainteneur désigne `main` comme branche officielle des versions
stables destinées à la distribution. `dev` reste la branche de
développement. Le travail continue sur des branches temporaires
intégrées par fast-forward dans `dev`.

P5.0 définira la protection de `main`, les tags SemVer, la préparation des
candidats et préreleases et le déclenchement contrôlé de la chaîne de
distribution. Les essais de distribution en mode snapshot ou prérelease
précéderont la publication définitive. Le numéro de la première release
reste à déterminer.

En P6.6, après validation finale et autorisation explicite, le mainteneur
fusionnera `dev` vers `main` puis créera le tag SemVer validé sur le commit
destiné à être distribué. La publication de ce tag déclenchera GitHub
Actions et GoReleaser pour publier les artefacts et mettre à jour le tap
Homebrew. Un push de branche ne déclenche aucune release publique. Toute
publication officielle reste soumise à l’autorisation explicite du mainteneur.

La décision est documentaire à ce stade. Sa mise en œuvre relève de
[P5.0](../TODO.md#p50-politique-git-versionnement) et de
[P6.6](../TODO.md#p66-publication-officielle).
Le [complément P5.0](#decision-p50-versionnement) fixe depuis le numéro de
la première release et précise le fonctionnement opérationnel.

<a id="acceptation-p434"></a>

## 2026-12-11 — Acceptation locale de P4.3.4

Le mainteneur accepte l’harmonisation documentaire de Clisati et le
complément sur la [politique de release](#decision-politique-git-releases).
[P5.0](../TODO.md#p50-politique-git-versionnement) et
[P6.6](../TODO.md#p66-publication-officielle) sont inscrites dans la feuille
de route. Leur mise en œuvre reste planifiée.

Le mainteneur accepte trois réserves non bloquantes :

- Le lien historique cassé vers l’ancien point d’entrée dans le
  [rapport P3.1](P31_I18N_ARCHITECTURE_AUDIT.md).
- L’absence de sélection par famille dans la TUI. Le navigateur propose
  une recherche par chapitre. [Revue P4.2](P42_RELEASE_CONSISTENCY.md#écart-fonctionnel).
- La validation visuelle humaine de la bannière sombre sur GitHub reste
  ouverte après le contrôle du balisage et du SVG.
  [Charte](BRAND.md#bannières-du-readme-sur-github).

Après cette acceptation, le mainteneur a intégré et publié le lot sur
`dev` à `d32f68b`. La campagne locale P4.3.5 a vérifié la concordance
de ce commit avec la branche distante.
[Validation de la transition](CLISATI_TRANSITION.md#validation-p435).

<a id="acceptation-p435"></a>

## 2026-12-11 — Acceptation locale de P4.3.5

Le mainteneur accepte P4.3.5 et l’ensemble des résultats de validation de
la transition Clisati. L’acceptation conserve les limites documentées,
dont l’absence d’essai interactif des complétions, la qualification native
limitée à macOS ARM64 et les trois réserves non bloquantes héritées de
P4.3.4. [Résultats et limites](CLISATI_TRANSITION.md#validation-p435) ·
[Réserves P4.3.4](#acceptation-p434).

P4.3 sera définitivement clôturée après intégration et publication de
P4.3.5 sur `dev`. La prochaine mission est
[P5.0 — Politique Git et versionnement des releases](../TODO.md#p50-politique-git-versionnement).
L’[intégration ultérieure](#cloture-p4) clôture cette étape.

<a id="cloture-p4"></a>

## 2026-12-11 — Intégration de P4.3.5 et clôture de P4

Le mainteneur a intégré et publié P4.3.5 sur `dev` à
`7a95d2a1b4e7f43401e98ef725618ae956ec9fe2`, puis supprimé la branche de
travail. La référence distante a été vérifiée. P4 et la transition Clisati
sont clôturées avec les limites déjà acceptées.

<a id="decision-p50-versionnement"></a>

## 2026-12-11 — P5.0, versionnement de Clisati

Le mainteneur adopte [SemVer](https://semver.org/lang/fr/) pour la distribution.
La première stable sera `v1.0.0`. P5.0 a retenu `v1.0.0-rc.1` pour la
première candidate, initialement envisagée comme optionnelle. Le
[complément du mainteneur](#cycle-v1) la rend obligatoire. Le relevé du
11 décembre ne montre ni
tag local ou distant ni release GitHub. La roadmap historique évoquait
`v0.1.0` comme exemple et la V2 fonctionnelle désignait l’évolution de
CLI-Drill. Le versionnement public de Clisati débute donc en `v1`.

Le module racine conserve `github.com/benabot/clisati`. Les deux versions
retenues sont compatibles avec ce chemin. Pour une future version Go
`v2` ou supérieure, préparer le suffixe majeur correspondant (`/v2`,
`/v3`, etc.) et la migration du chemin d’installation.
[Référence Go](https://go.dev/ref/mod#major-version-suffixes).

Incrémenter le correctif pour une correction compatible, la mineure pour
une fonctionnalité rétrocompatible et la majeure pour une rupture du
contrat public documenté, notamment les commandes, options et formats
pris en charge. Conserver les tags publiés à leur emplacement et publier
les corrections sous une nouvelle version.

### Politique Git de distribution

- `main` porte les versions stables. `dev` reçoit le développement et la
  préparation des releases. Le mainteneur intègre les branches `feat/`,
  `fix/`, `refactor/`, `docs/`, `test/` et `audit/` par fast-forward dans
  `dev`, sans pull request obligatoire. Une branche `release/` se justifie
  si un candidat doit être stabilisé pendant que `dev` avance.
- Le mainteneur supprime une branche temporaire après avoir vérifié
  l’intégration de tous ses commits, la publication de la branche cible
  et l’absence de worktree associé. Conserver `main` et `dev`.
- Réserver l’intégration de `dev` vers `main` aux releases validées et
  utiliser un fast-forward lorsque l’ascendance le permet. L’autorisation
  explicite identifie la version et le commit exact. Aucun force push,
  aucune réécriture destructive et aucune suppression ou modification de
  tag publié.
- Si `dev` peut être publiée, y intégrer le correctif urgent puis suivre
  le cycle stable. Sinon, partir de la tête stable de `main` sur une
  branche `fix/`, valider le correctif seul, avancer `main` par fast-forward
  et publier la corrective selon le même cycle. Réintégrer ensuite
  `main` dans `dev` par fast-forward si possible. Si les branches ont divergé,
  préparer et valider sur une branche temporaire issue de `dev` un commit
  de merge de `main`, puis avancer `dev` par fast-forward. Ce merge conserve
  les deux historiques et permet le fast-forward de la prochaine stable.
  Les protections contre la suppression et les force pushes restent
  actives pendant cette réintégration. Consigner le merge exceptionnel.

[Cycle stable et reprise](../TODO.md#p66-publication-officielle).

<a id="acceptation-p50"></a>

## 2026-12-11 — Acceptation locale de P5.0 et protections GitHub actives

Le mainteneur accepte définitivement P5.0 et confirme `v1.0.0` pour la
première stable et retient `v1.0.0-rc.1` pour la première candidate.
Le [complément au cycle initial](#cycle-v1) impose cette candidate. Il a
configuré manuellement les trois rulesets de `benabot/clisati` et vérifié
leur configuration directement via l’API GitHub le 11 décembre 2026.

| Ruleset actif | ID | Cibles | Règles API | Exception |
| --- | --- | --- | --- | --- |
| Protect permanent branches | `29276561` | `refs/heads/main`, `refs/heads/dev` | `deletion`, `non_fast_forward` | Aucune |
| Protect release tags | `29276628` | `refs/tags/v*` | `deletion`, `non_fast_forward`, `update` | Aucune |
| Restrict release tag creation | `29276729` | `refs/tags/v*` | `creation` | Permanente pour le rôle `Repository admin` |

Cette configuration est conforme à la politique retenue. Aucune pull
request n’est obligatoire. L’absence de règle d’historique linéaire permet
le merge exceptionnel de réintégration d’un correctif urgent. La politique
de travail réserve les mises à jour de `main` au mainteneur. Les rulesets
actuels ne limitent pas ces mises à jour à un acteur particulier.

Les contrôles CI obligatoires et les contrôles exécutables de publication
restaient planifiés à cette date. Voir la [décision P5.2.2](#protections-p522).
Le mainteneur a intégré et publié P5.0 sur
`dev` à `4ba82ab` le 11 décembre 2026. P5.0 est clôturée.

<a id="decision-p51"></a>

## 2026-12-11 — P5.1, licence, minimum Go et qualification des plateformes

Le mainteneur retient MIT avec la mention de copyright 2026 Benoît Abot.
Le texte officiel est à la racine. Le README actuel affiche le badge lié
à ce texte et les README EN/FR de P6.1 reprendront le badge et la section
de licence. P5.2 intégrera la licence et les notices tierces aux archives
et installateurs, après vérification sur les artefacts effectivement produits.
[Licence](../LICENSE) · [Notices tierces](../THIRD_PARTY_NOTICES.md).

Le module déclare Go 1.26.0, minimum de la branche maintenue au 11 décembre.
Les contrôles locaux couvrent les correctifs 1.26.12 et 1.27.5. Le module
conserve son chemin et ses versions de dépendances, sans nouvelle directive
`toolchain`. La version de production sera épinglée en P5.2. Les preuves
historiques avec Go 1.23.0 restent applicables à leurs bases respectives.

Les quatre cibles envisagées restent macOS et Linux ARM64/AMD64. La
qualification locale réussie porte sur macOS ARM64. Les autres cibles
ont été compilées et inspectées. Les preuves natives requises seront
mutualisées entre P5.1.1 et P5.2. Les BSD restent expérimentaux. P5.1 conserve le stockage relatif
au descripteur et le modèle local à un écrivain après examen d’`os.Root`
et des ACL. Les refus conservateurs et les qualifications restantes sont
consignés dans la [matrice de compatibilité](COMPATIBILITY.md).

<a id="acceptation-p51"></a>

### 2026-12-11 — Acceptation locale de P5.1

Le mainteneur accepte la licence MIT, les notices tierces, le passage à
Go 1.26.0, les validations avec Go 1.26.12 et 1.27.5 et la conservation de
l’architecture du stockage avec la réserve S2-PORT-01. Les qualifications
natives macOS AMD64 et Linux ARM64/AMD64 restent obligatoires avant toute
annonce de prise en charge officielle de ces cibles. Le mainteneur a
clôturé P5.1 après intégration et publication sur `dev` de `e6334c4`
pour la licence, Go et les plateformes, puis de `13a1019` pour la
clarification de la provenance graphique.

Le kit graphique original confirme la provenance du symbole, du lettrage
et du slogan en DejaVu Sans Mono vectorisé. L’ancienne bannière WebP reste
à vérifier et est exclue des futurs artefacts de distribution.
[Notices tierces](../THIRD_PARTY_NOTICES.md) ·
[Suivi de la bannière WebP](../TODO.md#p51-banniere-webp).

<a id="cycle-v1"></a>

## 2026-12-11 — Prérelease obligatoire avant v1.0.0

Clisati reste en développement prérelease. Le mainteneur rend
`v1.0.0-rc.1` obligatoire à la convergence de P5.2 et P5.3. La candidate
sera publiée avec le statut **Pre-release** sur GitHub après qualification
définitive de l’autonomie des artefacts destinés à la diffusion et
autorisation explicite du tag et du SHA. Elle sert ensuite à vérifier les
artefacts, installateurs et canaux effectivement publiés. Un canal
Homebrew de test distinct pourra servir à la recette. Le tap stable est
réservé aux versions stables.

`main` est réservée aux versions stables. En P6.6, après validation
de la candidate et autorisation explicite, le mainteneur intégrera
`dev` dans `main`, puis publiera `v1.0.0` sur le commit autorisé.
[Candidate](../TODO.md#p51-premiere-candidate) ·
[Publication stable](../TODO.md#p66-publication-officielle).

<a id="decision-p521-snapshots"></a>

## 2026-12-11 — P5.2.1, chaîne locale de snapshots

P5.2 est découpée en trois lots. P5.2.1 produit les snapshots avec
GoReleaser OSS 2.20.6 et Go 1.27.5. P5.2.2 traite les GitHub Actions,
les contrôles de publication et les qualifications natives. P5.2.3
traite la signature Apple, la notarisation et le PKG universel.

La configuration P5.2.1 cible Darwin et Linux ARM64/AMD64, avec les
niveaux CPU `v8.0` et `v1`, CGO désactivé et les modules en lecture
seule. Les snapshots sont nommés `0.0.0-snapshot.<SHA complet>` avec
`-dirty` si l’arbre de travail contient des changements. Les métadonnées
Go enregistrent le SHA, l’état de l’arbre et la version de Go. La
production locale est possible sans tag et la publication est désactivée
dans la configuration livrée. La candidate et la stable suivent le
[cycle de release](#cycle-v1).

Les archives binaires contiennent `clisati`, `LICENSE`,
`THIRD_PARTY_NOTICES.md` et `README.md`. La règle `export-ignore` vise
l’ancienne bannière WebP pour les archives de sources Git. L’exclusion
reste à confirmer dans les deux formats servis par GitHub et la
provenance graphique reste à établir avant diffusion.
[Procédure et validations](RELEASE.md) ·
[Suivi des droits graphiques](../TODO.md#p51-banniere-webp).

<a id="acceptation-p521"></a>

### 2026-12-11 — Acceptation locale de P5.2.1

Le mainteneur accepte sans réserve bloquante la configuration GoReleaser
OSS 2.20.6, les quatre archives snapshot, leurs sommes SHA-256, les
notices tierces et la validation du binaire macOS ARM64 extrait. Il
accepte l’usage du proxy Go pour compléter le cache de compilation.
L’autonomie à l’exécution repose sur l’essai séparé sous confinement.
L’intégration et la publication sur `dev` clôtureront P5.2.1.

Le snapshot provient d’un arbre modifié et porte le suffixe `-dirty`.
Restent ouvertes les exécutions natives macOS AMD64 et Linux ARM64/AMD64,
les qualifications des planchers système et de l’autonomie des artefacts
candidats, la vérification des archives de sources servies par GitHub,
la provenance de l’ancienne bannière WebP et la réserve S2-PORT-01.

P5.2.2 commencera par le correctif minimal `clisati --version`, qui
affichera la version et le SHA de compilation quand il est disponible.
Les valeurs prévues sont les suivantes.

| Build | Version affichée | SHA de compilation |
| --- | --- | --- |
| Local | `dev` | SHA issu des métadonnées Go ou `unknown` si absent |
| Snapshot | `0.0.0-snapshot.<SHA complet>` avec `-dirty` pour un arbre modifié | SHA complet de base |
| Prérelease | Tag SemVer, par exemple `v1.0.0-rc.1` | SHA complet du commit autorisé |
| Stable | Tag SemVer, par exemple `v1.0.0` | SHA complet du commit de `main` autorisé |

Le correctif fait partie de P5.2.2, avec GitHub Actions, la CI multiplateforme
et les contrôles de publication. [Backlog P5.2](../TODO.md#p521-snapshots).


### 2026-12-11 — Intégration de P5.2.1

Le mainteneur a intégré et publié P5.2.1 sur `dev` à
`c018b74a086ff84d04bbb592c933f0164617246f`. Les archives ZIP et TAR.GZ
servies par GitHub pour ce commit ont été ouvertes et la bannière WebP
en est absente. La question des droits graphiques reste ouverte.

### 2026-12-11 — P5.2.2, CI et autorisation de publication

Deux workflows dissocient la validation des sources de la qualification
des archives produites une seule fois par GoReleaser. Les pushes de
branche permettent d’associer les checks au commit exact avant le
fast-forward. Les contributions externes passent par `pull_request`
avec un jeton en lecture. Les archives contrôlées restent dans GitHub
Actions sept jours. La provenance GitHub est isolée sur `dev`, après
qualification, avec les seules écritures d’attestation et OIDC.

Le contrôle de publication séparé exige le tag, le SHA compilé et le
canal explicitement autorisés. Le futur job autorisé utilisera un
environnement GitHub protégé et un secret propre au canal. Une stable
doit correspondre au SHA approuvé de la tête de `main` vérifiée au moment
de publier. Le cycle obligatoire `v1.0.0-rc.1` puis `v1.0.0` s’applique.
La capacité de publication GitHub et l’écriture éventuelle dans le tap
stable relèveront de jobs distincts. La mission actuelle se termine après
la préparation et les validations locales. Le mainteneur garde la main
sur le premier push et les trois rulesets.
[Procédure et contrôles](RELEASE.md#p522-ci) ·
[Cycle des releases](#cycle-v1).

<a id="protections-p522"></a>

### 2026-12-11 — Acceptation technique P5.2.2 et neuf checks obligatoires

Le mainteneur accepte P5.2.2 sur les validations locales et distantes.
Le commit `676415055c39cc1af39d53761b2b4d8fe47d66f6` a obtenu neuf jobs
réussis sur `build/p522-github-actions`, puis dix jobs réussis sur `dev`
après intégration, avec attestation de provenance pour les quatre archives.
La clôture documentaire deviendra définitive après sa publication.
[Preuves de qualification](RELEASE.md#qualification-p522).

L’API GitHub a confirmé le 11 décembre 2026 les trois rulesets actifs.
**Protect permanent branches** (`29276561`) cible `main` et `dev`.
Il interdit la suppression et les force pushes, sans bypass ni PR
obligatoire. Les flags `strict_required_status_checks_policy` et
`do_not_enforce_on_create` sont tous deux à `false`. Les checks
s’appliquent aussi à la création d’une ref ciblée. Les neuf checks
suivants sont associés à GitHub Actions (`integration_id: 15368`).

1. `Source and workflow quality`
2. `Go tests (Linux AMD64, Go 1.26)`
3. `Go tests (Linux AMD64, Go 1.27)`
4. `Go tests (macOS ARM64, Go 1.27)`
5. `Build and verify snapshot archives`
6. `Qualify snapshot (darwin_amd64)`
7. `Qualify snapshot (darwin_arm64)`
8. `Qualify snapshot (linux_amd64)`
9. `Qualify snapshot (linux_arm64)`

Le job `Attest qualified dev snapshot` est vérifié après le push dans
`dev`, sa seule branche d’exécution. Les rulesets de tags
`29276628` et `29276729` conservent les protections adoptées en P5.0.
Le signalement privé des vulnérabilités est actif.
[Ruleset des branches permanentes](https://github.com/benabot/clisati/rules/29276561) ·
[Procédure d’intégration](../AGENTS.md#integration-protegee).

Restent à traiter avant diffusion les planchers système, l’artefact
définitif de `v1.0.0-rc.1`, la signature Apple, la notarisation,
le PKG universel, l’installation, la mise à jour et la désinstallation.
S2-PORT-01, la provenance et les droits de l’ancienne bannière WebP,
les antériorités du nom Clisati et l’audit différentiel final restent
ouverts. La prochaine mission est P5.2.3.
