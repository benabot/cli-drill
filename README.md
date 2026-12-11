<div align="center">

# Clisati

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/clisati-readme-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/brand/clisati-readme-light.svg">
  <img src="docs/assets/brand/clisati-readme-light.svg" alt="Clisati — Make your terminal second nature.">
</picture>

**Learn the terminal by doing.**

[![License MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[Français](#français) · [English](#english) · [État du projet](PROJECT_STATE.md) · [Recette P2.6](docs/P26_FINAL_ACCEPTANCE.md)

</div>

## Français

Clisati est un entraînement local à la pratique du terminal. Le corpus
embarqué propose **446 exercices bilingues dans 13 chapitres**, dont **99 QCM**
et **18 captures de raccourcis**. Il couvre Unix, l’édition de ligne dans Bash
et Zsh, Git et des outils CLI optionnels. Les commandes saisies comme réponses
sont corrigées comme du texte. Le corpus et l’interface suivent la langue choisie.

<a id="installer-cli-drill"></a>
<a id="installer-clisati"></a>

### Installation locale

Depuis la racine du dépôt :

```sh
go run ./cmd/clisati
```

Clisati est en prérelease. Pour compiler depuis les sources, utiliser
Go 1.26.0 ou ultérieur, de préférence le dernier correctif d’une branche
maintenue. La première compilation peut nécessiter le téléchargement des
dépendances. Le binaire local qualifié sur macOS ARM64 fonctionne hors
ligne, avec son corpus embarqué et sans shell ni outil tiers requis.
La TUI et la capture exigent un terminal compatible en entrée et en
sortie. Pour un entraînement textuel, utiliser `go run ./cmd/clisati train`
depuis les sources, ou `clisati train` avec le binaire. Pour identifier un
build, utiliser `go run ./cmd/clisati --version` ou `clisati --version`.
Un build local affiche `dev` et le SHA Git disponible, ou `unknown`.

<a id="demarrage-rapide"></a>

### Démarrage rapide

**Start training** (**Commencer**) sélectionne le premier chapitre textuel
éligible. **Browse chapters** (**Parcourir les chapitres**) permet de chercher
avec `/` et d’ouvrir une fiche avec Entrée. Dans la fiche, utiliser `d` pour
le niveau, `m` pour le mode, `a` pour le format et Entrée pour lancer.
Utiliser `PgUp` et `PgDn` pour lire les contenus longs, `h` pour l’aide
de navigation et Échap pour revenir.

Pour coller une réponse textuelle ou remplir le filtre actif, utilise le
collage du terminal, par exemple Cmd+V sur macOS ou Ctrl+Maj+V dans de
nombreux terminaux Linux. Le raccourci Ctrl+V transmis à l’interface
affiche un rappel dans ces champs. Colle une seule ligne et valide avec
Entrée. Les collages signalés par le terminal sont ignorés pendant la
capture de raccourcis. [Limites et comportement](docs/CLIPBOARD_SAFETY.md).

```sh
go run ./cmd/clisati chapters
go run ./cmd/clisati train
go run ./cmd/clisati train 00-premiers-pas --mode review
go run ./cmd/clisati train 14-recherche-texte-unix --difficulty intermediate --all
go run ./cmd/clisati stats
go run ./cmd/clisati prefs
go run ./cmd/clisati help train
```

Le format court propose jusqu’à six exercices par lot. Dans ce format,
**Apprendre** sélectionne les exercices non acquis. **Réviser** mélange
tous les exercices éligibles. Le format intégral (`a` ou `--all`) réunit
tout le filtre en un lot, acquis compris, dans l’ordre du mode choisi.
Après la correction et l’explication, avancer jusqu’au bilan.
Lorsque le bilan propose une action, `c` continue s’il reste des exercices,
`r` reprend les erreurs du lot et `q` termine. En CLI textuelle, valider la lettre par Entrée.

**Keyboard shortcuts** (**Raccourcis clavier**) donne accès à la capture
dédiée. Elle exige un terminal compatible et dépend des octets transmis
par le clavier et l’émulateur. Pour désactiver les couleurs, lancer avec
`NO_COLOR=1`. La première diffusion vise macOS et Linux sur ARM64 et
AMD64. Les BSD restent expérimentaux et Windows est hors du périmètre
initial. La qualification des artefacts de distribution reste prévue
en P5.2/P5.3.
[Matrice de compatibilité](docs/COMPATIBILITY.md).

### Préférences et progression

L’anglais et le niveau `beginner` sont les choix initiaux. Sans fichier de
préférences, Git essentiel est le seul module actif. Les modules proviennent
du corpus et peuvent être activés sans installer les outils enseignés.
Ouvrir **Preferences** (**Préférences**) avec `p` depuis l’accueil,
modifier le réglage sélectionné avec Entrée et sauvegarder avec `s`.

```sh
go run ./cmd/clisati prefs --enable fd
go run ./cmd/clisati prefs --language fr
go run ./cmd/clisati prefs --language en
```

**My progress** (**Ma progression**) et `stats` montrent les acquis du
filtre actif et les totaux historiques. Les réponses soumises sont
enregistrées dans un JSON v1 commun aux deux langues. Après interruption,
Apprendre en format court recalcule la sélection depuis les acquis.
Le curseur, l’ordre et les erreurs de la visite restent en mémoire.

Clisati conserve `progress.json` et `preferences.json` dans un même dossier.
La base est `$XDG_DATA_HOME` si la variable contient un chemin absolu,
ou `$HOME/.local/share` si `HOME` est absolu. Une nouvelle installation
utilise `clisati/`. Si seul `cli-drill/` existe, Clisati continue de l’utiliser
sur place. Si les deux dossiers sont distincts, `clisati/` est prioritaire
même vide et les commandes de stockage affichent un avis. Si les deux chemins
désignent le même dossier ou que l’emplacement par défaut est indisponible,
Clisati le signale et refuse d’utiliser ce chemin par défaut. Pour consulter
une ancienne progression conservée dans `cli-drill/`, lancer `clisati stats --progress /chemin/vers/cli-drill/progress.json`
avec le chemin correspondant. [Règles de compatibilité](docs/CLISATI_TRANSITION.md#compatibilite-p432).

À la création, Clisati demande les modes `0700` pour les répertoires
manquants et `0600` pour les nouveaux fichiers. Utiliser un répertoire
local de confiance et un seul processus écrivain par fichier.
L’entraînement et `reset --yes` ne modifient qu’un fichier ordinaire à lien
unique reconnu comme progression
JSON v1. Une première sauvegarde crée un fichier privé si la
destination est toujours absente. Un fichier étranger, ambigu, trop
volumineux ou modifié en cours d’enregistrement reste intact en cas de
refus. Une cible absente est déjà réinitialisée. Les liens symboliques
terminaux sont refusés à la lecture. Les préférences ont leur propre
format et leur propre fichier. Sur NetBSD, la sauvegarde exige un volume
FFS dont le système confirme que les ACL POSIX.1e et NFSv4 sont désactivées.

## English

Clisati is a local terminal trainer. The built-in corpus offers **446
bilingual exercises across 13 chapters**, including **99 multiple-choice
questions** and **18 live shortcut exercises**. It covers Unix, Bash and Zsh
line editing, Git and optional CLI tools. Submitted commands are checked as
text. The interface and lessons follow the selected language.

### Installation

From the repository root:

```sh
go run ./cmd/clisati
```

Clisati is in prerelease development. To build from source, use Go 1.26.0
or later, preferably the latest patch of a supported branch. The first
build may need to download dependencies. The local binary tested on
macOS ARM64 runs offline with its built-in corpus and requires no shell
or third-party tools. The TUI and live capture require a compatible
terminal for both input and output. For text training, run
`go run ./cmd/clisati train` from source or `clisati train` with the binary.
Use `go run ./cmd/clisati --version` or `clisati --version` to identify a
build. A local build reports `dev` and its Git SHA when available, or
`unknown`.

### Quick start

**Start training** (**Commencer**) selects the first eligible text chapter.
**Browse chapters** (**Parcourir les chapitres**) lets you search with `/`
and open a chapter with Enter. On the chapter screen, use `d` for difficulty,
`m` for mode, `a` for format and Enter to start. Use `PgUp` and `PgDn` to
read long content, `h` for navigation help and Escape to go back.

To paste a text answer or fill the active filter, use your terminal’s
paste action, such as Cmd+V on macOS or Ctrl+Shift+V in many Linux
terminals. Ctrl+V sent to the interface shows a reminder in those fields.
Paste a single line and press Enter to submit. Pastes marked by the
terminal are ignored during shortcut capture.
[Behaviour and limits](docs/CLIPBOARD_SAFETY.md).

```sh
go run ./cmd/clisati chapters
go run ./cmd/clisati train
go run ./cmd/clisati train 00-premiers-pas --mode review
go run ./cmd/clisati train 14-recherche-texte-unix --difficulty intermediate --all
go run ./cmd/clisati stats
go run ./cmd/clisati prefs
go run ./cmd/clisati help train
```

The short format contains up to six exercises per batch. In this format,
**Learn** focuses on exercises you have yet to master. **Review** shuffles
all eligible exercises. The full format (`a` or `--all`) puts the whole
filtered set in one batch, including previously completed exercises, in the
order set by the mode. Read the feedback and explanation, then advance to the
summary. When it offers an action, use `c` to continue if exercises remain,
`r` to review mistakes from the batch and `q` to finish. In the text CLI, press Enter after the letter.

**Keyboard shortcuts** (**Raccourcis clavier**) opens the dedicated capture
path. It requires a compatible terminal and depends on the bytes sent by the
keyboard and terminal emulator. Set `NO_COLOR=1` to disable colours. The
first release targets macOS and Linux on ARM64 and AMD64. BSD is experimental
and Windows is outside the initial release scope. Distribution artefacts
will be qualified in P5.2/P5.3.
[Compatibility matrix](docs/COMPATIBILITY.md).

### Preferences and progress

English and `beginner` are the initial defaults. With no preferences file,
Git Essentials is the only enabled module. Modules come from the corpus
and can be enabled without installing the tools they teach. Open **Preferences**
(**Préférences**) with `p` from the home screen, use Enter to change the selected
setting and save with `s`.

```sh
go run ./cmd/clisati prefs --enable fd
go run ./cmd/clisati prefs --language fr
go run ./cmd/clisati prefs --language en
```

**My progress** (**Ma progression**) and `stats` show progress for the active
filter and historical totals. Submitted answers are recorded in JSON v1 shared
by both languages. After you exit, the next short Learn visit uses your saved
progress to select exercises afresh. The visit cursor, order and mistakes stay
in memory.

Clisati keeps `progress.json` and `preferences.json` in one directory.
It uses `$XDG_DATA_HOME` as the base when it contains an absolute path,
or `$HOME/.local/share` when `HOME` is absolute. New installations use `clisati/`.
If only `cli-drill/` exists, Clisati continues to use it in place. If both
directories exist and are distinct, `clisati/` takes priority even when empty,
and commands that use storage print a notice. If both paths resolve to the
same directory or the default location is unavailable, Clisati reports the
problem and refuses to use the default path.
To view your old progress in `cli-drill/`, run
`clisati stats --progress /path/to/cli-drill/progress.json` with the actual path.
[Compatibility rules](docs/CLISATI_TRANSITION.md#compatibilite-p432).

Clisati requests mode `0700` for missing directories and `0600` for new
files. Use a trusted local directory and one writer per file.
Training and `reset --yes` only change a regular file with one link that is
recognized as JSON v1 progress. The first save creates a private
file if the destination is still absent. A refused save leaves foreign,
ambiguous, oversized or concurrently changed data intact. Missing progress
is already reset. Reads refuse final symbolic links. Preferences use their
own format and file. On NetBSD, saving requires an FFS volume for which the
system confirms that both POSIX.1e and NFSv4 ACLs are disabled.

<a id="development"></a>
<a id="developper-et-contribuer"></a>

## Développement / Development

```sh
go build -mod=readonly ./...
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
```

Pour proposer une correction, décrire le problème et les validations effectuées.
To propose a fix, describe the issue and include your verification results.
[Issues](https://github.com/benabot/clisati/issues) · [Sécurité / Security](SECURITY.md) · [CI et distribution](docs/RELEASE.md#p522-ci).

[Spécification](docs/SPEC.md) · [Architecture](docs/ARCHITECTURE.md) · [Décisions](docs/DECISIONS.md) · [Backlog](TODO.md) · [Consignes](AGENTS.md)

## Licence / License

Clisati est sous [licence MIT](LICENSE), © 2026 Benoît Abot.
Les dépendances et ressources tierces conservent leurs licences.
[Notices tierces](THIRD_PARTY_NOTICES.md).

Clisati is licensed under the [MIT License](LICENSE), © 2026 Benoît Abot.
Third-party dependencies and resources retain their respective licenses.
[Third-party notices](THIRD_PARTY_NOTICES.md).

Créé par / Created by [benabot](https://github.com/benabot).
