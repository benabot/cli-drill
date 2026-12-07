# P3 — Lot 4 : correction du rendu après redimensionnement

Constat initial et contrôles du **4 décembre 2026**, sur macOS arm64,
Go 1.27.4. La correction était alors locale sur `feat/p3-i18n-tui`.

**État au 7 décembre 2026 :** le correctif de rendu et le corpus bilingue
P3.3 sont intégrés et poussés sur `dev` à `579f0e4`, sans PR. Les essais
physiques transmis par l’utilisateur confirment le rendu et un échantillon
pédagogique EN/FR. L’ancien mélange français/anglais est conservé comme
constat historique ci-dessous ; il est corrigé sur le parcours observé.
La validation bilingue globale reste partielle. L’audit éditorial du corpus
et les validations automatisées du lot éditorial local sont suivis dans le
[rapport éditorial](P33_EDITORIAL_FIXES.md) et le [backlog P3.3](../TODO.md#p33--corpus-pédagogique).

## Cause reproduite et comparaison

La capture `CleanShot 2026-12-04 at 16.55.29.png` montre des fragments du
titre dispersés et un exercice repoussé vers le bas. Le scénario PTY ajouté
reproduit des titres multiples, dont un fragment en fin de ligne, après des
cycles de réduction et d’agrandissement.

La TUI était exécutée dans le **tampon principal** du terminal. Bubble Tea
1.3.4 y revient au début de la vue par déplacement relatif du curseur, selon
le nombre de lignes qu’il a précédemment rendu. Lorsqu’un terminal réorganise
les lignes et l’historique à la suite d’un changement de largeur (*reflow*),
ce nombre ne décrit plus la position réelle de l’ancienne vue. Des cadres
précédents peuvent revenir dans la fenêtre et la nouvelle vue reste décalée.
Invalider le cache du renderer ne suffit pas à rétablir cet ancrage.

| Version essayée avec le même scénario | Résultat avant correction |
| --- | --- |
| `2116ffe`, dernier commit précédant les modifications non commitées du lot 4 | Échec : trois titres visibles après le second cycle étroit → large. |
| Lot 4, modifications locales conservées | Même échec au même stade. |

Le défaut est donc **préexistant au lot 4**, même si la recette physique de
ce lot l’a mis en évidence. La comparaison utilise une extraction temporaire
de `2116ffe`, sans checkout, reset ou modification du worktree documentaire.

## Périmètre du correctif

`internal/tui/tui.go`, dans `RunWithOptions`, active `tea.WithAltScreen()`.
Dans ce mode, Bubble Tea repart de l’origine de l’écran à chaque rendu et
sort automatiquement du tampon alternatif à la fermeture de la TUI.
L’historique du shell reste distinct des vues TUI.

L’investigation a aussi suivi ces chemins, conservés sans changement :

- `tea.WindowSizeMsg` appelle `resize`, met à jour les dimensions des listes
  et de la saisie et remet le défilement en haut.
- `readablePage` découpe les lignes selon la place disponible ; PgUp/PgDn
  changent ce décalage. Il n’y a pas de viewport Bubble séparé dans ce chemin.
- Lip Gloss applique le padding ; `ansi.Wrap` borne le contenu. Les dimensions
  des vues seules ne reproduisent pas les anciens cadres dans l’historique.
- La transition fiche → exercice prépare la séance et réinitialise saisie et
  défilement. Le défaut reproduit appartient au rendu terminal autour de ces
  vues, pas à la sélection d’un exercice.

Aucune modification du corpus, des moteurs pédagogiques, de la mise en page,
des dépendances Go, des données utilisateur ou du worktree documentaire séparé.
Le retour à l’accueil après capture dédiée reste orchestré par `app`.

Références de la version utilisée :
[renderer Bubble Tea 1.3.4](https://github.com/charmbracelet/bubbletea/blob/v1.3.4/standard_renderer.go),
[option et restauration du tampon alternatif](https://github.com/charmbracelet/bubbletea/blob/v1.3.4/options.go).
Le résultat Context7 mélangeait des références v1 et v2 ; le code officiel
v1.3.4 présent dans le cache Go a donc servi à vérifier le comportement précis.

## Non-régression reproductible

Les nouveaux fichiers `testdata/tui_render_pty.py` et
`testdata/tui_render_replay.cjs` enregistrent les octets d’un vrai processus
dans un PTY, puis les rejouent dans `@xterm/headless` 6.0.0. Ce dernier conserve
le reflow et l’historique lors des redimensionnements : le test ne remet pas
artificiellement l’écran à zéro entre deux tailles.

Le scénario couvre accueil → navigateur → fiche → exercice, puis :

- 80 × 24 → 40 × 12 → 96 × 47 → 30 × 10 → 96 × 47 → 60 × 20 → 96 × 47 ;
- exactement un titre d’exercice dans la fenêtre visible ;
- réponse `pwd`, feedback, réduction à 40 × 12 et accès à la fin de l’explication
  par PgDn, puis retour au feedback par PgUp ;
- retour à la fiche, à l’accueil, puis sortie avec `q` ;
- progression synthétique avec une seule tentative correcte, préférences
  inchangées, restauration de `termios` et de l’écran initial du shell.

Quatre variantes : français et anglais, avec et sans couleurs. La dépendance
de **test uniquement** est installée dans un dossier temporaire, hors du dépôt.
Aucun manifeste npm ni dépendance applicative n’est ajouté.

Depuis la racine du dépôt, avec Go, Python 3, Node et npm disponibles :

```sh
render_check_dir="$(mktemp -d)"
go build -o "$render_check_dir/cli-drill" ./cmd/cli-drill
npm install --prefix "$render_check_dir/tools" --no-audit --no-fund \
  --ignore-scripts --package-lock=false @xterm/headless@6.0.0
NODE_PATH="$render_check_dir/tools/node_modules" \
  python3 testdata/tui_render_pty.py "$render_check_dir/cli-drill" \
  --artifacts "$render_check_dir/frames"
python3 testdata/capture_pty.py "$render_check_dir/cli-drill"
```

L’installation du composant de test nécessite le registre npm ; l’application
et les scénarios eux-mêmes restent locaux. Les JSON et captures texte produits
ne contiennent que des données synthétiques.

## Validations automatisées effectuées le 4 décembre 2026

- Échec attendu du nouveau scénario sur les deux versions non corrigées :
  `training-resize-3`, trois titres visibles au lieu d’un.
- Quatre variantes du scénario corrigé réussies, avec la même assertion de
  non-régression et contrôle de restauration du shell.
- `go test -count=1 ./...` : réussi.
- `go test -race -count=1 ./...` : réussi.
- `go vet ./...` : réussi.
- Suite `testdata/capture_pty.py` : réussie, notamment changements de langue,
  annulation, erreurs de sauvegarde, capture, signaux et retour à l’accueil.
- Formatage Go du fichier modifié et `git diff --check` : réussis.

Ces preuves automatisées portent sur macOS et le rejeu dans xterm.js. Les
résultats physiques Ghostty transmis par l’utilisateur sont consignés
séparément ci-dessous. Aucune recette native Linux/BSD n’est établie ici.

## Correctif de rendu confirmé dans Ghostty — essais utilisateur

Les résultats suivants ont été **communiqués par l’utilisateur le 5 décembre
2026**, après ses essais dans Ghostty avec le binaire corrigé. Ils ne sont
pas des interactions exécutées ou observées directement par l’agent. La date
exacte des essais physiques n’a pas été précisée.

| Contrôle physique | Résultat transmis par l’utilisateur |
| --- | --- |
| Démarrage avec « Start training » | PASS |
| Navigation fiche → exercice | PASS |
| Deux cycles de réduction et d’agrandissement | PASS |
| Feedback et défilement | PASS |
| Capture physique Ctrl+B, Échap et retour à l’accueil | PASS |
| Sortie avec `q`, saisie et écho du shell | PASS |

Ces six résultats confirment le correctif de rendu dans Ghostty. Ils ne
valident pas, à eux seuls, l’ensemble de la recette bilingue. Les essais
déjà confirmés ci-dessus ne sont pas à redemander.

## Vérifications linguistiques — état au 5 décembre 2026

### Annulation du changement de langue

**PASS en PTY et confirmation physique utilisateur.** Après avoir enregistré
le français avec `s`, l’utilisateur a sélectionné English sans sauvegarder,
puis annulé par Échap. Les captures d’accueil restent françaises. Ce résultat
confirme l’annulation de la langue affichée dans Ghostty ; l’absence d’écriture
des préférences reste établie par les assertions PTY sur les fichiers jetables.

### Passage Français → English → Français

**PASS en PTY ; sauvegardes EN/FR observées physiquement.** L’enregistrement
avec `s` applique chaque langue d’interface sans redémarrage et préserve la
progression synthétique dans les tests automatisés. L’utilisateur a fourni
les captures des deux interfaces après sauvegarde. Dans la recette P3.3,
le passage de l’anglais au français et la conservation de l’acquis sont
confirmés ci-dessous. La boucle physique complète FR → EN → FR dans une
seule exécution n’a pas été consignée explicitement comme un parcours unique.

### Historique du KO : anglais partiellement français avant P3.3

Avant l’implémentation P3.3, le signalement était **KO pour la localisation
pédagogique complète**. L’utilisateur confirmait être en anglais. La capture montrait
« Exercise 1/6 », « Answer » et « submit » en anglais, avec le titre
« Premiers pas Unix » et la consigne « Affiche le chemin du répertoire
courant sans changer de dossier. » en français. Les explications françaises
sont également signalées dans les résultats transmis.

Au moment du signalement, les sources du chapitre ne contenaient que les
textes pédagogiques français. P3.3 a ensuite ajouté les blocs `text.en` et
`text.fr` dans les 13 YAML et leur sélection par le chargeur bilingue. Le
[contrat du corpus](ARCHITECTURE.md#corpus-bilingue-p33) décrit cette projection.

Les nouvelles captures confirment la correction de ce mélange sur le parcours
`00-premiers-pas` testé. Cette preuve ne valide pas les formulations de tous
les exercices ; la recette bilingue complète reste partielle.

## Recette physique partielle du corpus P3.3

Les résultats suivants ont été communiqués le 5 décembre 2026 par le
mainteneur, avec captures des écrans et confirmation des manipulations :

| Contrôle sur le corpus P3.3 | Résultat et observation |
| --- | --- |
| Accueil et premier exercice anglais | PASS : « Unix first steps », consigne et libellés anglais. |
| Réponse `pwd`, feedback et explication anglais | PASS : « Correct. » et explication jusqu’à « symbolic links are involved. ». |
| Redimensionnement et pagination | PASS : redimensionnement confirmé, puis Fn+↓ / Fn+↑ confirmés pour PgDn/PgUp. |
| Sauvegarde du français depuis l’interface anglaise | PASS : accueil « Commencer », titre « Premiers pas Unix », consigne et libellés français. |
| Acquis commun aux langues | PASS sur le parcours observé : `pwd` réussi en anglais est sauté dans la nouvelle séance française, qui commence par `ls`. |
| Réponse incorrecte et explication françaises | PASS : `pwd` soumis à la question `ls` donne « Réponse incorrecte. », « Réponse attendue : ls » et l’explication française complète. |

Ces résultats sont ceux de l’utilisateur, pas des interactions exécutées par
l’agent. Ils ne constituent pas une relecture des 446 exercices ni des 99 QCM.
Les QCM et les trois réponses naturelles localisées n’ont pas été validés
physiquement dans cette campagne. Leur couverture automatisée et la
relecture éditoriale humaine doivent rester distinguées.

## Limites et suite

Le mainteneur a demandé d’arrêter les manipulations manuelles après ces
vérifications. Aucun nouveau test manuel ne lui est demandé pour préparer
le commit local. L’audit statique de l’ensemble du corpus a depuis été
communiqué. La revue ciblée, les quatre corrections résiduelles et le résultat
des contrôles automatisés figurent dans le [rapport éditorial](P33_EDITORIAL_FIXES.md).
La couverture physique partielle est consignée dans le
[backlog](../TODO.md#p33--corpus-pédagogique).
Les essais natifs Linux/BSD restent hors des preuves de ce compte rendu.

Le worktree documentaire séparé et ses six documents restent préservés.
Le commit `579f0e4`, puis son intégration et son push sur `dev`, ont été
explicitement autorisés et réalisés. Ces autorisations ne couvrent pas les
corrections de `content/p33-editorial-fixes`, encore locales et non commitées.
