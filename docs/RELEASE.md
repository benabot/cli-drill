# Distribution de Clisati

## Produire un snapshot local

La chaîne utilise **GoReleaser OSS 2.20.6** et **Go 1.27.5**. Le module
déclare Go 1.26.0. `GOTOOLCHAIN=local` sélectionne le Go installé.
Depuis la racine du dépôt, créer une configuration temporaire pour
conserver tout snapshot déjà présent dans `dist/`.

```sh
export GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=readonly
go version
goreleaser --version
snapshot_dir=$(mktemp -d)
printf 'dist: "%s/output"\n' "$snapshot_dir" > "$snapshot_dir/goreleaser.yaml"
cat .goreleaser.yaml >> "$snapshot_dir/goreleaser.yaml"
goreleaser check -f "$snapshot_dir/goreleaser.yaml"
goreleaser release --snapshot -f "$snapshot_dir/goreleaser.yaml"
```

Les quatre archives et `checksums.txt` constituent le lot à qualifier.
Les binaires intermédiaires et fichiers JSON/YAML servent à la construction.
GitHub Actions produit dans `dist/` sur un checkout neuf. `--clean`
supprime toute sortie du dossier configuré.

La [configuration](../.goreleaser.yaml) est au format 2 et référence le
schéma `v2.20.6`. Les builds de `./cmd/clisati` sont en mode modules
`-mod=readonly`, avec `-trimpath`, `-buildvcs=true`, CGO désactivé,
`GOAMD64=v1` et `GOARM64=v8.0`. L’horodatage des entrées des archives
vient du commit. Les métadonnées intégrées par Go consignent la
toolchain, le SHA, l’heure du commit et l’état de l’arbre. Une égalité
bit à bit entre hôtes ou entre reconstructions n’a pas été vérifiée.

| Type | Identifiant | Usage |
| --- | --- | --- |
| Local | `dev` | Développement depuis les sources. SHA Git via Go, ou `unknown`. |
| Snapshot | `0.0.0-snapshot.<SHA complet>` suivi de `-dirty` si l’arbre a des changements | Sortie locale de test, possible sans tag. `-dirty` indique que le SHA seul ne suffit pas à reproduire cette sortie. |
| Candidate | `v1.0.0-rc.1` | Première prérelease obligatoire, à la convergence de P5.2 et P5.3, sur le SHA explicitement autorisé. |
| Stable | `v1.0.0` | Publication après validation de la candidate, sur le commit autorisé de `main`. |

`clisati --version` affiche `clisati version <identifiant> (SHA <révision>)`
avec le SHA `vcs.revision` intégré par Go. GoReleaser injecte le même
identifiant que celui du nom de l’archive. Hors snapshot l’identifiant
est le tag complet, avec un seul `v`. L’affichage est commun aux deux
langues, avec l’option décrite dans l’aide EN/FR. Le chemin version
intervient avant l’accès aux préférences, à la progression et à la TUI.

