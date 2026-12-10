# S2 — Sécurisation des écritures et du stockage

**10 décembre 2026. Travail sur `fix/storage-write-safety` depuis
`317d1db0eab5b249f133f5acb083ebbf916682df`.** S1 a été accepté, intégré par
fast-forward et publié sur `dev` à cette base. Au démarrage, `HEAD`,
`dev` et la référence locale `origin/dev` concordaient et l’arbre était
propre. Le mainteneur a accepté S2 après la relecture finale ciblée.
Le mainteneur a intégré et publié S2 sur `dev` à `c4f0135`.

## Cause et architecture

APP-01 provenait de l’usage de `Load` comme autorisation de remplacement.
Le décodage de progression v1 applique des valeurs par défaut et accepte
des formes partielles ou des champs inconnus pour la consultation.
Son succès n’établissait donc pas que le fichier pouvait être réécrit.

| Rôle | Emplacement et décision |
| --- | --- |
| Décodage compatible | `progress.Load` garde les valeurs par défaut, les omissions et la tolérance v1 historique, dans une lecture de fichier bornée. |
| Reconnaissance | `progress` valide la forme sérialisée v1. `app` valide le schéma des préférences et exige au moins un champ propre aux préférences avant écriture. |
| Lecture | `storage` vérifie le type de l’entrée, ouvre sans suivi du lien terminal et confirme l’identité du descripteur. |
| Écriture | `progress.Save` calcule l’édition à partir du fichier reconnu qu’il vient de lire. Les réglages conservent l’observation chargée avec le brouillon. Une entrée existante doit rester reconnue, régulière, à lien unique et accessible en écriture. |
| Suppression | `reset --yes` autorise explicitement une suppression. Le stockage vérifie le type et le lien unique avant l’ouverture, puis garde la cible et son parent ouverts de la reconnaissance à l’appel de suppression. |
| Système de fichiers | `storage` centralise les observations, les tailles, les comparaisons d’identité, la collision des chemins, les contrôles de permissions et les primitives relatives au parent. |
| Publication | Temporaire aléatoire exclusif, vérifié, synchronisé et fermé avant publication. Contrôle du contenu et de l’identité de la cible au plus près de la publication. |
| Diagnostics | `i18n` classe les refus et erreurs de persistance en EN/FR. Les messages des nouvelles classes n’exposent ni clé inconnue, ni type JSON brut, ni valeur du fichier. |

L’enregistrement d’une réponse utilise le même parcours en CLI et en TUI,
y compris pour la capture dédiée. Le bilan ne compte que les réponses dont
la publication est confirmée. Un refus avant publication laisse à la TUI
le brouillon de la réponse. Une publication incertaine suspend les nouvelles
soumissions dans cette instance TUI et demande de relancer puis de vérifier les
données.

## Compatibilité et matrice des opérations

Les sérialiseurs de `ba2b485`, `25c344b`, `1f61cb9` et de la base S1
écrivent les cinq champs de progression `version`,
`completed_exercises`, `chapter_scores`, `last_session` et `streak`,
sans `omitempty`. Un score sérialisé contient `attempts` et `correct`.
`last_session` et les conteneurs v1 historiquement nullables restent
acceptés. Les compteurs valides sont non négatifs et le nombre de réussites
ne dépasse pas celui des tentatives. Un compteur de tentatives saturé
refuse un nouvel enregistrement avant incrémentation.

Les valeurs historiques des clés d’acquis restent identiques, y compris celles d’anciens chapitres personnalisés dont l’ID
contient une barre oblique. Les scores des chapitres retirés et `streak`
restent stockés. Une réponse acceptée actualise `last_session` comme
auparavant. L’action explicite peut réencoder la représentation JSON et
normaliser un conteneur de scores nul. La consultation conserve le fichier
tel quel.

Les anciens sérialiseurs de préférences `1e0c396` et `8a47ce9` émettent
`version`, `enabled_tools`, `default_difficulty` et, depuis P3,
`language` lorsqu’une langue est choisie. Le contrat documenté permet
également d’omettre certains champs de préférences. Une lecture valide
conserve les modules retirés et utilise les défauts documentés pour les
omissions. Le champ `version` seul ne suffit pas pour autoriser une
écriture explicite. Avant l’écriture, les valeurs EN/FR, le niveau et les
modules sont conservés selon l’action demandée.

