# Compatibilité de Clisati

Clisati est en développement prérelease. Résultats P5.1 du 11 décembre 2026,
sur `feat/p51-license-platforms`, base `4ba82ab`. Les preuves ci-dessous
portent sur des binaires locaux et ont été acceptées dans ce périmètre.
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
P5.2 épinglera la version corrective exacte utilisée pour produire les
artefacts et reverra les planchers système avec cette version.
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
builds de ces binaires. L’étude des dépendances d’exécution reste en P5.1.1.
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
- **P5.1.1.** Établir l’autonomie réelle selon le shell, l’environnement,
  les dépendances à l’exécution et le terminal. Mutualiser avec P5.2 les
  qualifications natives macOS AMD64 et Linux ARM64/AMD64, obligatoires
  avant toute annonce de support officiel pour ces trois cibles.
- **P5.2 et P5.3.** Qualifier nativement les cibles destinées au support,
  définir les planchers annoncés, intégrer les notices et éprouver les
  binaires, archives, installateurs et canaux avec la candidate obligatoire
  `v1.0.0-rc.1`. Une exécution Rosetta, si utilisée plus tard, est une
  validation sous émulation distincte d’une exécution native Intel.
  [Suivi de la candidate](../TODO.md#p51-premiere-candidate).
