# Distribution de Clisati

## Produire un snapshot local

P5.2.1 utilise **GoReleaser OSS 2.20.6** et **Go 1.27.5**. Le module
déclare Go 1.26.0. `GOTOOLCHAIN=local` utilise le Go installé, sans
téléchargement automatique de toolchain. Vérifier les versions au début
de la campagne. Depuis la racine du dépôt, avec `dist/` absent :

```sh
GOTOOLCHAIN=local go version
goreleaser --version
goreleaser check
goreleaser release --snapshot
```

Examiner `dist/` s’il existe. Déplacer les sorties à conserver avant de
relancer la production. `--clean` supprime la totalité du dossier `dist/`
et s’utilise uniquement lorsque le contenu a été inspecté et peut être
supprimé. `dist/` est déjà ignoré par Git. Les quatre archives et le
fichier `checksums.txt` constituent le lot de distribution local. Les
binaires intermédiaires et fichiers JSON/YAML produits par GoReleaser
servent à la construction et à l’inspection.

La [configuration](../.goreleaser.yaml) est au format 2 et référence le
schéma `v2.20.6`. Les builds de `./cmd/clisati` sont en mode modules
`-mod=readonly`, avec `-trimpath`, `-buildvcs=true`, CGO désactivé,
`GOAMD64=v1` et `GOARM64=v8.0`. L’horodatage des entrées des archives
vient du commit. Les métadonnées intégrées par Go consignent la
toolchain, le SHA, l’heure du commit et l’état de l’arbre. Une égalité
bit à bit entre hôtes ou entre reconstructions n’a pas été vérifiée.

| Type | Identifiant | Usage |
| --- | --- | --- |
| Snapshot | `0.0.0-snapshot.<SHA complet>` suivi de `-dirty` si l’arbre a des changements | Sortie locale de test, possible sans tag. `-dirty` indique que le SHA seul ne suffit pas à reproduire cette sortie. |
| Candidate | `v1.0.0-rc.1` | Première prérelease obligatoire, à la convergence de P5.2 et P5.3, sur le SHA explicitement autorisé. |
| Stable | `v1.0.0` | Publication après validation de la candidate, sur le commit autorisé de `main`. |

`--snapshot` exclut les étapes de publication. La configuration désactive
aussi GitHub Releases et ne configure aucun tap Homebrew. La production du
snapshot ne nécessite aucun jeton de publication ni certificat. Clisati
ne fournit actuellement pas d’option `--version`. Le correctif minimal
ouvrira P5.2.2 et affichera la version et le SHA de compilation selon le
type de build. [Valeurs prévues](DECISIONS.md#acceptation-p521) ·
[Cycle de distribution](DECISIONS.md#cycle-v1).

## Vérifier les archives

Les quatre archives `clisati_<version>_<os>_<arch>.tar.gz` contiennent
`clisati` (`0755`), `LICENSE`, `THIRD_PARTY_NOTICES.md` et `README.md`
(chacun `0644` pour les documents). Les quatre fichiers sont à la racine.
Les fichiers
sont archivés avec un propriétaire et un groupe `root`, sans chemin
du poste de compilation. BSD et Windows sont hors de cette matrice.

```sh
(cd dist && shasum -a 256 -c checksums.txt)
tar -tvf dist/clisati_*_darwin_arm64.tar.gz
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

L’ancienne bannière n’est incluse dans aucune archive binaire. La règle
`export-ignore` de [`.gitattributes`](../.gitattributes) a exclu la bannière
en ZIP et TAR.GZ dans `git archive --worktree-attributes HEAD`. À titre de
contrôle, `git archive HEAD` inclut encore le fichier car la règle est
locale à ce stade. GoReleaser ne génère pas d’archive de sources dans ce
lot. GitHub génère séparément les liens **Source code (zip)** et **Source
code (tar.gz)**. En P5.2.2 ou lors de la candidate, obtenir les deux
archives de GitHub pour la révision retenue et vérifier effectivement
l’absence de la bannière avant diffusion. Le suivi des droits graphiques
reste ouvert. [Suivi de la bannière](../TODO.md#p51-banniere-webp) ·
[Archives de sources GitHub](https://docs.github.com/en/repositories/working-with-files/using-files/downloading-source-code-archives) ·
[`git archive`](https://git-scm.com/docs/git-archive.html).

## Qualifications suivantes

P5.2.2 prépare la CI Go minimale et stable, les actions épinglées à leurs
SHA complets, les scanners, les permissions minimales, `SECURITY.md`, les
attestations pertinentes et le contrôle de l’autorisation exacte du tag
et du SHA. Les exécutions natives des snapshots macOS AMD64 et Linux
ARM64/AMD64 restent à réaliser, de même que les qualifications de la
candidate sur les quatre cibles, les planchers et les essais d’autonomie
restants, dont la réserve S2-PORT-01. P5.2.3 couvre la signature Apple, la
notarisation et le PKG universel. [Backlog P5.2](../TODO.md#p521-snapshots).

[Démarrage GoReleaser](https://goreleaser.com/getting-started/quick-start/) ·
[Schéma v2.20.6](https://github.com/goreleaser/goreleaser/blob/v2.20.6/www/static/schema.json) ·
[Archives GoReleaser](https://goreleaser.com/customization/package/archives/) ·
[Snapshots GoReleaser](https://goreleaser.com/customization/publish/snapshots/).