Aucun champ JSON supplémentaire n’a été identifié dans les sérialiseurs
historiques consultés. Un champ inconnu, une clé dupliquée, une variante
de casse ambiguë et un texte que le décodeur devrait réparer par
substitution Unicode bloquent la mutation. La conservation intégrale du
fichier initial évite la perte silencieuse de métadonnées inconnues. Le
schéma et la version restent v1 et il n’y a aucune migration automatique.

| Cible | Lecture de progression | Enregistrer une réponse | Reset confirmé | Préférences |
| --- | --- | --- | --- | --- |
| Absente, y compris parent absent valide | Défauts en mémoire | Crée un fichier privé sans écraser un nom pris entre-temps | Succès sans création | Défauts en mémoire, création privée sur modification explicite |
| Progression v1 complète, vide ou historique | Oui | Oui si format, permissions et identité restent valides | Oui si les contrôles de suppression réussissent | Refus |
| Forme de progression partielle décodable, objet vide, version seule | Selon compatibilité du décodeur v1 | Refus | Refus | Version 1 seule consultable avec défauts, écriture refusée |
| Texte, JSON mal formé ou version incompatible | Refus selon le décodeur | Refus | Refus | Refus |
| JSON étranger ou champs inconnus ou dupliqués | Lecture parfois possible selon le décodeur de progression | Refus | Refus | Refus de lecture et d’écriture pour un schéma extérieur ou invalide |
| Préférences valides dont le chemin est réservé, alias compris | Chemin refusé par l’application | Refus | Refus | Lecture et modification explicite si identité et format valides |
| Répertoire, FIFO, socket, périphérique, lien terminal ou pendant | Refus avant lecture du contenu | Refus | Refus | Refus |
| Fichier régulier à plusieurs liens physiques | Consultation compatible | Refus | Refus avant ouverture | Consultation compatible, sauvegarde refusée |
| Fichier trop grand, illisible ou destination changée | Refus si détecté pendant la lecture | Refus sans comptabilisation | Refus | Refus de sauvegarde avec brouillon conservé |
| Mode, propriétaire, groupe ou ACL impossibles à préserver | Consultation possible si autorisée | Refus | Permissions du système applicables | Sauvegarde refusée |

Le fichier personnalisé peut avoir n’importe quel nom ou extension,
sous réserve du nom réservé des préférences au même emplacement. Les
composants `.` et `..` suivent la résolution du noyau et les alias de
parents existants restent utilisables. Un parent dont le lien est pendant
ou un chemin impossible à résoudre est refusé. L’entrée terminale doit
être régulière. Un parent doit pouvoir être ouvert comme répertoire, ce
qui exclut certains répertoires seulement traversables.

## Limites de taille et identité

- **Progression, 16 Mio.** La taille croît avec les clés d’acquis et les
  chapitres, tandis que les compteurs d’un chapitre occupent une place
  bornée indépendamment du nombre de tentatives. À titre d’ordre de
  grandeur, 10 000 clés de 128 octets et 1 000 scores de 160 octets
  totalisent environ 1,4 Mio, bien au-delà des 446 exercices et
  13 chapitres actifs. La marge laisse de la place aux archives v1.
- **Préférences, 64 Kio.** Le fichier conserve une liste de modules, un
  niveau, une langue et une version. Même 100 identifiants de 128 octets,
  dont des identifiants retirés, occupent seulement environ 13 Kio.
- Le stockage contrôle la taille annoncée avant lecture et lit au plus
  le plafond plus un octet du descripteur, même lorsque le fichier
  grandit. L’encodage destiné à l’écriture, terminaison de ligne
  incluse, est soumis au même plafond. Un fichier exactement à la
  limite peut être consulté. Si la prochaine sérialisation dépasse le
  plafond, elle est refusée avant publication.

