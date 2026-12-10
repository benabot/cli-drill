# Sécurisation de la suppression de progression

Ce document conserve la recette de S1, intégrée et publiée à `317d1db`.
Pour le contrat courant, le [rapport S2](STORAGE_WRITE_SAFETY.md) précise
la reconnaissance v1 renforcée, la lecture bornée et la vérification
du contenu avant suppression.

## Constat

P4.2 a été acceptée, intégrée par fast-forward et publiée à `af762ba`.
Le correctif part de ce commit sur `fix/progress-reset-safety`. L’arbre
et l’index étaient propres, et `HEAD`, `dev` et la référence locale
`origin/dev` concordaient. Le worktree ShellReflex est hors périmètre.

Sur des cibles synthétiques, le binaire de base a supprimé un texte
étranger, un objet JSON v1 étranger et un répertoire vide, avec le code
zéro et le message de succès. Le seul appel applicatif à `progress.Reset`
était la commande Cobra, qui exigeait `--yes` et vérifiait la collision
avec les préférences. `Reset` appelait ensuite directement `os.Remove`.
`Load` accepte notamment `{}`, les champs inconnus et une version omise.
Sa compatibilité de lecture ne suffit donc pas pour autoriser une suppression.
[Constat P4.2](P42_RELEASE_CONSISTENCY.md#écart-fonctionnel).

## Contrat et compatibilité

| Cas | Résultat |
| --- | --- |
| Sans `--yes` | Refus avec le diagnostic de confirmation existant. |
| Progression v1 reconnue, vide ou avec historique, à l’emplacement XDG ou ailleurs | Suppression après confirmation. Le nom et l’extension sont libres. Les chemins relatifs et absolus, les composants `.` et `..` et les parents liés à un répertoire sont acceptés selon la résolution du système. |
| Cible absente ou arborescence absente | Succès idempotent sans création. Un lien pendant ou un chemin invalide donne un refus. |
| Fichier texte, vide, JSON étranger, invalide ou ambigu, version inconnue | Refus, avec conservation des octets et sans affichage du contenu. |
| Répertoire vide ou non, FIFO, autre fichier spécial, lien symbolique terminal, fichier avec plusieurs liens physiques | Refus. Un lien terminal reste intact, de même que sa cible. |
| Fichier de préférences, y compris via un chemin équivalent, un alias de parent, un lien symbolique ou physique | Refus par la protection CLI existante. |
| Lecture ou suppression refusée, changement détecté pendant la validation | Code non nul et diagnostic EN/FR. Aucune conversion, écriture ou migration. |

La règle de suppression exige un objet JSON UTF-8 conforme au décodeur v1,
avec au moins `completed_exercises` ou `chapter_scores`. Elle exclut les
clés inconnues, doublons et variantes de casse au niveau racine ou des
compteurs, et les doublons d’identifiants dans la table des scores. Les
acquis doivent contenir une clé de forme `chapter-id/item-id` et les
identifiants de score doivent être non vides. Les versions omises,
conteneurs `null`, compteurs partiels et identifiants retirés restent
admis selon cette règle. L’ancien sérialiseur écrivait déjà les cinq
champs v1. Le chargeur et la sauvegarde conservent leurs comportements.
Un objet lisible mais insuffisamment reconnaissable reste intact.

## Chemins et concurrence

Sur Unix, la confirmation et la protection des préférences restent à
l’entrée CLI. `Reset` ouvre le répertoire parent, inspecte l’entrée sans
suivre le lien terminal, puis l’ouvre sans suivi et en mode non bloquant.
Il vérifie le descripteur avant de lire. L’identité, le mode, le nombre
de liens, la taille et les dates de modification et de changement sont
comparés à nouveau avant `unlinkat` en mode fichier. Le parent ouvert
fixe la résolution de l’alias. Sur les plateformes hors Unix, le reset
refuse l’opération. [Sémantique de `unlinkat`](https://man7.org/linux/man-pages/man2/unlink.2.html).

La dernière comparaison et la suppression sont distinctes. Un autre
processus ayant accès en écriture au parent peut encore substituer une
entrée entre ces opérations. Le correctif vise le modèle local à un
seul écrivain et ne fournit pas de verrouillage contre un répertoire
hostile. Un fichier étranger reproduisant exactement le format peut
aussi être reconnu. Le contrôle porte sur le format et les métadonnées,
sans preuve de propriété.

## Validations

- **Avant correction.** Les tests de non-régression ont échoué sur les
  contenus étrangers ou non reconnus, le répertoire vide, la FIFO et les
  refus CLI EN/FR. L’ancien code renvoyait un succès et supprimait les
  cibles. Un test supplémentaire a révélé que le décodeur accepte des
  octets UTF-8 malformés en les remplaçant, d’où le contrôle UTF-8 propre
  à la suppression.
- **Après correction.** Cinq passages de `go test ./internal/progress
  ./internal/app ./internal/i18n -run '(Reset|CLICatalog)' -count=5`
  couvrent le format, la compatibilité historique, les chemins, les
  diagnostics et les effets sur disque. Les tests de permissions (UID
  501) couvrent lecture et suppression refusées. Des substitutions,
  réécritures, disparitions et ajouts de liens sont testés avant la dernière
  vérification.
- **macOS 27.2.1 arm64, Go 1.27.5.** `go test ./...`,
  `go test -race ./...`, `go vet ./...`, `go build -mod=readonly ./...`
  et contrôles de formatage et de diff réussis. Binaire temporaire
  vérifié en EN/FR avec HOME et XDG isolés, sur des cibles synthétiques.
- **Go minimal 1.23.0.** Build complet et mêmes tests ciblés réussis
  sur macOS arm64 avec `GOTOOLCHAIN=go1.23.0`.
- **Compilation croisée.** `CGO_ENABLED=0 go build -mod=readonly ./...`
  réussi avec Go 1.27.5 pour Linux amd64/arm64, FreeBSD, OpenBSD, NetBSD
  et DragonFly BSD sur amd64. La vérification est limitée à la compilation
  sur ces cibles. Les tests automatisés couvrent le parcours modifié
  sans nouvelle campagne PTY ou recette physique.

## Audit indépendant et acceptation

L’audit applicatif indépendant conclut que le correctif est acceptable
pour intégration dans le modèle local à un seul écrivain. Le mainteneur
l’a accepté avec les réserves **RST-01** sur les formes de progression
minimales et **RST-02** sur la fenêtre entre la dernière vérification
et la suppression. Un répertoire hostile ou partagé permet encore des
substitutions concurrentes. La reconnaissance du format ne prouve pas
la propriété du fichier.

Le mainteneur a intégré S1 par fast-forward et publié `dev` à `317d1db`.
S2 étend les vérifications au stockage et resserre la reconnaissance
avant suppression. L’acceptation de S1 couvre le correctif reset.
Le logiciel reste en préparation avant diffusion publique.
[Bilan de l’audit](SECURITY_AUDIT.md) ·
[Backlog](../TODO.md#s1--sécurisation-de-reset).