`--snapshot` exclut les étapes de publication. La configuration désactive
aussi GitHub Releases avec `release.disable: true`. La recette ne demande
ni tap Homebrew, ni jeton de publication, ni certificat.
[Cycle de distribution](DECISIONS.md#cycle-v1).

## Vérifier les archives

Les quatre archives `clisati_<version>_<os>_<arch>.tar.gz` contiennent
`clisati` (`0755`), `LICENSE`, `THIRD_PARTY_NOTICES.md` et `README.md`
(chacun `0644` pour les documents). Les quatre fichiers sont à la racine.
Les fichiers
sont archivés avec un propriétaire et un groupe `root`, sans chemin
du poste de compilation. BSD et Windows sont hors de cette matrice.

```sh
# Ajouter --dirty si l’arbre de construction était modifié.
python3 -B .github/scripts/snapshot.py "$snapshot_dir/output" "$(git rev-parse HEAD)" --go 1.27.5
python3 -B .github/scripts/qualify.py "$snapshot_dir/output" darwin_arm64 "$(git rev-parse HEAD)"
```

Le 11 décembre 2026, `goreleaser check` et la production ont réussi sur
macOS ARM64 27.2.1 (26B131), sans tag. Le premier essai hors réseau a
échoué faute de cache de modules complet. La production réussie a
utilisé le proxy et les sommes Go publics pour les versions déclarées,
avec un environnement vidé des variables héritées et un `HOME`
temporaire. Le SHA de base est `cae098d8718a84b7e6f1e5cc2ee29df521abe51c`.
Le nom du snapshot inclut `-dirty` et les quatre binaires portent
`vcs.modified=true`.

Le mainteneur a accepté le résultat de la campagne et l’utilisation du
proxy Go pour compléter le cache de compilation. L’exécution hors ligne
a été vérifiée séparément sur le binaire macOS ARM64 extrait.
[Acceptation locale](DECISIONS.md#acceptation-p521).

| Fichier dans `dist/` (avec `<version>` = `0.0.0-snapshot.cae098d8718a84b7e6f1e5cc2ee29df521abe51c-dirty`) | Octets |
| --- | ---: |
| `clisati_<version>_darwin_arm64.tar.gz` | 2 382 539 |
| `clisati_<version>_darwin_amd64.tar.gz` | 2 555 960 |
| `clisati_<version>_linux_arm64.tar.gz` | 2 302 898 |
| `clisati_<version>_linux_amd64.tar.gz` | 2 527 086 |
| `checksums.txt` | 622 |

Les quatre sommes concordent. Les trois documents de chaque archive
sont identiques aux sources du dépôt. `file`, `go version -m`, `otool`
et `llvm-readelf` ont confirmé le format, la cible, la liaison, le
niveau CPU et les 23 modules documentés dans les notices. Le binaire
macOS ARM64 extrait a lancé l’aide, les chapitres, une première séance
et les statistiques avec progression synthétique. La capture sous
PTY a vérifié la sauvegarde et la restitution de `termios` après
`SIGTERM`. Les témoins de refus réseau, d’exécution externe et de
lecture Homebrew ont réussi. [Résultats et limites par cible](COMPATIBILITY.md#snapshot-p521).

## Archives de sources et bannière WebP

Les distributions binaires GoReleaser excluent l’ancienne bannière WebP
et la génération d’archives de sources GoReleaser est désactivée. GitHub
produit ses propres archives ZIP et TAR.GZ. Le 11 décembre 2026, les
archives ci-dessous ont été téléchargées et ouvertes, chacune avec 231
entrées sous la racine du SHA exact. Le fichier `.gitattributes` est présent
et `docs/assets/cli-drill-hero.webp` est absent dans les deux formats.

| Format à `c018b74a086ff84d04bbb592c933f0164617246f` | SHA-256 observé |
| --- | --- |
| [ZIP](https://codeload.github.com/benabot/clisati/zip/c018b74a086ff84d04bbb592c933f0164617246f) | `dfc6423b47213aa063e1d7c28924deff876bff69209f6a5b2574112ce38f168b` |
| [TAR.GZ](https://codeload.github.com/benabot/clisati/tar.gz/c018b74a086ff84d04bbb592c933f0164617246f) | `7f3fdb4fc07354632a9fc106186f03354172cbb7c0bda0f27c02724f716ecc17` |

Contrôler de nouveau les deux formats sur la candidate. La présence de
la ressource dans l’arbre public et sa provenance restent deux sujets
ouverts. [Suivi](../TODO.md#p51-banniere-webp) ·
[Archives de sources GitHub](https://docs.github.com/en/repositories/working-with-files/using-files/downloading-source-code-archives).

<a id="p522-ci"></a>

## P5.2.2 — CI, snapshots et qualification

| Workflow | Déclencheurs | Périmètre |
| --- | --- | --- |
| [CI](../.github/workflows/ci.yml) | Push de branche, dont les branches de travail et `dev`, et `pull_request` | `go test -count=1 ./...` avec Go 1.26.12 et 1.27.5 sur Ubuntu AMD64, et 1.27.5 sur macOS ARM64. Ubuntu AMD64 en Go 1.27.5 ajoute `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...` et `go mod verify`. Le job qualité centralise les scanners, le formatage, les workflows et les fixtures d’autorisation. |
| [Snapshot](../.github/workflows/snapshot.yml) | Push de branche | Un build sur Ubuntu AMD64 part du SHA exact et exige un arbre propre. Après `goreleaser check`, `goreleaser release --snapshot` produit et vérifie les quatre cibles. Les jobs natifs téléchargent par ID d’artefact et extraient les binaires de ce lot. |

Les deux workflows annulent les exécutions précédentes sur la même ref
et fixent des limites par job. `pull_request` contrôle les contributions
externes sans secret de publication. Les checkouts ne persistent pas
leurs identifiants. Le jeton reçoit `contents: read`. Le lot Actions
contient les quatre `.tar.gz` et leurs sommes SHA-256, avec une
conservation de sept jours. Le binaire Go, ses notices, les permissions
et formats sont vérifiés dans la production, puis le nom de version, le
SHA affiché et les parcours natifs sur chacun des quatre runners.
[Qualifications natives](COMPATIBILITY.md#p522-native) ·
[Recommandations GitHub Actions](https://docs.github.com/en/actions/reference/security/secure-use).

Les versions Go 1.26.12 et 1.27.5 figuraient comme correctifs maintenus le
11 décembre 2026. Go 1.26.0 reste le plancher du module, Go 1.27.5 la
toolchain de production. Les références suivantes ont été résolues dans
les dépôts officiels jusqu’à leur commit. [Versions Go](https://go.dev/dl/) ·
[GoReleaser OSS 2.20.6](https://github.com/goreleaser/goreleaser/releases/tag/v2.20.6).

| Action | Version | SHA épinglé |
| --- | --- | --- |
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `goreleaser/goreleaser-action` | v7.3.0 | `a4f02ab5355a589de60d917a659ce617ed19b3de` |
| `actions/upload-artifact` | v7.0.2 | `cf430e030ddbb5b0abf93d22962f4752f3646cd9` |
| `actions/download-artifact` | v8.0.2 | `9000827ccba6bdab643e8b6fd33ac0654aef8333` |
| `actions/attest` | v4.2.2 | `1e69f48acb82d1966a394da916b4c1698aa569d6` |

### Scanners et diagnostics revus

`actionlint` **v1.7.12** vérifie la syntaxe et les expressions Actions.
`govulncheck` **v1.10.0**, `gosec` **v2.30.0** et Staticcheck **2026.2.2**
(module **v0.8.2**) sont installés avec `go install ...@version` par la CI.
[Le script qualité](../.github/scripts/quality.py) analyse Linux et Darwin
AMD64 en mode CGO désactivé et échoue sur les erreurs d’analyse et les
nouveaux diagnostics. Le relevé exact de [la base de scanners](../.github/scripts/scanner-baseline.json)
fixe la cible, la règle, l’emplacement, le diagnostic et la ligne de source.
Toute modification de ce périmètre demande une revue.

| Diagnostic visible | Justification et portée |
| --- | --- |
| `GO-2026-5024` | `x/sys@v0.30.0`, niveau module seulement, plateforme Windows hors diffusion. Toute remontée au niveau paquet ou symbole fait échouer le contrôle. Le catalogue OSV reste actualisé en ligne. |
| G115, trois emplacements | Conversion de descripteurs de fichiers du système vers le champ signé de `pollfd`, sur les parcours TTY et de collage. Le descripteur est fourni par l’OS. |
| G602, un emplacement | L’écriture du préfixe de capture est dominée par le test `i < len(prefix)`. |
| G103, deux emplacements, et SA1019, Darwin seulement | Pointeurs vers les buffers du syscall de lecture de métadonnées ACL de l’adaptateur Darwin, utilisé pour refuser une écriture quand la sécurité ne peut pas être établie. La dépréciation de ce syscall reste visible. |
| G304 et G703, quatre emplacements | Les chemins synthétisés sous la base XDG/HOME sélectionnée par l’utilisateur sont examinés volontairement par `Lstat`, `Stat` ou l’ouverture en lecture de `/.` pour vérifier un dossier et sa traversée. Cette vérification ne donne pas accès à un fichier arbitraire via une réponse d’exercice. Elle relève du modèle local de confiance d’APP-06 et des garanties S2. |
| ST1005, deux diagnostics au même emplacement | Phrase anglaise historique de capture clavier, conservée avec sa casse et sa ponctuation en tant que diagnostic utilisateur. |

Les différences de couverture et les alertes historiques sont décrites
dans les [preuves S3](CLIPBOARD_SAFETY.md#vérification),
[l’audit](SECURITY_AUDIT.md) et le [contrat XDG](CLISATI_TRANSITION.md#politique-xdg-et-correction-app-06).
P5.2.2 reprend aussi les emplacements présents à `c018b74` qui dépassent
le relevé S3, sans changer le code de stockage ni élargir l’exception à
une famille de règles.

### Garde-fou de publication préparatoire

`python3 -B .github/scripts/test_release_guard.py` vérifie les catégories
SemVer, y compris les identifiants de prérelease et les métadonnées, ainsi
que la résolution d’un tag léger et d’un tag annoté dans des dépôts
synthétiques. Les refus couvrent un tag invalide, un snapshot, un SHA
différent, des autorisations absentes ou divergentes, un push de branche,
une stable hors du commit de `main` et une candidate demandant le canal
Homebrew stable.

[Le garde-fou](../.github/scripts/release_guard.py) vérifie séparément le
ref d’événement, le SHA attendu, le SHA compilé, le tag résolu et le
checkout. Pour une stable, il exige la concordance avec
`refs/remotes/origin/main`. Le futur appelant devra rafraîchir cette ref
depuis le dépôt officiel, refuser une construction modifiée et tirer le
SHA compilé des métadonnées vérifiées de l’artefact qualifié.

Le mécanisme prévu utilise des environnements protégés distincts pour
GitHub Releases et le tap stable, limités aux tags autorisés. Le
mainteneur configurera pour le canal concerné le secret d’environnement
`CLISATI_RELEASE_AUTHORIZATION` sous la forme
`<tag> <SHA complet> <github|homebrew-stable>`, puis le retirera après le
run autorisé. Le workflow de confiance transmettra les valeurs
d’événement GitHub et les métadonnées qualifiées sans les interpoler dans
un script. Sur ce dépôt public, GitHub permet aussi des approbateurs
d’environnement. Avec un seul mainteneur, l’exigence anti-auto-approbation
supposerait un deuxième approbateur. Le couple exact approuvé et le canal
sont contrôlés même en présence d’une approbation d’environnement.

La construction garde `contents: read`. Le futur job GitHub Releases
recevra `contents: write` seulement dans son propre périmètre. Une future
écriture dans le tap utilisera une identité distincte limitée à ce dépôt,
après autorisation pour le canal stable. Aucun job de publication
n’appelle le garde-fou dans cette livraison. La candidate
`v1.0.0-rc.1` doit être publiée et acceptée avant `v1.0.0`.
[Environnements et secrets GitHub](https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments).

### Attestation sur dev

Le job d’attestation s’exécute après les quatre qualifications, uniquement
sur `dev` dans le dépôt public `benabot/clisati`. Il atteste les quatre
archives téléchargées dans le même workflow, sans checkout. Ses
permissions supplémentaires sont `id-token: write` et
`attestations: write`. GitHub fournit ce mécanisme aux dépôts publics.
L’attestation associe le digest à la provenance GitHub Actions. La
sécurité du code, la signature Apple et la reproductibilité bit à bit
s’évaluent séparément. Après chaque run sur `dev`, vérifier les
archives téléchargées avec `gh attestation verify <archive> -R benabot/clisati`.
[Attestations GitHub](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations).

### Campagne locale du 11 décembre 2026

| Contrôle | Résultat observé |
| --- | --- |
| Go sur macOS ARM64 27.2.1 (26B131) | Tests complets avec Go 1.26.12 et 1.27.5. Race, vet, build readonly et vérification des modules réussis avec 1.27.5. Formatage conforme. |
| Version | Builds locaux `dev` avec SHA Git et `unknown` vérifiés. Correspondance archive, tag et version affichée pour `v1.0.0-rc.1` et `v1.0.0` vérifiée sur des tags de fixture dans un dépôt temporaire, publication désactivée. |
| GoReleaser et archives | `check`, snapshot local `-dirty`, quatre sommes SHA-256, modes, formats, métadonnées et 23 modules vérifiés. Production dans un dossier temporaire et anciennes sommes de `dist/` revérifiées. |
| Binaire macOS ARM64 extrait | Version, aides et corpus EN/FR, première séance, progression, préférences et modes réussis. Suite PTY sous `sandbox-exec`, restitution de `termios`, témoins IPv4/IPv6 et lancements `sh`, Bash et Zsh validés. |
| Qualité et garde-fou | Actionlint et ShellCheck locaux, analyses de sources Linux/Darwin AMD64, et tests des refus et acceptations synthétiques réussis. Aucun nouveau diagnostic hors des exceptions documentées. |

<a id="premier-run-p522"></a>

### Premier run GitHub Actions du 11 décembre 2026

Le mainteneur a poussé `26ca38a71ca5c8ef3bf611de28aaf05f5f3db3c2` sur
`build/p522-github-actions`. La CI a réussi, y compris les tests Go macOS
ARM64, les deux jobs Go Linux et les contrôles de qualité. Le job
GoReleaser a construit les quatre archives et vérifié les sommes et
métadonnées. Trois qualifications ont échoué. Au relevé de 16 h 54
(Europe/Paris), la qualification macOS ARM64 était en file sans runner
attribué.
[CI 48816450442](https://github.com/benabot/clisati/actions/runs/48816450442) ·
[Snapshot 48816450362](https://github.com/benabot/clisati/actions/runs/48816450362).

- **Linux ARM64 et AMD64.** Les témoins TCP ont réussi côté parent et
  les contrôles du namespace enfant sont passés. Le code 99 a arrêté le
  témoin enfant avant les parcours Clisati. Une VM Linux ARM64 de recette
  a confirmé `ENETUNREACH` en IPv4 et `EADDRNOTAVAIL` en IPv6 dans un
  namespace neuf avec `lo` inactive et sans adresse source IPv6 utilisable.
  La recette accepte ce dernier code uniquement pour le témoin IPv6
  Linux isolé et indique désormais la famille et le nom de l’erreur.
  [Isolation réseau Linux](https://man7.org/linux/man-pages/man7/network_namespaces.7.html).
- **macOS Intel.** Le parcours CLI hors ligne et plusieurs scénarios PTY
  sont passés. Le scénario S4 est revenu à l’écran de préparation après
  l’envoi d’Échap seul. Le délai réel du runner n’a pas été mesuré. En
  local, porter la pause de 15 à 120 ms reproduit le même écran, conforme
  au délai S4 de 50 ms pour une touche Échap isolée. La recette PTY envoie
  maintenant `ESC[` ensemble et fragmente le reste du marqueur. Un test Go
  émet le marqueur octet par octet. Les assertions sur la progression et
  la restauration du terminal sont conservées.
  [Job macOS Intel](https://github.com/benabot/clisati/actions/runs/48816450362/job/150094004151) ·
  [Limites S4](INPUT_DIAGNOSTICS_SAFETY.md#limites-et-alternatives).

Le mainteneur a activé le signalement privé le 11 décembre 2026.
L’API GitHub a confirmé l’activation lors de cette vérification.
[Procédure de signalement](../SECURITY.md).

Les contrôles locaux du correctif ont reproduit le cas IPv6 dans la VM
Linux ARM64 et vérifié le filtrage des codes côté Python. Sur macOS ARM64,
la recette PTY corrigée passe avec une pause de 240 ms après `ESC[`.
La suite Go, `go vet` et le build Go readonly ont réussi.

<a id="deuxieme-run-p522"></a>

### Deuxième run GitHub Actions du 11 décembre 2026

Sur `92406e610b8fe12fd2035b20ff02bfed69623cdf`, la CI, GoReleaser et
les deux qualifications macOS ont réussi. Les jobs Linux ARM64 et
AMD64 ont passé les témoins réseau IPv4/IPv6, les parcours hors ligne,
le PTY et S4, ainsi que les lancements par sh, Bash et Fish. Ils se sont
arrêtés sur l’assertion exigeant que `XDG_DATA_HOME` reste entièrement
vide après les lancements.
[CI 48822310771](https://github.com/benabot/clisati/actions/runs/48822310771) ·
[Snapshot 48822310773](https://github.com/benabot/clisati/actions/runs/48822310773) ·
[Linux ARM64](https://github.com/benabot/clisati/actions/runs/48822310773/job/150114845395) ·
[Linux AMD64](https://github.com/benabot/clisati/actions/runs/48822310773/job/150114845447).

La reproduction dans la VM QEMU ARM64 a utilisé Fish 3.7.0. Pour
`--version` et `chapters`, le binaire lancé directement laisse la
base XDG vide. Fish seul avec `--no-config` crée le répertoire vide
`$XDG_DATA_HOME/fish/` en mode `0700`. La trace du lancement depuis Fish
montre le même `mkdirat` avant l’`execve` du binaire. Aucun fichier
n’apparaît sous cette base. La recette donne à Fish une base de fixture
distincte et remet `XDG_DATA_HOME` à la base Clisati juste avant
`exec`. Cette base doit rester vide après chaque lanceur. Un témoin
négatif qui y crée `clisati/` sous Fish a bien été refusé.
[Répertoires XDG de Fish](https://fishshell.com/docs/3.7/language.html#configuration-files).

La commande `qualify.py <archives> linux_arm64 92406e610b8fe12fd2035b20ff02bfed69623cdf --ssh`
a terminé avec le statut 0 dans la VM QEMU/HVF ARM64, avec l’espace
utilisateur Ubuntu 24.04.3, le noyau Linux 6.18.60 et un volume ext4.
Le binaire venait de l’artefact Actions original, dont les quatre
sommes ont été vérifiées. La recette a couvert le confinement réseau,
les parcours CLI et PTY, les modes et le stockage, sh/Bash/Fish,
les recherches de presse-papiers X11 et Wayland sans exécution
d’auxiliaire, ainsi que l’entraînement, les statistiques et l’aide
avec PTY via SSH en boucle locale. Cette validation porte sur ARM64
virtualisé. Le troisième run a ensuite confirmé le correctif sur les
deux runners Linux.

<a id="qualification-p522"></a>

### Qualification et acceptation du 11 décembre 2026

Le mainteneur a accepté P5.2.2 sur le SHA
`676415055c39cc1af39d53761b2b4d8fe47d66f6`. La troisième validation
sur `build/p522-github-actions` compte neuf jobs réussis, dont
GoReleaser et les quatre qualifications natives sous macOS 15.8.3
et Ubuntu 24.04.5 LTS.
[CI de la branche](https://github.com/benabot/clisati/actions/runs/48826935134) ·
[Snapshot de la branche](https://github.com/benabot/clisati/actions/runs/48826934735) ·
[Matrice et preuves par plateforme](COMPATIBILITY.md#p522-native).

Après intégration et publication du même SHA dans `dev`, dix jobs ont
réussi. L’attestation SLSA de provenance `79919412` identifie le
workflow Snapshot lancé depuis `refs/heads/dev`, le commit et les
digests SHA-256 des quatre archives `.tar.gz` de ce run.
[CI dev](https://github.com/benabot/clisati/actions/runs/48828413390) ·
[Snapshot dev](https://github.com/benabot/clisati/actions/runs/48828413508) ·
[Attestation](https://github.com/benabot/clisati/attestations/79919412).

### Intégration de la clôture documentaire

Le mainteneur suit la [procédure Git protégée](../AGENTS.md#integration-protegee)
pour ce premier lot soumis aux neuf checks obligatoires. Il vérifie
les checks du commit documentaire sur la branche temporaire, puis
les workflows de ce même SHA et son attestation après le push dans
`dev`. La publication rendra la clôture définitive.
[Rulesets et checks obligatoires](DECISIONS.md#protections-p522).

Les preuves P5.2.2 qualifient les snapshots. La prochaine mission
P5.2.3 couvre la signature Apple, la notarisation et le PKG universel.
Les [réserves de diffusion](DECISIONS.md#protections-p522) s’appliquent
encore à la candidate et aux canaux d’installation.