Le stockage compare le périphérique, l’inode, le mode, le propriétaire,
le groupe, le nombre de liens, la taille et les dates système pertinentes.
Une empreinte SHA-256 des octets observés complète ces métadonnées. Le
contrôle final garde ouvert un descripteur vérifié de l’ancienne cible
jusqu’à la mutation. La protection des préférences combine identité
physique et nom réservé dans le parent résolu, y compris lorsque le
fichier est encore absent. Elle est vérifiée à l’entrée et avant la
mutation. Un conflit observé dans les préférences est signalé même
lorsque les valeurs décodées n’ont pas changé.

## Atomicité, permissions et limites

- **Écriture existante.** Le temporaire voisin est créé avec exclusivité,
  rempli, vérifié contre les octets et permissions attendus, synchronisé
  et fermé. `renameat` publie sur le parent ouvert. Toute erreur
  précédant la publication préserve la destination. Le nettoyage compare
  l’identité du temporaire avant de le supprimer. Un arrêt brutal ou
  un nettoyage refusé peut laisser une entrée temporaire. Une création
  de parent déjà effectuée pour une première sauvegarde peut subsister
  en cas d’erreur ultérieure.
- **Première écriture.** macOS utilise `renameatx_np(RENAME_EXCL)` et
  Linux `renameat2(RENAME_NOREPLACE)`. BSD utilise `linkat` exclusif
  puis le retrait de l’entrée temporaire. Si ce dernier échoue après
  publication vérifiée, une réponse confirmée n’est pas à rejouer. Un
  arrêt entre les deux appels BSD peut laisser deux noms pour le même
  inode et bloquer la prochaine mutation. Le stockage ne nettoie pas
  automatiquement une entrée héritée de cette situation. Un système de
  fichiers qui refuse la primitive de publication entraîne un refus.
- **Permissions.** Les nouveaux fichiers sont privés en `0600`. Un
  umask incompatible avec la lecture et l’écriture par le propriétaire
  entraîne un refus. Le remplacement vérifie l’accès en écriture de
  l’ancienne destination et conserve son mode POSIX, son propriétaire et
  son groupe. Les bits spéciaux ou l’impossibilité de préserver ces
  métadonnées entraînent un refus. Linux et macOS refusent les ACL
  détectées sur la cible ou le temporaire. La voie FreeBSD refuse les
  volumes déclarant un support ACL, y compris si l’ACL est triviale.
  NetBSD exige FFS et deux réponses explicites de désactivation des ACL
  sur descripteur. OpenBSD et DragonFly BSD utilisent chacun une liste
  de familles locales propre à leur noyau. Les autres attributs étendus
  ne sont pas recopiés. Les comportements BSD restent à vérifier nativement.
- **Concurrence.** S2 traite les changements détectables par l’identité,
  les métadonnées, les octets et la résolution du parent. Une première
  création ne remplace jamais une entrée qui prend le nom. Aucun
  verrou coopératif n’a été ajouté. Le modèle reste un écrivain dans
  un répertoire local de confiance. Pour une entrée existante,
  `renameat` et `unlinkat` ne comparent pas une identité attendue
  au moment de muter le nom. La fenêtre TOCTOU résiduelle concerne aussi
  le nom temporaire. Un objet étranger qui reproduit exactement le
  schéma reste reconnaissable par construction. Ces limites excluent une
  promesse d’exclusion mutuelle ou de provenance.
- **Durabilité.** Le contenu du temporaire est synchronisé avant
  publication. Le parent ne fait pas l’objet d’un `fsync` après
  publication ou suppression. S2 garantit la visibilité atomique de la
  publication sur les systèmes locaux compatibles. La persistance de
  l’entrée après une coupure électrique n’est pas garantie.
- **Plateformes.** La première diffusion vise macOS et Linux ARM64/AMD64.
  Les BSD restent expérimentaux. La voie de repli, dont Windows, retourne
  un diagnostic de stockage sécurisé indisponible. Une compilation croisée
  ne constitue pas un essai du stockage natif.

## Validation du 10 décembre 2026

**Avant correction.** L’analyse statique suit `train` et la soumission
TUI jusqu’à `RecordAnswer`, puis `Save` et l’ancien `Load`. Le test
de reconnaissance en lecture seule
`TestMutationRecognitionRequiresSerializedProgressShape` a échoué sur
ses trois formes partielles avant correction. Les cas de non-régression
d’enregistrement CLI et TUI ont été écrits en amont et exécutés après
correction. Aucun écrasement par l’ancien binaire n’a été provoqué en S2.

