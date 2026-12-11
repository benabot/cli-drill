# Transition vers Clisati — P4.3

**10 décembre 2026.** P4.3.1 a été réalisée sur `fix/p431-clisati-foundations`,
depuis `dc8a9c79ad7a55c6364948f52983840a899ec30f`. Le mainteneur a accepté
le lot, puis l’a intégré et publié sur `dev` à
`d2e9ca74d5bfe2f951a0038a77bd9e9140d48918`. Il corrige APP-06. S1 à S4
étaient déjà clos, avec S4 intégré et publié à `dc8a9c7`. L’application
livrée par P4.3.1 s’appelait encore CLI-Drill.

**11 décembre 2026.** Le mainteneur a accepté P4.3.2, réalisée sur
`refactor/p432-clisati-rename` à partir de `d2e9ca7`. `a445967` figure dans
l’historique de `dev` et de la référence locale `origin/dev`.
La régularisation de P4.3.1 est terminée.
[Décision d’acceptation](DECISIONS.md#acceptation-p432).

<a id="disponibilite-du-nom"></a>

## Disponibilité du nom

La [feuille de route](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md) mentionne le
repérage du 13 novembre 2026. La vérification ci-dessous a été effectuée
à nouveau le **10 décembre 2026** sur les sources publiques, sans compte
ni réservation. Elle couvre le nom `Clisati`, des variantes comme
`Cli Sati`, `CLI-SATI` et `Clisat`, et les rapprochements repérés dans
les moteurs de recherche et les registres de marques.

| Source | Résultat et portée au 10 décembre 2026 |
| --- | --- |
| GitHub | Un seul dépôt public dans la recherche par nom, le dépôt du projet `benabot/clisati`. La recherche porte sur les dépôts indexés publiquement. [Recherche API](https://api.github.com/search/repositories?q=clisati+in%3Aname) · [Dépôt](https://github.com/benabot/clisati) |
| Homebrew | HTTP 404 pour le jeton exact dans les API officielles de formules et casks. Aucun dépôt public trouvé via la requête `homebrew-clisati`. Les autres taps tiers peuvent organiser leurs formules sous un autre nom. [Formules](https://formulae.brew.sh/api/formula/clisati.json) · [Casks](https://formulae.brew.sh/api/cask/clisati.json) · [Recherche de tap](https://api.github.com/search/repositories?q=homebrew-clisati+in%3Aname) |
| Go Packages | Aucun résultat pour `clisati`. Le proxy donne une liste de versions vide pour `github.com/benabot/clisati`. L’indexation publique et les versions listées par le proxy ont une portée distincte. [Go Packages](https://pkg.go.dev/search?q=clisati) · [Proxy Go](https://proxy.golang.org/github.com/benabot/clisati/@v/list) |
| npm, PyPI, crates.io | HTTP 404 sur les trois points d’accès au nom exact. La recherche npm retourne aussi zéro résultat. Le contrôle porte sur les paquets publics accessibles. [npm](https://registry.npmjs.org/clisati) · [Recherche npm](https://registry.npmjs.org/-/v1/search?text=clisati) · [PyPI](https://pypi.org/pypi/clisati/json) · [crates.io](https://crates.io/api/v1/crates/clisati) |
| DATA INPI | La recherche directe dans « Marques » est restée en chargement, avec des réponses HTTP 403. Le compteur initial est inexploitable. TMview a retourné une fiche d’origine INPI pour CYCLISATION. [Requête DATA INPI](https://data.inpi.fr/search?q=Clisati&type=brands) · [Périmètre officiel](https://www.inpi.fr/ressources/propriete-intellectuelle/rechercher-une-marque-base-marques) |
| TMview | « Contient Clisati » retourne une fiche, **CYCLISATION**, demande française 92422487 du 12 juin 1992, expirée, notamment pour l’alimentation et l’élevage animal et leur formation. La recherche approximative retourne **16 fiches** sans libellé exact. [Contient](https://www.tmdn.org/tmview/#/tmview/results?page=1&pageSize=30&criteria=C&basicSearch=Clisati) · [Approximative](https://www.tmdn.org/tmview/#/tmview/results?page=1&pageSize=30&criteria=F&basicSearch=Clisati) · [CYCLISATION](https://www.tmdn.org/tmview/#/tmview/detail/FR500000092422487) |
| OMPI | La Global Brand Database a affiché zéro résultat pour `Clisati` dans les modes « contient » et « expression exacte », sans filtre de classe ou d’office. Le mode « Fuzzy » affiche 7 194 entrées, dont D’Lisati Catering & Wedding Planner, marque indonésienne enregistrée en classe 43 (IDM001230511). Ce volume dépasse le repérage effectué. La couverture dépend des collections participantes. [Base mondiale](https://branddb.wipo.int/en/similarname) · [Périmètre et limites](https://www.wipo.int/en/web/global-brand-database/index) |

Parmi les rapprochements TMview en classe 9, **Lisati** (UE,
018159043, enregistrée) couvre notamment les données enregistrées
et livres électroniques, **CLISAVI** (Mexique, 3149879, enregistrée)
couvre l’optique et **S LiSaTi** (Viêt Nam, VN-4-2026-04179, déposée)
vise les circuits intégrés et puces. Les libellés, les territoires et
les usages priment dans l’examen de similarité.
[Lisati](https://www.tmdn.org/tmview/#/tmview/detail/EM500000018159043) ·
[CLISAVI](https://www.tmdn.org/tmview/#/tmview/detail/MX501985013149879) ·
[S LiSaTi](https://www.tmdn.org/tmview/#/tmview/detail/VN500004202604179)

Les rapprochements logiciels publics comprennent **sati**, une liste
de tâches locale pour terminal qui revendique également l’étymologie
pāli, et **sati-go**, un client CLI d’une API TCN. **SATI** est aussi
utilisé pour un projet d’IA locale. **CLISAT** est une dénomination
d’entreprise française dans l’immobilier. Aucun de ces usages publics
n’emploie exactement `Clisati` comme nom de logiciel.
[sati](https://github.com/zmeadows/sati) ·
[sati-go](https://github.com/tcncloud/sati-go) ·
[SATI](https://www.sati-project.org/installer.php?lang=en) ·
[Registre des entreprises](https://recherche-entreprises.api.gouv.fr/search?q=498014372)

| Domaines vérifiés | Résultat au 10 décembre 2026 |
| --- | --- |
| `clisati.com`, `clisati.net` | HTTP 404 auprès de [Verisign .com](https://rdap.verisign.com/com/v1/domain/clisati.com) et [Verisign .net](https://rdap.verisign.com/net/v1/domain/clisati.net). |
| `clisati.fr` | HTTP 404, nom introuvable auprès de [l’Afnic](https://rdap.nic.fr/domain/clisati.fr). |
| `clisati.dev`, `clisati.app` | HTTP 404 et objet absent auprès de [Google Registry .dev](https://pubapi.registry.google/rdap/domain/clisati.dev) et [Google Registry .app](https://pubapi.registry.google/rdap/domain/clisati.app). |
| `clisati.io`, `clisati.org`, `clisati.xyz` | HTTP 404 et objet absent auprès des services [Identity Digital .io](https://rdap.identitydigital.services/rdap/domain/clisati.io), [PIR .org](https://rdap.publicinterestregistry.org/rdap/domain/clisati.org) et [CentralNic .xyz](https://rdap.centralnic.com/xyz/domain/clisati.xyz). Le WHOIS .io indiqué par [l’IANA](https://www.iana.org/domains/root/db/io.html) n’a pas répondu dans le délai de la requête. |
| `clisati.eu` | Consultation sans résultat exploitable via [EURid](https://whois.eurid.eu/en/search/?domain=clisati.eu). |

Une réponse RDAP 404 constate l’absence de fiche publique à cet instant.
La possibilité d’enregistrement dépend notamment des règles de réservation
du registre. Aucune collision publique exacte avec un logiciel tiers n’a
été trouvée. La disponibilité juridique du nom reste indéterminée.
Avant diffusion, compléter DATA INPI puis les similarités orthographiques
et phonétiques dans les territoires visés, notamment pour les logiciels
téléchargeables (9), la formation (41) et les services logiciels (42)
si ces services entrent dans le périmètre.
[Méthode INPI](https://www.inpi.fr/ressources/propriete-intellectuelle/rechercher-une-marque-base-marques) ·
[Classification de Nice](https://nclpub.wipo.int/enfr/)

## Inventaire historique avant le renommage

Inventaire des sources suivies à la base P4.3.1. Les changements sont
répartis selon le [backlog P4.3](../TODO.md#p43--renommage-et-identité-clisati).

| Surface | Références actives et suite prévue |
| --- | --- |
| Module et imports | `go.mod` déclare `github.com/benabot/cli-drill`. 76 fichiers Go à la base importent ce préfixe, dont les tests, sous `cmd/` et `internal/`. P4.3.2 passe à `github.com/benabot/clisati` et vérifie les imports, build et exemples associés. |
| Entrée et binaire | `cmd/cli-drill/main.go`, cible `./cmd/cli-drill`, binaire `cli-drill`, commandes `go run`, `go build` et exemples de `go install`. Cible P4.3.2 `cmd/clisati/` et `clisati`. Le nom du dépôt GitHub est déjà `benabot/clisati`. |
| Cobra et complétions | `internal/app/root.go` déclare `Use: "cli-drill"`. `internal/app/cli_localization.go` utilise ce nom dans le catalogue et les modèles d’aide. La racine alimente aussi les complétions générées Bash, Zsh, Fish et PowerShell. P4.3.2 vérifie l’aide, les scripts générés et la commande interne de complétion. |
| Interfaces et corpus EN/FR | `internal/i18n/{cli,catalog}.go` contient les aides, exemples, libellés et diagnostics dont ceux de reset. `internal/tui/tui.go` fournit la bannière et son titre compact. Le corpus intégré comporte des occurrences dans `02-navigation-shell.yaml`, `06-recherche-fichiers-contenu.yaml` et `12-fichiers-permissions.yaml`. Revoir les exemples actifs en synchronisant consignes, réponses et explications bilingues. Garder les identifiants de chapitres et d’exercices. |
| Stockage | `internal/xdg/xdg.go`, consommé par `internal/app`. Basenames `progress.json` et `preferences.json`. P4.3.2 ajoute la sélection des dossiers. Le nom `cli-drill/` reste nécessaire à la compatibilité. |
| Tests et fixtures | Imports Go, assertions de la racine, aide/complétion, libellés TUI, chemins des tests XDG et appels des scripts `testdata/capture_pty.py` et `testdata/tui_render_pty.py`. Actualiser les attentes actives et conserver les cas synthétiques legacy avec leurs anciens chemins. `testdata/legacy-chapters/` et les références historiques du corpus restent des fixtures. |
| Documentation et GitHub | `README.md` EN/FR, `AGENTS.md`, skill `cli-drill-spec`, état/backlog, `docs/{SPEC,ARCHITECTURE,CURRICULUM}.md`, feuille de route et exemples actifs de `testdata/README.md`. Revoir les URLs de Wiki, Issues, médias et installation. La feuille de route contient aussi des exemples datés sous l’ancienne adresse. La refonte publique, le Wiki bilingue et les démonstrations relèvent de P6. |
| Logo et ressources | `homeASCIIBanner` et `renderHomeBanner` dans `internal/tui/tui.go`, assertions de largeur et rendu dans `internal/tui/tui_test.go`, `docs/assets/cli-drill-hero.webp`, ancre, texte alternatif et intégration dans le README. Bannière et logo définitifs en P4.3.3, palette cyan, menthe et fuchsia conservée. |
| Distribution future | Exemples et cibles dans la feuille de route pour binaires, archives, Homebrew, Debian et installateur macOS. Le checkout de base ne contient aucun workflow GitHub Actions ni configuration GoReleaser suivis. Les artefacts et la distribution restent en P5. |

Les décisions datées, les rapports P0–P4 et S1–S4, leurs commandes de
reproduction, les fixtures historiques et les noms internes nécessaires
à la compatibilité restent sous leur identité d’origine. Le dossier
local `cli-drill`, l’historique Git et le worktree ShellReflex sont
conservés. Un remplacement global du nom toucherait ces références.

## Politique XDG et correction APP-06

- Utiliser `XDG_DATA_HOME` s’il est absolu. Ignorer une valeur vide ou
  relative et utiliser `$HOME/.local/share` si `HOME` est absolu. Une
  base absolue choisie qui échoue au niveau du système de fichiers
  déclenche le diagnostic de stockage habituel, sans seconde destination.
  [XDG Base Directory Specification 0.8](https://specifications.freedesktop.org/basedir/latest/)
- Sans base absolue disponible, refuser les opérations qui nécessitent un
  chemin par défaut, dont `stats`, `train`, `reset --yes` et le
  lancement interactif quand il doit charger la progression. L’aide,
  `chapters` et la génération de complétion restent accessibles. Les
  préférences peuvent être consultées avec les valeurs en mémoire et
  un avertissement. Une modification exige un chemin de préférences valide.
- Garder la priorité de `--progress`, y compris un chemin relatif saisi
  explicitement. Les appelants Go peuvent encore fournir un chemin
  de préférences explicite. Le chemin de progression et celui de
  préférences restent soumis aux contrôles de collision de S1/S2.
- Demander `0700` pour tout parent manquant créé lors d’une écriture
  de progression ou de préférences, y compris pour un chemin
  explicite. Le système applique ses règles de création, dont le masque
  de permissions. Le stockage existant crée les nouveaux fichiers
  ordinaires en `0600` et conserve les permissions historiques des
  fichiers lors d’un remplacement autorisé. Aucun chmod ni changement
  d’ACL sur un répertoire existant. Les conditions S2 de préservation
  et de refus de métadonnées s’appliquent aux fichiers.
- En P4.3.1, le résolveur reste sans écriture et les fichiers restent sous
  `cli-drill/`, avec leurs noms, formats JSON v1 et garanties S1 à S4.
  L’appréciation de la confidentialité d’un répertoire préexistant
  dépend toujours de ses permissions et ACL. Le modèle de stockage
  reste celui d’un répertoire de confiance avec un seul écrivain.

<a id="compatibilite-p432"></a>

## Compatibilité historique mise en œuvre en P4.3.2

Choisir **un seul répertoire par défaut** pour l’ensemble progression et
préférences, une fois par invocation, avant de charger la langue de la CLI.
Examiner uniquement les entrées `clisati/` et `cli-drill/` sous la base
absolue effective. Fonder la sélection sur la présence du répertoire pour
que l’absence d’un fichier, notamment après un reset, ne change pas de source.

| Situation | Comportement |
| --- | --- |
| Nouvelle installation | Sélectionner `$XDG_DATA_HOME/clisati/` ou `$HOME/.local/share/clisati/`. Créer lors de la première écriture explicite ou du premier résultat enregistré. |
| Seul `cli-drill/` existe | Continuer à lire et écrire dans le répertoire historique, sur place. |
| Seul `clisati/` existe | Sélectionner `clisati/`. |
| Coexistence | Sélectionner `clisati/`, même s’il est vide. Afficher un avis EN/FR pour les commandes qui utilisent le stockage et expliquer dans la documentation où retrouver les données historiques. Les fichiers de `cli-drill/` restent intacts. |
| Progression ou préférences partielles | Utiliser le fichier présent dans le répertoire choisi et le défaut en mémoire du fichier manquant. Écrire un fichier manquant dans le répertoire choisi lors de l’action correspondante. Un contenu illisible, étranger ou partiel suit les règles de lecture et de mutation JSON v1 existantes. |
| Chemin explicite | Garder la priorité du chemin de progression fourni via `--progress`. Les préférences gardent le dossier sélectionné, ou leur chemin explicite fourni par l’appelant Go. Vérifier les collisions entre les destinations effectives. |
| Base invalide ou accès incertain | Appliquer la politique XDG précédente. Pour les entrées de dossiers, distinguer absence effective et échec d’accès. En présence d’un objet incompatible, d’un lien cassé ou d’une erreur de vérification, signaler le chemin concerné et bloquer la résolution par défaut requise. Deux entrées qui désignent le même répertoire physique bloquent également les chemins par défaut, car un reset toucherait la même progression par les deux chemins. Les parents et fichiers réels suivent les contrôles de stockage S1/S2. |

La sélection regroupe la progression et les préférences et évite une
fusion ou une copie automatique. Le reset agit sur la progression
effectivement sélectionnée. L’ancien binaire continue de cibler son
propre dossier. En cas de coexistence, `clisati stats --progress /chemin/vers/cli-drill/progress.json`
permet de consulter l’historique avec le chemin absolu correspondant.
`--progress` ne sélectionne que la progression. Toute copie éventuelle
reste une opération volontaire sous le contrôle de l’utilisateur.

<a id="validation-p431"></a>

## Résultats de validation de P4.3.1

Exécution native sur macOS ARM64 avec Go 1.27.5. Le module déclare
toujours Go 1.23.0. Tous les jeux de données étaient synthétiques.

| Contrôle | Résultat |
| --- | --- |
| TDD XDG, progression et CLI | RED observé sur `dc8a9c7` avant correction. Les deux chemins acceptaient une base relative ou se repliaient sur le répertoire courant. La sauvegarde en progression créait des parents en `0755` et les commandes ne signalaient pas l’absence de base valide. GREEN après correction avec `go test ./internal/xdg ./internal/progress ./internal/app -run 'TestDataFilesUseSeparateLocations\|TestSaveCreatesParentDirectories\|TestCLIWithoutAbsoluteDataHome' -count=1`. |
| Go | `go test ./...`, `go test -count=1 ./...`, `go vet ./...` et `go build -mod=readonly ./...` réussis. Formatage vérifié avec `gofmt -l` sur les Go modifiés. |
| Binaire temporaire | Aide et complétion Fish EN/FR, repli XDG relatif vers un HOME synthétique, création du stockage aux modes attendus, refus sans base valide et enregistrement vers un chemin relatif explicite vérifiés. |
| Documentation et dépôt | Liens locaux introduits ou modifiés, cohérence des statuts S1–S4, périmètre et `git diff --check HEAD` contrôlés. Les deux nouveaux fichiers font l’objet d’un contrôle équivalent hors index. |

Le 10 décembre 2026, avant toute modification du code pour P4.3.2,
`GOTOOLCHAIN=go1.23.0 go version` a confirmé `go1.23.0 darwin/arm64`
sur la base publiée `d2e9ca7`. `GOTOOLCHAIN=go1.23.0 go test -count=1 ./...`
et `GOTOOLCHAIN=go1.23.0 go build -mod=readonly ./...` ont réussi.

La recette est automatisée. Linux et BSD n’ont pas été validés
nativement dans ce lot. Les limites S1 à S4 et le contrôle différentiel
final avant diffusion restent suivis dans le [bilan de l’audit](SECURITY_AUDIT.md).

## Surfaces mises à jour en P4.3.2

Le module, les imports et le point d’entrée utilisent `github.com/benabot/clisati`
et `cmd/clisati/`. Le binaire et la racine Cobra s’appellent `clisati`.
Les textes CLI et TUI EN/FR, les scripts PTY et trois exemples du corpus
utilisent le nouveau nom. L’accueil TUI affiche le titre textuel Clisati
dans la palette cyan, menthe et fuchsia. L’ancienne image du README est
conservée dans `docs/assets/cli-drill-hero.webp`. Elle a été retirée de
l’en-tête du README dans l’attente de l’identité visuelle P4.3.3.

Le chemin XDG `cli-drill/`, le préfixe interne `.cli-drill-` des fichiers
temporaires de stockage, les fixtures historiques, les décisions et rapports
datés ainsi que les chemins locaux du dépôt et du worktree ShellReflex
conservent leurs noms.

<a id="validation-p432"></a>

## Résultats de validation de P4.3.2

Validation le 10 décembre 2026 sur macOS ARM64, avec données synthétiques
et environnements HOME/XDG isolés pour le binaire.

| Contrôle | Résultat |
| --- | --- |
| TDD et stockage historique | RED observé sur P4.3.1 puis GREEN. Installation neuve, dossiers seul ou coexistants, fichiers partiels, choix stable pour l’invocation, accès refusé, objet incompatible, lien cassé, alias du même dossier, chemin explicite, collision et reset. Les fixtures utilisent le schéma historique JSON v1. Le cas des deux alias a également été vérifié en RED avant sa correction. |
| Go 1.27.5 | `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...` et `go mod verify` réussis. |
| Go 1.23.0 après renommage | `GOTOOLCHAIN=go1.23.0 go version` a confirmé `go1.23.0 darwin/arm64`. `GOTOOLCHAIN=go1.23.0 go test -count=1 ./...` et `GOTOOLCHAIN=go1.23.0 go build -mod=readonly ./...` ont réussi. La directive `go 1.23.0` est conservée. |
| Binaire `clisati` | Douze aides par langue et les commandes publiques testées. Bash, Zsh, Fish et PowerShell générés dans les deux langues, avec vérification de leur enregistrement pour `clisati`. Syntaxe Bash et Zsh validée et requête Cobra `__complete` vérifiée. La consultation historique, le reset, `--progress` et la création `0700`/`0600` ont été contrôlés. |
| TUI et S1 à S4 | `capture_pty.py` et `tui_render_pty.py` réussis. Titre Clisati affiché en EN/FR avec et sans couleurs. Redimensionnement, pagination, retour au shell, capture, collage et diagnostics vérifiés sous PTY. Deux essais TUI avec le chemin par défaut ont vérifié la langue et la sauvegarde, avec `cli-drill/` seul puis en coexistence avec `clisati/` vide. Les suites de stockage couvrent les refus S1/S2 et les suites CLI/TUI couvrent les protections S3/S4. |
| Corpus | 13 chapitres, 446 exercices, 99 QCM et 18 captures. Les clés des chapitres et exercices sont identiques à `d2e9ca7`. Les seuls changements du corpus sont les trois usages du nom. |
| Formatage et périmètre | `gofmt -l` sans résultat sur les fichiers Go du lot, `git diff --check HEAD` réussi et nouveau chemin de `main.go` contrôlé hors index. Liens locaux modifiés contrôlés, index vide et `go.sum` identique à la base. |

Les scripts Fish et PowerShell ont été vérifiés à la génération. Leur
exécution native et les essais physiques au clavier restent hors de cette
validation automatisée. Linux et BSD n’ont pas été validés nativement.
Les limites S1 à S4 restent documentées dans le [bilan de l’audit](SECURITY_AUDIT.md).
Le mainteneur accepte ces validations et leurs limites. La disponibilité
juridique de Clisati reste à vérifier avant le lancement public.

À la clôture documentaire, le lot comprend 102 fichiers modifiés et le
déplacement de `cmd/cli-drill/main.go` vers `cmd/clisati/main.go`.

## Suite de la transition après P4.3.2

L’identité provisoire de P4.3.2 a été remplacée par Slant Spectrum, son
accueil adaptatif et les bannières du README. Le mainteneur a accepté
P4.3.3 puis l’a publiée sur `dev` à `2cfec30`.
[Charte](BRAND.md) · [Acceptation et publication](DECISIONS.md#publication-p433).

Le mainteneur a accepté P4.3.4, qui harmonise les références actives, et
l’a intégrée et publiée sur `dev` à `d32f68b`.
[Acceptation P4.3.4](DECISIONS.md#acceptation-p434).

<a id="validation-p435"></a>

## Validation finale P4.3.5

Le 11 décembre 2026, la branche `test/p435-clisati-final-validation` a été
validée à partir de `d32f68b36252955dfb271be1c46f8fedfe27ec24`. `HEAD`,
`dev` et la référence locale `origin/dev` pointaient vers ce commit.
`git ls-remote --exit-code origin refs/heads/dev` a confirmé sa publication.

La campagne s’est déroulée nativement sur macOS 27.2.1 (26B131), ARM64,
avec un utilisateur non privilégié. Les essais du binaire ont utilisé des
données synthétiques, des répertoires XDG isolés et un binaire conservé
hors de ces répertoires. Le rejeu a utilisé Python 3.15.3, Node 26.15.0
et `@xterm/headless` 6.0.0, déjà disponibles.

| Contrôle | Résultat local |
| --- | --- |
| Go 1.27.5 | `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...` et `go mod verify` réussis. |
| Go 1.23.0 | Version `darwin/arm64` confirmée. `go test -count=1 ./...` et `go build -mod=readonly ./...` ont réussi avec `GOTOOLCHAIN=go1.23.0`. |
| Renommage | Module `github.com/benabot/clisati`, entrée `cmd/clisati/` et binaire Mach-O ARM64 `clisati` vérifiés. Démarrage en anglais, sélection et persistance du français, aides et diagnostics EN/FR confirmés avec le binaire. Les surfaces actives examinées emploient Clisati. Les mentions de `cli-drill` liées à la compatibilité XDG, aux documents et ressources historiques, aux ancres et aux fixtures restent valides. Le préfixe temporaire interne `.cli-drill-` subsiste dans le stockage. |
| Complétions | Bash, Zsh, Fish et PowerShell générées dans les deux langues. Noms techniques vérifiés avec `__complete`. Syntaxe vérifiée avec Bash 5.3.20 et Zsh 5.9. Fish et PowerShell étaient absents. Aucune complétion interactive dans un shell. |
| Parcours et corpus | Les suites Go existantes couvrent CLI et TUI, Apprendre et Réviser, réponses textuelles et QCM, préférences, modules, statistiques et progression. Elles confirment 13 chapitres, 446 exercices, 99 QCM, 18 captures et 3 réponses naturelles localisées. Les identifiants de chapitres et d’exercices et leur ordre dans les fichiers sont identiques à la base pré-renommage `d2e9ca7`. |
| Capture sous PTY | [Suite existante](../testdata/capture_pty.py) réussie. Elle exerce le mode brut avec injection de touches, les parcours texte et mixtes, le passage FR → EN → FR, les diagnostics localisés, la sauvegarde et la restauration du terminal après sortie et signaux. |
| Rendu sous PTY | [Suite existante](../testdata/tui_render_pty.py) réussie dans ses huit variantes. EN sur fond sombre simulé et FR sur fond clair simulé, chacun en True Color, 256 couleurs, 16 couleurs et `NO_COLOR`. Slant Spectrum, menu, redimensionnement, pagination et retour au shell vérifiés. |
| Données | Les suites Go existantes valident la lecture historique des préférences et de la progression JSON v1, la conservation des acquis entre langues, la sélection XDG de `clisati/` et l’usage de `cli-drill/` seul, ainsi que la priorité de `clisati/` en coexistence. Elles vérifient la conservation des données sur place, les consultations sans écriture, `--progress`, la sauvegarde et les refus de reset. |
| Identité et documentation | Cohérence du nom, des slogans, du corpus et des commandes dans le logiciel, le README et les références actives. Variante claire de repli, alternative textuelle et deux SVG du README vérifiés localement. Liens et ancres modifiés contrôlés et `git diff --check HEAD` réussi. |

La recette physique P4.3.3 reste la preuve pour Terminal macOS sur fond
blanc, Ghostty sur fonds colorés et iTerm sur fond noir, avec
redimensionnement dynamique et `NO_COLOR` sur fonds clair et sombre.
Le pied de page légèrement pâle sur blanc reste la réserve visuelle
acceptée en P4.3.3. La détection du fond s’effectue au lancement, avec
repli sombre en l’absence de fond clair détecté. Le contraste dépend du
fond réel et de sa transparence, ainsi que des palettes indexées.
[Recette physique](DECISIONS.md#acceptation-p433) · [Charte](BRAND.md#bannière-terminal).

Les trois réserves P4.3.4 restent non bloquantes. Le lien du rapport
historique P3.1 vers l’ancien point d’entrée est cassé. Le navigateur TUI
permet la recherche par chapitre et ne propose pas de navigation par
famille. La bannière sombre du README attend sa validation visuelle
humaine sur GitHub. [Réserves acceptées](DECISIONS.md#acceptation-p434).

La qualification native macOS AMD64, Linux ARM64/AMD64 et BSD ainsi que
l’autonomie complète des binaires distribués relèvent de P5.
Le 11 décembre 2026, le mainteneur a accepté localement P4.3.5 et l’ensemble
des résultats de validation de la transition Clisati, avec les réserves
et limites ci-dessus. P4.3 sera définitivement clôturée après intégration
et publication de P4.3.5 sur `dev`.
[Décision d’acceptation](DECISIONS.md#acceptation-p435).

La prochaine mission est
[P5.0 — Politique Git et versionnement des releases](../TODO.md#p50-politique-git-versionnement).
