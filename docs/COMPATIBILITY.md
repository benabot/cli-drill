# Compatibilité de Clisati

Clisati est en développement prérelease. Résultats P5.1 du 11 décembre 2026,
sur `feat/p51-license-platforms`, base `4ba82ab`. Les preuves ci-dessous
portent sur des binaires locaux et ont été acceptées dans ce périmètre.
P5.1 est intégrée et publiée sur `dev` à `e6334c4` et `13a1019`.
Le mainteneur a accepté la qualification locale P5.1.1 le 11 décembre 2026
et a intégré et publié le lot sur `dev` à `cae098d`.
Le support officiel dépend de la qualification des artefacts candidats
et de leurs canaux de distribution.

## Go et binaires

Le module `github.com/benabot/clisati` déclare **Go 1.26.0**. Go maintient
les deux branches les plus récentes. **Go 1.26.12** et **Go 1.27.5**,
disponibles le 8 décembre 2026, sont les correctifs testés. La directive
`go` fixe le plancher. La campagne utilise le correctif maintenu de la
branche minimale, et le maximum déclaré par les dépendances est 1.23.0.
Le correctif initial exact 1.26.0 n’a pas été exécuté.
Les preuves avec Go 1.23.0 dans la transition Clisati sont historiques.
P5.2.1 retient Go 1.27.5 pour produire les snapshots. P5.2.2 utilise
1.26.12 et 1.27.5 en CI. Les planchers système restent à qualifier
sur des environnements correspondant à ces versions minimales.
[Politique et historique Go](https://go.dev/doc/devel/release) ·
[Versions téléchargeables](https://go.dev/dl/) ·
[Directive go](https://go.dev/ref/mod#go-mod-file-go).

| Cible envisagée | Résultat local avec Go 1.26.12 et 1.27.5 | Qualification restante |
| --- | --- | --- |
| macOS ARM64 | Build et exécution natifs sur macOS 27.2.1 Apple Silicon. Tests Go, CLI/TUI et capture sous PTY réussis. | Tester le plancher macOS retenu et les artefacts signés et installés. |
| macOS AMD64 | Compilation croisée et inspection Mach-O. | Exécution native sur Intel, incluant la qualification des artefacts et de l’installateur. |
| Linux ARM64 | Compilation croisée et inspection ELF. | Exécution native, CLI/TUI, capture et stockage sur un volume retenu pour le support. |
| Linux AMD64 | Compilation croisée et inspection ELF. | Exécution native, CLI/TUI, capture et stockage sur un volume retenu pour le support. |

FreeBSD, NetBSD, OpenBSD et DragonFly restent **expérimentaux**. Aucune
qualification BSD native n’a été réalisée pendant P5.1. Windows et les
autres cibles sont hors du périmètre initial.

Les huit binaires ont été construits avec `CGO_ENABLED=0`, `GOAMD64=v1`
pour x86-64 et `GOARM64=v8.0` pour ARM64, sans extension obligatoire
ajoutée au paramètre ARM64. `file`, `go version -m`, `otool` et
`llvm-readelf` ont confirmé le format, l’architecture et les paramètres
applicables. Les ELF Linux sont statiques, sans interpréteur ELF ni entrée
`DT_NEEDED`. Les Mach-O macOS chargent les bibliothèques système
`/usr/lib/libSystem.B.dylib` et `/usr/lib/libresolv.9.dylib` même avec
CGO désactivé. Le contrôle `-race` est une validation Go distincte des
builds de ces binaires. L’[inventaire P5.1.1](#p511-execution) détaille les
dépendances d’exécution.
[Niveaux CPU Go](https://go.dev/wiki/MinimumRequirements#architectures) ·
[Critères P5.1.1](../TODO.md#p511-shell-independence).

### Prérequis système et parcours

- **macOS.** Le plancher de Go 1.26 est Monterey 12 et celui de Go 1.27
  est Ventura 13. Les Mach-O inspectés déclarent respectivement `minos
  12.0` et `13.0` pour les deux architectures. Ces planchers n’ont pas
  fait l’objet d’une exécution locale.
  [Minimums Go](https://go.dev/wiki/MinimumRequirements#macos-ne-os-x-aka-darwin) ·
  [Go 1.26](https://go.dev/doc/go1.26#darwin) ·
  [Go 1.27](https://go.dev/doc/go1.27).
- **Linux.** Go indique un minimum générique de noyau 3.2. La première
  sauvegarde de Clisati exige en plus `renameat2(RENAME_NOREPLACE)` sur le
  volume qui reçoit les données. Le support amont commence à 3.15 pour
  ext4, 3.17 pour btrfs et tmpfs, et 4.0 pour XFS. Le noyau et le volume
  effectivement pris en charge restent à qualifier nativement avec la
  candidate. Une publication non disponible est signalée comme un refus.
  [Minimum Linux de Go](https://go.dev/wiki/MinimumRequirements#linux) ·
  [rename(2)](https://man7.org/linux/man-pages/man2/rename.2.html).
- **Stockage.** Utiliser un répertoire local de confiance et un seul
  processus écrivain par fichier. Le chemin par défaut exige une base
  absolue `XDG_DATA_HOME`, ou un `HOME` absolu pour le repli. Les écritures
  préservent les règles de reconnaissance JSON v1 et de métadonnées.
  Les limites par système de fichiers sont précisées ci-dessous.
  [Règles XDG](CLISATI_TRANSITION.md#compatibilite-p432) ·
  [Contrat S2](STORAGE_WRITE_SAFETY.md).
- **Terminal.** La TUI et la capture ont besoin d’un terminal compatible
  en entrée et en sortie. Le mode textuel reste disponible sans capture
  et `NO_COLOR=1` désactive les couleurs. L’émulateur, son réglage et le
  clavier conditionnent les octets reçus. La campagne PTY injecte des
  octets et simule des capacités terminal.
  [Spécification des parcours](SPEC.md#8-terminal-sécurité-et-fonctionnement-local).

<a id="p511-execution"></a>

## P5.1.1 — Autonomie du binaire local

Campagne du 11 décembre 2026 sur `audit/shell-compatibility`, base
`13a1019fc7f62760adada38ad3684aec7c207c04`. Binaire natif local sur macOS
27.2.1 (26B131), Apple Silicon, construit avec Go 1.27.5.

```sh
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOARM64=v8.0 \
  go build -mod=readonly -o /chemin/temporaire/clisati ./cmd/clisati
```

`file`, `go version -m` et `otool -L` confirment l’architecture, la révision,
les options et les deux bibliothèques système mentionnées pour P5.1.
Les inspections des autres binaires sont reprises de P5.1.

### Dépendances d’exécution

| Rôle | Constat |
| --- | --- |
| Nécessaire | Un système et une architecture compatibles. Pour enregistrer, un répertoire de données accessible en écriture sur un volume compatible. Les Mach-O utilisent `libSystem.B.dylib` et `libresolv.9.dylib` de macOS. Les ELF Linux P5.1 sont statiques. |
| Incorporé au binaire | Le runtime Go et 23 modules Go tiers, dont huit directs. Cobra/pflag pilotent la CLI, YAML charge les données, Bubble Tea/Bubbles et les bibliothèques d’affichage, de largeur et d’ANSI animent la TUI, et les interfaces Unix fournissent les contrôles TTY et de stockage. Le corpus YAML bilingue est intégré par `go:embed`, et le dessin textuel par le code de la TUI. [Modules et versions](../THIRD_PARTY_NOTICES.md#composants-go-des-binaires-inspectés) · [Embarquement](../data/defaults.go). |
| Facultatif | Un terminal avec TTY en entrée et sortie pour la TUI et la capture dédiée, et les capacités de couleur ou de collage transmises par ce terminal. tmux peut transporter cette interaction. Cobra peut émettre les scripts de complétion des shells pris en charge à la demande. |
| Compilation et tests | Une toolchain Go et les modules pour compiler depuis les sources. Python pilote les PTY, Node et `@xterm/headless` rejouent les trames de rendu, et l’outillage C de l’hôte sert à la validation `-race`. Un test Darwin invoque `/bin/chmod` pour préparer une ACL synthétique. [Notices pour l’outillage](../THIRD_PARTY_NOTICES.md#compilation-développement-et-tests). |
| Enseignement | Les commandes Unix et shell et les modules tels que Git, fd, fzf, rg ou micro servent de sujets d’exercice. L’activation d’un module sélectionne les leçons correspondantes. |

`go list -deps -json` sous `CGO_ENABLED=0` sélectionne 191 paquets pour
Darwin ARM64 et 192 pour Linux ARM64, avec les mêmes 23 modules tiers et
aucun fichier CGO sélectionné. Les sources sélectionnées et les symboles
du Mach-O ont été examinés. Le code de production de Clisati n’appelle
ni `os/exec`, ni `exec.Command`, `exec.CommandContext` ou `exec.LookPath`.
Les usages transitifs se répartissent ainsi.

- **Presse-papiers.** `bubbles/textinput` importe `atotto/clipboard` v0.1.4.
  Le Mach-O contient encore son chemin de lecture qui pourrait appeler
  `pbpaste`. S3 a retiré les appels applicatifs et désactivé les
  raccourcis Bubbles qui déclenchaient ce chemin. Le test PTY à sentinelles
  est de nouveau passé dans le filtre et la réponse. Sur Linux, la
  source sélectionnée montre que l’initialisation d’`atotto/clipboard`
  consulte éventuellement `WAYLAND_DISPLAY` et cherche des utilitaires
  avec `exec.LookPath`. Leur absence est tolérée et la recherche
  n’exécute aucun utilitaire. Les chemins de lecture et d’écriture de
  la bibliothèque pourraient en lancer sur appel. La recette Linux
  reste à faire sur la candidate. [Preuves S3](CLIPBOARD_SAFETY.md).
- **Terminal.** Bubble Tea fournit `ExecProcess`, que Clisati n’utilise
  pas. `colorprofile` contient une sonde facultative `tmux info` appelée
  depuis sa propre détection de profil. Le chemin de rendu Clisati utilise
  Lip Gloss/termenv, et la sonde `colorprofile` est absente des symboles
  du Mach-O local. La TUI a fonctionné dans un vrai tmux avec `PATH` vide.
- **Réseau.** Aucun appel applicatif de connexion, écoute, résolution DNS
  ou client HTTP relevé. `net` est dans le graphe via pflag, dont les
  types réseau analysent des adresses, et `net/url` est notamment utilisé
  par ANSI pour construire des URI de terminal. Ni ces imports ni la
  présence de `libresolv` n’établissent une connexion. Le test hors ligne
  ci-dessous éprouve ce comportement par l’exécution.

Clisati utilise `XDG_DATA_HOME`, ou `HOME` pour le repli, pour les
données locales. `TERM` et `NO_COLOR` pilotent des choix applicatifs.
Le rendu tient aussi compte de variables héritées telles que `COLORTERM`,
`TERM_PROGRAM`, `COLORFGBG` et `CLICOLOR*`. La chaîne de largeur Unicode
peut lire `LC_ALL`, `LC_CTYPE`, `LANG` et `RUNEWIDTH_EASTASIAN`.
Les sources transitives offrent aussi la consultation de terminfo
système ou utilisateur et de `TERMINFO`/`TERMINFO_DIRS`. La TUI locale
avec `TERM` absent a fonctionné en monochrome. La langue des leçons et de
l’interface suit la préférence Clisati, même avec `LANG=C`. Les
commandes de complétion Cobra ont leurs propres variables facultatives,
dont `BASH_COMP_DEBUG_FILE` pour leur journal de débogage.
Aucun chemin applicatif de lecture des profils shell ou de Readline
n’a été relevé, et `SHELL` ne sélectionne aucun comportement Clisati.

### Lancement et fonctionnement hors ligne

Chaque essai CLI utilise un dossier de travail vide hors du dépôt, un
`HOME` et des répertoires XDG synthétiques. Le parcours commun vérifie
l’aide, les 13 chapitres et leurs 446 exercices, la première réponse
`pwd`, un QCM Readline, le JSON v1 et les statistiques, ainsi que la
persistance d’une préférence française suivie d’une réponse en français.

| Lancement | Mode et environnement | Résultat |
| --- | --- | --- |
| Direct, par chemin absolu | Aucun shell intermédiaire. `PATH` vide, `SHELL` absente. | Parcours commun réussi. |
| Direct sous confinement macOS | `PATH` vide, `SHELL` pointe sur un chemin inexistant. | Parcours commun, module facultatif fd, TUI et capture PTY réussis hors ligne. |
| Bash 3.2.57 macOS | Non interactif, `--noprofile --norc`, `PATH` vide, `SHELL` absente. | Parcours commun réussi. |
| Bash 5.3.20 | Non interactif, `--noprofile --norc`, `PATH` vide, `SHELL` cohérente. | Parcours commun réussi. |
| Zsh 5.9 | Non interactif, `-f`, `PATH` vide, `SHELL` invalide. | Parcours commun réussi. |
| POSIX `/bin/sh` | Non interactif, `PATH` vide, `SHELL` absente. Sur cet hôte, `/bin/sh` délègue à Bash. | Parcours commun réussi. |
| Dash système et Dash 0.5.13.6 | Non interactifs. `PATH` vide pour le premier et limité à `/usr/bin:/bin` pour le second. `SHELL` cohérente puis réglée sur Zsh. | Deux parcours communs réussis. |
| Fish | Indisponible dans les emplacements vérifiés. | Essai reporté à P5.2. |

L’absence de profils personnels, de frameworks shell, de thèmes de
prompt et d’outils enseignés dans les parcours a été établie par le
lancement direct, l’environnement vierge et le confinement. Les Bash et
Dash de Homebrew ont servi de lanceurs. Le contrôle distinct du binaire
sous confinement exclut toute nécessité de Homebrew pour les parcours
testés. Le rendu PTY et les suites existantes utilisent du texte UTF-8 et
des séquences ANSI, sans dépendance de Clisati à Nerd Fonts. Le dessin
de glyphes et leur largeur apparente restent du ressort de l’émulateur
et de la police choisie.

Le profil par processus `sandbox-exec` interdit `network*`, les
exécutables autres que Clisati et la lecture sous `/opt/homebrew` et
`/usr/local`. Le témoin TCP sur la boucle locale accepte la connexion
en IPv4 et IPv6 hors confinement et la refuse avec `EPERM` sous le
même filtrage réseau. Des témoins séparés confirment le refus d’un
exécutable externe et d’une lecture sous Homebrew. Sous ce profil,
Clisati réussit le parcours CLI complet, la TUI, la capture et la
sauvegarde, ainsi que l’activation et un QCM fd. Le test porte sur
l’usage après acquisition du binaire. Les réglages réseau de l’hôte
n’ont pas été modifiés.

### Compatibilité terminal

| Environnement | Résultat et niveau de preuve |
| --- | --- |
| PTY macOS, deux TTY | Sous confinement, accueil TUI, premier exercice français, UTF-8, correction et progression réussis. `TERM` absent et `vt100` donnent un rendu sans couleur. `xterm` et `xterm-256color` avec `COLORTERM=truecolor` donnent des couleurs. `NO_COLOR=1` les désactive, avec conservation des séquences de contrôle de l’interface. |
| Pipes ou TTY d’un seul côté | Les trois combinaisons sans double TTY refusent la TUI et indiquent `clisati train`. Les réponses textuelles sur flux redirigés sont corrigées sans ANSI. |
| Deux TTY, `TERM=dumb` | Diagnostic TUI avec repli textuel vérifié. La capture CLI peut fonctionner en mode sobre avec ses deux TTY sur Unix, d’après le code et les preuves PTY P2.6. |
| Capture PTY macOS | `Ctrl+B` injecté, reconnu et enregistré. `SIGTERM` donne le statut 143 et restaure termios, avec la réponse sauvegardée. P5.1 couvre aussi les autres signaux traités, le collage et la restitution après capture. [Suite PTY](../testdata/capture_pty.py). |
| Terminal.app, Ghostty, iTerm2 sur macOS | Recettes physiques historiques acceptées. Le mainteneur a validé le rendu sur fond blanc dans Terminal.app, sur fonds colorés dans Ghostty et sur fond noir dans iTerm2 en P4.3.3. Les parcours physiques Ghostty et Terminal.app et les preuves PTY de redimensionnement, de pagination et de collage sont réutilisés. [Rendu P4.3.3](DECISIONS.md#acceptation-p433) · [Recette P2.6](P26_FINAL_ACCEPTANCE.md). |
| tmux 3.8a, macOS | Vrai serveur isolé, socket propre, configuration `/dev/null`, `tmux-256color`, `PATH` vide dans le panneau. Accueil, réponse `pwd`, progression et sortie Ctrl+C vérifiés. La capture dédiée dans tmux et les combinaisons émulateur/client restent à qualifier selon le support annoncé. |
| Kitty, Alacritty, GNOME Terminal, Konsole, Warp, SSH | Aucun essai natif ou distant dans la campagne. Les tests Go pour les flèches incluent des octets du protocole Kitty et démontrent le décodage correspondant. Aucun service SSH de recette n’était disponible. Un SSH avec PTY peut transporter la TUI si les capacités arrivent intactes. Sans PTY, le mode textuel reste le parcours attendu. |

Alt, Meta et Option dépendent des réglages clavier et de l’émulateur.
Ils peuvent produire un préfixe Échap, un caractère Unicode ou être
interceptés localement. La capture ne garantit pas les combinaisons
modifiées et ignore notamment des séquences de flèche modifiée et des
préfixes Meta dans les scénarios couverts. Les octets de flèches simples
CSI, SS3 et de certains appuis étendus Kitty sont reconnus dans les
exercices correspondants. [Capture et limites](../internal/app/capture_input.go) ·
[Preuves existantes](P26_FINAL_ACCEPTANCE.md#h08--flèches-gauche-et-droite).

### Compatibilité pédagogique

Les tests Go ciblés de corpus, de projection bilingue, de métadonnées,
de séances, de correction et de non-exécution ont réussi. Les champs
`family`, `learning_order`, `difficulty` et `tools` portent la
classification et les conditions du filtre. Les règles de portabilité
sont exprimées dans les consignes et les explications.

| Exemples revus | Contexte établi |
| --- | --- |
| `00-premiers-pas/pwd` et `glob-no-match-shells` | Socle POSIX simulé et différence Bash/Zsh conditionnée par les options de glob nommées dans le QCM. Fish figure dans la règle éditoriale. Aucun contexte Fish explicite relevé dans les chapitres courants. |
| `ctrl-b-character-left`, `readline-unexpected-vi-mode`, `ctrl-u-zle-readline-scope` | Readline et ZLE, liaisons Emacs et mode commande vi précisés selon l’exercice. La capture vérifie un octet reçu, tandis que le déplacement ou l’édition dans le shell reste le comportement décrit par la leçon. |
| `terminal-consumed-editing-key` | Le QCM attribue l’interception à l’émulateur quand la touche ne parvient pas à l’éditeur. |
| `copy-exact-destination-gnu`, `stat-mode-macos`, `readlink-stored-target` | Les variantes GNU et macOS/BSD sont annoncées dans l’énoncé. |
| `02-navigation-shell/fd-find-dir` | Activation manuelle et QCM réussis pendant le blocage des exécutables externes. Le moteur compare les réponses aux valeurs intégrées. |

[Règles éditoriales](SPEC.md#règles-éditoriales-communes) ·
[Références Bash, Zsh et émulateurs](CORPUS_P25_WAVE3.md).

### Verdict local et suite pour les artefacts

Le mainteneur a accepté les preuves locales d’autonomie, de fonctionnement
hors ligne sous confinement macOS, d’indépendance du shell, de
non-exécution des outils enseignés et de compatibilité terminal.
Aucun écart bloquant sur le binaire local macOS ARM64. Le lot local a
été intégré et publié sur `dev` à `cae098d`. Les
limitations acceptables couvrent l’adaptation des couleurs, les touches
modifiées et les sondes facultatives des dépendances. Les qualifications
de plateforme restent ouvertes. S2-PORT-01 et les autres réserves de
stockage ci-dessous restent applicables.

Mutualiser les contrôles suivants en P5.2/P5.3. La qualification
définitive de l’autonomie des artefacts destinés à la distribution
est obligatoire avant la diffusion de `v1.0.0-rc.1`. Tracer le SHA,
la version de Go, le système, l’architecture et le canal pour chaque résultat.

1. Refaire l’inventaire et l’inspection des binaires exacts, de leurs
   liens, des options CGO/CPU et des notices. Exécuter nativement les
   artefacts macOS ARM64 et Intel AMD64 et Linux ARM64/AMD64, sur les
   planchers OS retenus. Rosetta, si utilisé, constitue une preuve distincte.
2. Sur les quatre cibles, appliquer une isolation réseau effective
   avec témoin de refus et un environnement vierge sans outil tiers.
   Vérifier aide, corpus EN/FR, réponse textuelle et QCM, préférences,
   statistiques, capture et restauration TTY. Sous Linux, vérifier
   la recherche éventuelle d’utilitaires à l’initialisation du
   presse-papiers transitif et le fonctionnement en leur absence.
   Inclure la première
   création et la mise à jour des fichiers sur les volumes Linux
   annoncés, avec le contrôle d’ACL applicable.
3. Compléter le lancement avec Fish et les contextes shell absents des
   hôtes de recette. Couvrir un terminal représentatif par plateforme,
   puis SSH avec et sans PTY et les environnements annoncés à mesure
   qu’ils deviennent disponibles. BSD reste expérimental et Windows
   hors périmètre.
4. Éprouver les archives, le `.pkg` macOS signé et notarisé et le canal
   Homebrew de test si retenu. Vérifier intégrité, installation, premier
   lancement hors ligne, mise à jour et désinstallation en préservant
   les données. Contrôler les artefacts avant toute autorisation
   de publication et éprouver les canaux effectifs avec la candidate
   avant la stable. [Cycle de distribution](../TODO.md#p51-premiere-candidate).

Les futurs README EN/FR reprendront les prérequis établis sur ces
artefacts. Le Wiki détaillera les modes textuel et interactif, les
variables de terminal, les touches modifiées et les environnements
effectivement qualifiés.

## Portabilité du stockage sécurisé

**S2-PORT-01 reste une réserve de portabilité.** Les tests locaux sur Apple
Silicon incluent la fixture qui vérifie le refus d’un fichier muni d’une
ACL étendue. La qualification P5.2 doit confirmer le comportement sur les
volumes et systèmes annoncés, notamment leur création exclusive,
le remplacement, les permissions et la restauration du terminal.

| Système | Contrôle actuel et suite |
| --- | --- |
| macOS | Le contrôle d’ACL interroge `fgetattrlist` sur descripteur via `unix.Syscall6` et le numéro déprécié `SYS_FGETATTRLIST`. Le code refuse une ACL ou une réponse incertaine. Dans `x/sys` v0.30.0, aucun wrapper public pour cet appel sur descripteur n’a été trouvé. Un futur remplacement devrait garder le descripteur et le refus prudent, par exemple via une interface libc si son coût et son mode de construction sont acceptés. Aucun besoin de correction n’a été établi sur Apple Silicon. |
| Linux | `Fgetxattr` vérifie les attributs d’ACL POSIX et NFSv4 pour les remplacements. La première sauvegarde dépend de la publication exclusive du noyau et du volume. Les résultats après exécution native restent à établir. |
| FreeBSD | Le contrôle d’ACL s’applique aux sauvegardes, y compris au fichier temporaire de première création. Il refuse si `fpathconf` signale la prise en charge d’ACL POSIX.1e ou NFSv4, y compris si l’ACL serait triviale, ou si le résultat est indéterminé. La libc fournit `acl_get_fd_np` et `acl_is_trivial_np` (depuis FreeBSD 8.0 pour ce dernier), sans wrapper public correspondant trouvé dans le `x/sys` retenu. Avant tout assouplissement, vérifier nativement les ACL triviales et étendues des deux familles, les retours indéterminés et l’applicabilité de la solution aux builds sans CGO. |
| NetBSD | Sauvegarde limitée à FFS avec confirmation explicite que les ACL POSIX.1e et NFSv4 sont désactivées. Les réponses et erreurs sont couvertes par des tests simulés propres à NetBSD, sans exécution dans cette campagne. La recette native devra vérifier FFS avec et sans chacune des options d’ACL, ainsi qu’un volume non FFS. |
| OpenBSD et DragonFly | Les sauvegardes passent par les listes conservatrices de systèmes de fichiers à mode Unix dans les adaptateurs existants. |

[Source Apple de `fgetattrlist`](https://github.com/apple-oss-distributions/xnu/blob/main/bsd/man/man2/getattrlist.2) ·
[FreeBSD `acl_get_fd_np`](https://github.com/freebsd/freebsd-src/blob/main/lib/libc/posix1e/acl_get.3) ·
[FreeBSD `acl_is_trivial_np`](https://github.com/freebsd/freebsd-src/blob/main/lib/libc/posix1e/acl_is_trivial_np.3) ·
[NetBSD `fpathconf`](https://man.netbsd.org/fpathconf.2) ·
[Adaptateurs de stockage](../internal/storage/) ·
[Réserves S2](STORAGE_WRITE_SAFETY.md).

### Évaluation d’`os.Root`

Depuis Go 1.24, `os.Root` ancre les opérations sous un répertoire ouvert
sur Unix et restreint la résolution des liens symboliques à cet arbre.
Go 1.25 ajoute notamment `Rename`, `Link`, `MkdirAll`, `ReadFile` et
`WriteFile`. Les versions étudiées n’ajoutent aucun équivalent à un
remplacement conditionné par l’identité du fichier. `Root.Rename` peut
remplacer la destination. `Root.Link` peut servir de primitive dans un
protocole de publication, avec vérification et gestion du second nom.
`Root` peut suivre un lien symbolique interne, traverser un point de
montage et accéder à des fichiers spéciaux. Certaines mutations de
métadonnées gardent des fenêtres de concurrence documentées sur Unix.
[Conception Go 1.24](https://go.dev/blog/osroot) ·
[Ajouts Go 1.25](https://github.com/golang/go/blob/go1.27.5/api/go1.25.txt) ·
[Contrat d’`os.Root`](https://pkg.go.dev/os@go1.27.5#Root).

`internal/storage` ouvre déjà le parent et combine des opérations relatives
à son descripteur avec le refus des liens terminaux, les contrôles
d’identité et de liens physiques, la comparaison des métadonnées, le
contrôle des ACL, la lecture bornée et la publication exclusive. Les
paquets appelants conservent la reconnaissance stricte des JSON.
`os.Root` ne réunit pas ces garanties et n’élimine pas la fenêtre entre
la dernière vérification d’identité et une mutation de l’entrée. Le
modèle local à un écrivain justifie de conserver l’architecture actuelle.
[Architecture du stockage](ARCHITECTURE.md#règles-partagées-et-données).

## Preuves et étapes restantes

- **Go 1.27.5, macOS ARM64.** Réussis : `go test -count=1 ./...`,
  `go test -race -count=1 ./...`, `go vet ./...`,
  `go build -mod=readonly ./...` et `go mod verify`.
- **Go 1.26.12, macOS ARM64.** Réussis : `go test -count=1 ./...`,
  `go build -mod=readonly ./...` et contrôle du minimum déclaré et du graphe.
- **PTY natif sur les deux versions.** Les suites existantes de capture
  et de rendu ont réussi, dont huit variantes de rendu par version.
  Elles couvrent l’aide EN/FR, l’entraînement textuel, la progression
  synthétique, la capture et la restauration après les signaux, le collage,
  le redimensionnement et la pagination. Les binaires et les données XDG
  ont été isolés. Aucune exécution sous émulation ni nouvelle recette
  physique dans cette campagne.
  [Capture PTY](../testdata/capture_pty.py) ·
  [Rendu PTY](../testdata/tui_render_pty.py).
- **P5.1.1.** Build local ciblé, tests Go de corpus et de terminal,
  matrice CLI, PTY et tmux et blocage réseau vérifié. Qualification
  locale acceptée par le mainteneur, intégrée et publiée sur `dev`
  à `cae098d`.
  [Autonomie et tests restant sur la candidate](#p511-execution).
- **P5.2 et P5.3.** Qualifier nativement les cibles destinées au support,
  définir les planchers annoncés, intégrer les notices et éprouver les
  binaires, archives, installateurs et canaux avec la candidate obligatoire
  `v1.0.0-rc.1`. Une exécution Rosetta, si utilisée plus tard, est une
  validation sous émulation distincte d’une exécution native Intel.
  [Suivi de la candidate](../TODO.md#p51-premiere-candidate).

<a id="snapshot-p521"></a>

## P5.2.1 — Compatibilité des snapshots

Campagne du 11 décembre 2026, sur `build/p521-goreleaser` à partir de
`cae098d`. Les quatre binaires du snapshot `-dirty` ont été inspectés
avec `file` et `go version -m`. Les réglages Go 1.27.5, CGO désactivé,
`GOAMD64=v1` et `GOARM64=v8.0` concordent avec la configuration. Les
23 modules et versions présents dans chacun concordent avec les
[notices tierces](../THIRD_PARTY_NOTICES.md#composants-go-des-binaires-inspectés).

| Cible | Inspection et exécution P5.2.1 | Qualification restante |
| --- | --- | --- |
| macOS ARM64 | Mach-O ARM64, `minos 13.0`, `libSystem.B.dylib` et `libresolv.9.dylib`. Exécution native depuis l’archive, sur macOS 27.2.1 (26B131), sous confinement. | Tester le plancher macOS et qualifier le binaire et l’installateur signés. |
| macOS AMD64 | Mach-O x86-64, `minos 13.0` et les mêmes bibliothèques macOS. Compilation croisée. | Exécution native sur Intel et qualification du plancher. |
| Linux ARM64 | ELF AArch64 statique, sans `PT_INTERP` ni `DT_NEEDED`. Compilation croisée. | Exécution native, plancher, autonomie et stockage sur les volumes retenus. |
| Linux AMD64 | ELF x86-64 statique, sans `PT_INTERP` ni `DT_NEEDED`. Compilation croisée. | Exécution native, plancher, autonomie et stockage sur les volumes retenus. |

Le binaire ARM64 extrait a réussi l’aide, `chapters` (13 chapitres,
446 exercices), l’exercice `pwd`, les statistiques et la sauvegarde
JSON v1. Sous PTY, la capture `Ctrl+B` puis `SIGTERM` a conservé la
réponse enregistrée et restauré les paramètres du terminal. Le test
a réutilisé le confinement par processus de P5.1.1 et des témoins de
refus TCP IPv4/IPv6, d’exécution externe et de lecture sous Homebrew.
Il a utilisé un `HOME` et des répertoires XDG de recette.

Le mainteneur a accepté ces résultats sur le snapshot local `-dirty`.
Le proxy Go a servi à la compilation. L’exécution depuis l’archive a
été vérifiée séparément avec le réseau bloqué.

P5.2.2 a qualifié les quatre snapshots sur les runners
ci-dessous. P5.2.3 doit qualifier la distribution Apple signée et
notarisée. S2-PORT-01 reste ouverte.
[Détails des artefacts](RELEASE.md).

<a id="p522-native"></a>

## P5.2.2 — Qualification native GitHub Actions

| Archive | Runner standard GitHub | Troisième run à `6764150` |
| --- | --- | --- |
| macOS ARM64 | `macos-15` | Qualification native réussie sur macOS 15.8.3. |
| macOS AMD64 | `macos-15-intel` | Qualification native réussie sur macOS 15.8.3. |
| Linux ARM64 | `ubuntu-24.04-arm` | Qualification native réussie sur Ubuntu 24.04.5 LTS. |
| Linux AMD64 | `ubuntu-24.04` | Qualification native réussie sur Ubuntu 24.04.5 LTS, avec SSH local. |

Les quatre jobs natifs ont également réussi sur `dev` au même SHA.
Les deux premiers runs et la validation locale Linux sont conservés
dans le journal de qualification.
[Preuves distantes](RELEASE.md#qualification-p522) ·
[Historique du deuxième run](RELEASE.md#deuxieme-run-p522).

Les labels sont documentés pour les runners standard des dépôts publics.
Chaque qualification compare l’architecture du runner, celle du processus
et celle attendue, relève l’OS et refuse la traduction Rosetta observée.
Les essais GitHub portent sur des VM de l’architecture cible. La campagne
locale macOS ARM64 a utilisé une machine Apple Silicon. Le PTY injecte des
octets et contrôle notamment les signaux, la sauvegarde et la restitution
de `termios`. L’émulateur terminal, les touches physiques, les planchers
OS et la candidate restent à qualifier dans leur périmètre de diffusion.
[Documentation des runners](https://docs.github.com/en/actions/reference/runners/github-hosted-runners).

Sur chaque cible, le binaire est extrait de l’archive transférée par le
job de production. Le contrôle utilise des données temporaires sur le
volume du runner, avec corpus EN/FR, première réponse, préférences,
progression et permissions. Le parcours CLI tourne avec un `PATH` vide.
Le hors-ligne repose sur `sandbox-exec` (macOS) ou un espace réseau Linux
distinct avec boucle locale seule. Dans les deux cas, des témoins TCP
IPv4 et IPv6 doivent réussir depuis le processus parent et échouer dans
le confinement. Sous Linux, la recette vérifie d’abord que le namespace
est distinct et que `lo` est sa seule interface. Elle accepte
`EADDRNOTAVAIL` en IPv6 dans ce contexte. Les essais PTY se déroulent
dans le même confinement avec un `PATH` limité aux sentinelles de
presse-papiers.

Linux vérifie aussi le lancement sous Fish sans profils. Le shell
reçoit un emplacement XDG de fixture distinct. Avant l’`exec`, il
transmet à Clisati le répertoire dont la recette vérifie qu’il reste
vide après les commandes de lecture seule. La recette utilise
`strace` pendant `--version` pour relever les recherches `xclip`,
`wl-copy` et `wl-paste`, l’absence d’exécution d’un auxiliaire et
l’absence d’accès aux données Clisati. Des sentinelles X11 et Wayland
couvrent également le collage sous PTY. Les deux jobs Linux ont
confirmé que les recherches d’utilitaires se font sans exécution
d’auxiliaire. La recette SSH du runner Linux AMD64 a validé
l’entraînement textuel sans PTY, la progression persistée et l’aide
avec PTY, via la boucle locale et des clés de fixture. Elle avait aussi
réussi dans la VM locale ARM64.
[Log Linux AMD64](https://github.com/benabot/clisati/actions/runs/48826934735/job/150131344368) ·
[Log Linux ARM64](https://github.com/benabot/clisati/actions/runs/48826934735/job/150131344701).

Les témoins IPv4/IPv6, les parcours hors ligne et le stockage ont
réussi sur les quatre runners, avec validation des modes des fichiers
et répertoires créés. Les tests PTY ont confirmé la capture, la
sauvegarde, les protections S4 et la restitution de `termios`.
Les lancements avec `PATH` vide ont réussi sous sh et Bash sur les
quatre runners, sous Zsh sur macOS et sous Fish sur Linux. Fish sur
macOS, les terminaux graphiques, les serveurs SSH externes et leurs
réglages restent hors de cette campagne. Les versions minimales et
les artefacts définitifs de la candidate signée restent à qualifier.