**Après correction.** Les tests ciblés couvrent notamment les limites,
les fichiers spéciaux et liens, les permissions et ACL macOS observées,
les formats étrangers, les collisions, les modifications de contenu
et d’identité avant mutation, les erreurs de synchronisation, de
fermeture, de publication et de nettoyage, les compteurs saturés, la
compatibilité v1 et les bilans CLI/TUI. Les substitutions de test sont
déterministes. Les scénarios potentiellement bloquants ont un délai de
sécurité.

| Contrôle | Résultat |
| --- | --- |
| Go 1.27.5, macOS 27.2.1 arm64 | Tests ciblés, `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...`, `go mod verify`, `gofmt -l` et `git diff --check HEAD` réussis. |
| Go 1.23.0, macOS arm64 | Build et tests ciblés réussis. Cette compatibilité de compilation est indépendante du maintien de sécurité de Go 1.23. |
| Compilations croisées sans cgo | macOS amd64, Linux amd64 et arm64, FreeBSD, OpenBSD, NetBSD, DragonFly BSD et Windows amd64. Sur Windows, seule la voie de refus sécurisé est compilée. |
| Binaire temporaire, CLI EN/FR | HOME et XDG synthétiques. Historique, réponse correcte et incorrecte, statistiques, confirmation du reset, entraînement après reset, fichier personnalisé, permissions, refus et conservation du fichier voisin et des préférences. |
| Binaire temporaire, TUI EN/FR sous PTY macOS | Entraînement, relecture après relance, modification explicite du niveau, refus d’un fichier étranger et restauration du pseudo-terminal. Aucune nouvelle recette physique. |
| Fuzzing ciblé | Deux campagnes de 6 s à deux workers, reconnaissance v1 et lecture bornée. Aucune anomalie signalée. |
| govulncheck v1.10.0, Go 1.27.5 | Aucun symbole vulnérable sur la cible native, même alerte de module Windows GO-2026-5024 que l’audit initial, sans appel détecté sur la cible native. Base datée du 4 décembre 2026. |
| govulncheck v1.10.0, Go 1.23.0 | Deux résultats au niveau symbole de la bibliothèque standard, dont un limité à Windows. Le résultat confirme la distinction entre compatibilité de build et choix d’une chaîne de distribution maintenue. |
| gosec v2.30.0 | Quatre alertes, contre sept à l’audit initial. Deux constats historiques hors S2 (G115 sur le descripteur de capture et G602 sur un index gardé). Deux G103 signalent les deux conversions de pointeur du même appel Darwin. Aucun masquage ajouté. |
| Staticcheck 2026.2.2 (0.8.2) | Les deux ST1005 historiques restent présents. Un SA1019 supplémentaire vise le numéro d’appel système Darwin déprécié. Aucun masquage ajouté. |

Le binaire gosec affiche `dev` avec `-version`; la version du module
de son binaire est `v2.30.0` selon `go version -m`. Les G103 et le
SA1019 correspondent au contrôle d’ACL macOS sur descripteur via
`fgetattrlist`. Le tampon de taille fixe n’est jamais interprété si
la réponse est trop courte ou dépasse sa capacité. L’appel est isolé,
testé sur macOS avec une ACL réelle appliquée à une fixture, et disponible
sans cgo ni nouvelle dépendance. Le numéro déprécié est une dette de
portabilité à réévaluer avant distribution. Les alertes historiques de
capture et de style restent dans leur périmètre d’origine.

La revue différentielle a vérifié la base `317d1db`, les fichiers suivis
et les nouveaux fichiers. Ses points ont conduit à comparer les
permissions attendues du temporaire, distinguer publication incertaine
et nettoyage après publication vérifiée, conserver le descripteur S1
et accepter les identifiants historiques comportant une barre oblique.
Les preuves sont natives sur macOS. Les affirmations Linux et BSD sur le
stockage reposent sur les primitives documentées et la compilation, sans
recette native de ces systèmes.

## Version minimale Go

Conserver la directive `go 1.23.0` pendant S2. Elle facilite la
compatibilité actuelle des builds, mais Go 1.23 est hors maintenance.
Avant diffusion, retenir une version minimale maintenue au moment de
la sortie. Au 10 décembre 2026, Go 1.26 est la plus ancienne branche
maintenue après la sortie de 1.27. Épingler une chaîne de compilation
corrigée sur une branche maintenue pour produire les binaires. Go 1.27.5
est la version effectivement essayée dans S2.
[Politique de maintenance et historique des versions](https://go.dev/doc/devel/release#policy).

Go 1.24 introduit `os.Root` pour contenir les chemins sous un parent
ouvert. Go 1.25 ajoute notamment `Link`, `Rename`, `MkdirAll`,
`ReadFile` et `WriteFile`. Après hausse du minimum, `os.Root`
pourrait simplifier l’accès de plusieurs opérations à un parent
épinglé et limiter les échappements d’une racine désignée. Il suit
certains liens relatifs autorisés, accepte des périphériques et ne
fournit ni une comparaison d’identité atomique avant mutation, ni un
renommage exclusif, ni une lecture bornée prête à l’emploi. Les
contrôles de type, la politique des liens terminaux, les primitives
exclusives et les vérifications d’ACL resteraient à traiter. La
simplification mérite une évaluation distincte lors du changement de
version et des essais natifs macOS, Linux et BSD.
[Documentation de `os.Root`](https://pkg.go.dev/os#Root) ·
[Résolution des chemins](https://go.dev/blog/osroot) ·
[Publication exclusive sur Linux](https://man7.org/linux/man-pages/man2/rename.2.html) ·
[Attributs de sécurité Darwin](https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/getattrlist.2.html) ·
[Capacités d’ACL FreeBSD](https://man.freebsd.org/cgi/man.cgi?query=pathconf&sektion=2).

## Complément après revue indépendante

La revue indépendante valide la séparation du stockage et des schémas.
Elle conclut qu’APP-01 est corrigé dans les parcours vérifiés, qu’APP-03
est corrigé pour le stockage et que RST-01 est corrigé pour les formes
minimales visées. APP-04 et RST-02 restent réduits sous l’hypothèse
d’un seul écrivain dans un répertoire local de confiance. La durabilité
du renommage après coupure électrique reste hors du contrat.

| Constat | Preuve avant correction | Correction et preuve après |
| --- | --- | --- |
| S2-ACL-01 | Avec les réponses NetBSD simulées, l’adaptateur antérieur autorisait FFS avec ACL POSIX.1e ou NFSv4 actives, résultat indéterminé ou erreur de la requête de capacité. | Sur FFS, `Fpathconf` doit répondre explicitement zéro pour `_PC_ACL_EXTENDED` (14) et `_PC_ACL_NFS4` (17). Toute autre famille ou réponse est refusée. Les tests à réponses contrôlées passent. |
| S2-TUI-01 | Le test du modèle observait le passage à la capture dédiée après un résultat de publication incertaine. | Le modèle garde le diagnostic pendant la navigation, bloque une nouvelle séance et protège la soumission texte et QCM dans une séance ouverte. La capture ordinaire et la sortie restent couvertes. |
| S2-TUI-02 | Les tests EN→FR et FR→EN observaient la langue enregistrée avec l’ancien catalogue encore actif. | Le modèle applique immédiatement la langue lorsque la publication est confirmée. L’avertissement s’affiche dans cette langue, le brouillon est propre et un nouvel appui sur la touche de sauvegarde n’écrit rien. |
| APP-01 | Le chemin sur la base exacte `317d1db` est établi par lecture du code. Le RED d’écrasement de bout en bout n’a pas été exécuté. | Le binaire CLI et le modèle TUI S2 refusent l’enregistrement sur un JSON étranger synthétique en EN/FR. La réponse n’est pas comptabilisée. Les octets et les inodes du JSON, des préférences et du voisin restent identiques. Une progression v1 émise normalement par le binaire de base reste lisible et modifiable avec S2. |

NetBSD 10 et les versions suivantes peuvent activer des ACL sur FFS.
Le contrôle de nom délimite la famille dont la sémantique a été vérifiée.
L’autorisation provient des réponses sur le descripteur de la destination
et sur celui du temporaire. Une erreur système, une réponse indéterminée
ou une requête non prise en charge entraîne un refus. Le contrat de
consultation et la politique de suppression ne dépendent pas de ce
contrôle. Les sélecteurs viennent des en-têtes NetBSD. La version utilisée
de `x/sys/unix` fournit `Fpathconf` et renvoie le résultat système et son
erreur. Les listes locales OpenBSD et DragonFly ne s’appliquent qu’à leurs
propres familles. FreeBSD garde son refus conservateur lorsque des ACL
sont prises en charge. Ces politiques n’impliquent aucune copie générale
des métadonnées. Sur l’hôte macOS, une injection limitée aux réponses de
l’adaptateur NetBSD a vérifié la préservation des octets, de l’inode,
du mode, de l’UID, du GID et des dates de modification et de changement,
que le refus frappe la cible ou le temporaire. Sur première création
refusée, ni destination ni temporaire ne sont restés.
[En-tête NetBSD](https://raw.githubusercontent.com/NetBSD/src/netbsd-10/sys/sys/unistd.h)
· [Sémantique FFS de `pathconf`](https://raw.githubusercontent.com/NetBSD/src/netbsd-10/sys/ufs/ufs/ufs_vnops.c#L1981)
· [Enrobage x/sys v0.30.0](https://github.com/golang/sys/blob/v0.30.0/unix/zsyscall_netbsd_amd64.go#L910).

Les contrôles après correction ont été exécutés sur macOS ARM64 avec
Go 1.27.5. Tests ciblés, suite complète, détecteur de courses, vet et
build en mode module lecture seule ont réussi. Go 1.23.0 a compilé le
module et passé les tests ciblés. Les compilations croisées couvrent
Darwin AMD64, Linux ARM64/AMD64 et les quatre BSD AMD64 concernés,
y compris la compilation des tests de stockage BSD. NetBSD et les
autres BSD restent sans preuve native. Les analyses macOS gardent les
quatre alertes gosec et les trois alertes Staticcheck du lot initial,
dont G103 et SA1019 sur la détection d’ACL Darwin, sans masquage.
P5 couvre la qualification native des cibles, la politique BSD, les ACL
triviales FreeBSD, l’alternative Darwin et la future chaîne Go maintenue.

## Suivi et livraison

| Constat | Verdict du lot |
| --- | --- |
| APP-01 | Corrigé dans les parcours CLI/TUI vérifiés côté S2. Le RED de bout en bout est non exécuté. |
| APP-03 | Corrigé pour le stockage. Le durcissement des autres entrées reste en S4. |
| APP-04 | Réduit. Le mainteneur accepte la fenêtre TOCTOU résiduelle sur un nom existant dans le modèle local à un seul écrivain. |
| RST-01 | Corrigé pour les formes minimales visées. La reconnaissance utilise le schéma historique attesté. |
| RST-02 | Réduit. Le mainteneur accepte la fenêtre résiduelle avant `unlinkat` dans le même modèle. |
| S2-ACL-01 | Corrigé. Validation native NetBSD différée à P5. |
| S2-TUI-01 et S2-TUI-02 | Corrigés. |
| S2-PORT-01 | Reporté à P5. |
| APP-06 | Permissions historiques POSIX conservées pendant S2. La politique XDG et les modes de création de répertoires sont traités dans [P4.3.1](CLISATI_TRANSITION.md#politique-xdg-et-correction-app-06). |

Le 10 décembre 2026, le mainteneur a accepté S2 et l’architecture
`internal/storage`. La relecture finale ciblée n’a identifié aucun nouveau
défaut bloquant. Le mainteneur accepte explicitement l’absence du RED
expérimental de bout en bout pour APP-01, au regard de la cause établie
par le code, du RED de reconnaissance, des GREEN indépendants CLI et TUI
EN/FR, de la préservation des octets, des inodes et des fichiers voisins,
et de la compatibilité historique vérifiée.

Le mainteneur a intégré et publié S2 sur `dev` à `c4f0135`, puis supprimé
sa branche de travail. [Décision d’acceptation](DECISIONS.md#2026-12-10--acceptation-définitive-de-s2).

Message de commit retenu `fix(storage): prevent unsafe progress writes and harden file access`.

## Inventaire exhaustif du diff local

### Racine du dépôt

- [PROJECT_STATE.md](../PROJECT_STATE.md) — modifié.
- [README.md](../README.md) — modifié.
- [TODO.md](../TODO.md) — modifié.

### `docs`

- [ARCHITECTURE.md](ARCHITECTURE.md) — modifié.
- [CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md](CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md) — modifié.
- [DECISIONS.md](DECISIONS.md) — modifié.
- [PROGRESS_RESET_SAFETY.md](PROGRESS_RESET_SAFETY.md) — modifié.
- [SECURITY_AUDIT.md](SECURITY_AUDIT.md) — modifié.
- [SPEC.md](SPEC.md) — modifié.
- [STORAGE_WRITE_SAFETY.md](STORAGE_WRITE_SAFETY.md) — ajouté.

### `internal/app`

- [bilingual_review_test.go](../internal/app/bilingual_review_test.go) — modifié.
- [cli_localization.go](../internal/app/cli_localization.go) — modifié.
- [cli_localization_test.go](../internal/app/cli_localization_test.go) — modifié.
- [corpus_test.go](../internal/app/corpus_test.go) — modifié.
- [preferences.go](../internal/app/preferences.go) — modifié.
- [preferences_command.go](../internal/app/preferences_command.go) — modifié.
- [preferences_test.go](../internal/app/preferences_test.go) — modifié.
- [progress_test.go](../internal/app/progress_test.go) — modifié.
- [recording_test.go](../internal/app/recording_test.go) — modifié.
- [root.go](../internal/app/root.go) — modifié.
- [short_sessions_test.go](../internal/app/short_sessions_test.go) — modifié.
- [training_session.go](../internal/app/training_session.go) — modifié.

### `internal/i18n`

- [interface.go](../internal/i18n/interface.go) — modifié.
- [storage.go](../internal/i18n/storage.go) — ajouté.

### `internal/progress`

- [progress.go](../internal/progress/progress.go) — modifié.
- [progress_test.go](../internal/progress/progress_test.go) — modifié.
- [reset.go](../internal/progress/reset.go) — modifié.
- `internal/progress/reset_other.go` — supprimé.
- `internal/progress/reset_unix.go` — supprimé.
- [reset_unix_test.go](../internal/progress/reset_unix_test.go) — modifié.
- [storage_unix_test.go](../internal/progress/storage_unix_test.go) — modifié.

### `internal/storage`

- [acl_bsd.go](../internal/storage/acl_bsd.go) — ajouté.
- [acl_dragonfly.go](../internal/storage/acl_dragonfly.go) — ajouté.
- [acl_freebsd.go](../internal/storage/acl_freebsd.go) — ajouté.
- [acl_netbsd.go](../internal/storage/acl_netbsd.go) — ajouté.
- [acl_netbsd_test.go](../internal/storage/acl_netbsd_test.go) — ajouté.
- [acl_openbsd.go](../internal/storage/acl_openbsd.go) — ajouté.
- [file_other.go](../internal/storage/file_other.go) — ajouté.
- [file_unix.go](../internal/storage/file_unix.go) — ajouté.
- [file_unix_test.go](../internal/storage/file_unix_test.go) — ajouté.
- [platform_bsd.go](../internal/storage/platform_bsd.go) — ajouté.
- [platform_darwin.go](../internal/storage/platform_darwin.go) — ajouté.
- [platform_darwin_test.go](../internal/storage/platform_darwin_test.go) — ajouté.
- [platform_linux.go](../internal/storage/platform_linux.go) — ajouté.
- [replace_unix.go](../internal/storage/replace_unix.go) — ajouté.
- [storage.go](../internal/storage/storage.go) — ajouté.
- [storage_test.go](../internal/storage/storage_test.go) — ajouté.

### `internal/tui`

- [bilingual_review_test.go](../internal/tui/bilingual_review_test.go) — modifié.
- [preferences.go](../internal/tui/preferences.go) — modifié.
- [readable_test.go](../internal/tui/readable_test.go) — modifié.
- [recording_test.go](../internal/tui/recording_test.go) — modifié.
- [preferences_test.go](../internal/tui/preferences_test.go) — modifié.
- [session.go](../internal/tui/session.go) — modifié.
- [tui.go](../internal/tui/tui.go) — modifié.
