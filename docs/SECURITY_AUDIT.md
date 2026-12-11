# Bilan de l’audit de sécurité applicatif

## Périmètre et méthode

L’audit indépendant du 10 décembre 2026 a porté sur CLI-Drill avant son
renommage, sur la base `af762ba29089e291f39c1f5e0d1e91e2a3b02749` et avec
le correctif reset local. Il a couvert le diff et ses appelants, le stockage,
les entrées CLI et TUI, la capture, le presse-papiers, le corpus embarqué
et les dépendances. Les contrôles ont utilisé une copie de travail et
des données synthétiques, avec HOME et XDG isolés.

CLI-Drill s’exécute avec les droits du compte courant, hors ligne, sans compte
ni serveur. Les actifs protégés sont la progression, les préférences, les
fichiers voisins, l’intégrité du terminal, le presse-papiers et les artefacts.
Les chemins et variables d’environnement, les contenus locaux, les entrées
terminal et les dépendances délimitent les frontières de confiance. La revue
a considéré les erreurs de sélection, les données corrompues, les répertoires
partagés ou hostiles et la concurrence entre instances. Le modèle de stockage
retenu suppose un répertoire local de confiance et un seul écrivain.

La revue manuelle des flux et invariants a été complétée par de l’analyse
statique, des scans de dépendances, des tests et des essais du binaire.
Les skills utilisés étaient `cli-drill-spec`, `security-review`,
`differential-review`, `security-best-practices`, `go-workflow` et
`test-strategy`. Context7 et la documentation Go ont servi à vérifier
les garanties des API et le support de la chaîne de compilation.

## Résultats

| Contrôle | Résultat observé |
| --- | --- |
| Go 1.27.5, macOS arm64 | `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...` et `go mod verify` réussis. Essais CLI EN/FR réussis avec accès réseau interdit au processus. |
| Go 1.23.0 | Build et tests ciblés réussis. Cette compatibilité de compilation ne constitue pas un maintien de sécurité. Le scan signale deux chemins vers des symboles de la bibliothèque standard, dont les conditions d’application n’ont pas été établies sur le binaire macOS audité. |
| govulncheck v1.10.0 | Aucun symbole vulnérable signalé avec Go 1.27.5 en analyse source macOS arm64, Linux amd64 et FreeBSD amd64, ni dans le binaire macOS scanné. Une alerte de module concerne Windows hors des cibles auditées (GO-2026-5024). Base officielle datée du 4 décembre 2026. |
| gosec v2.30.0 | Sept alertes examinées, dont quatre sur l’usage de chemins variables, une sur les permissions d’un parent et deux non retenues après revue des gardes d’index et de la conversion d’un descripteur. Aucune erreur d’analyse. |
| Staticcheck 2026.2.2 (v0.8.2) | Deux alertes de style ST1005 sur une chaîne d’erreur. |
| Fuzzing et PTY | Deux campagnes ciblées de six secondes sur la reconnaissance de progression et le rendu de la capture ont réussi. La recette PTY locale a confirmé en EN/FR la restauration du terminal sur les signaux traités et la préservation des réponses déjà enregistrées. |

Couverture d’instructions mesurée : progression **84,7 %**, application
**87,5 %**, TUI **92,9 %**, XDG **100 %**, chapitres **77,2 %**, comparateurs
**100 %**. La fonction Unix `Reset` atteint **92,9 %**.

## Verdict et suivi

Le mainteneur accepte le correctif reset après audit indépendant, avec les
réserves **RST-01** et **RST-02**. Il a ensuite intégré et publié S1 sur
`dev` à `317d1db`.
[Décision](DECISIONS.md#2026-12-10--acceptation-du-correctif-reset-après-audit)
· [Contrat de reset](PROGRESS_RESET_SAFETY.md).

| Constats | Classement et suivi |
| --- | --- |
| **APP-01** | Défaut d’intégrité des données corrigé et accepté en S2. |
| **APP-02** | Corrigé. Le mainteneur a accepté S3 et intégré le correctif dans `dev` à `e03e9e2`. |
| **APP-03** | Corrigé dans le périmètre retenu en S2 pour le stockage et en S4 pour les autres entrées. Les limites résiduelles du collage terminal sont acceptées. |
| **APP-04** | Risque réduit en S2. La fenêtre résiduelle est acceptée dans le modèle local. |
| **APP-05** | Corrigé en S4 sur les parcours CLI, TUI et complétion Cobra examinés. |
| **APP-06** | Corrigé en P4.3.1. Le mainteneur a accepté, intégré et publié le correctif sur `dev` à `d2e9ca74d5bfe2f951a0038a77bd9e9140d48918`. [Contrat et tests](CLISATI_TRANSITION.md#politique-xdg-et-correction-app-06). |
| **RST-01**, **RST-02** | Risques résiduels de reconnaissance et de substitution concurrente, acceptés dans le modèle local. Réexamen ciblé en S2 si pertinent. |

Les faux positifs techniques écartés sont distingués des alertes
contextuelles du stockage et de la dette de style. Le rapport technique
complet et les détails de reproduction des constats ouverts restent
dans la conversation de l’audit. [Backlog de remédiation](../TODO.md#remédiation-de-sécurité).

## Conditions de diffusion

Le logiciel reste en préparation. Les quatre lots S1 à S4 sont clos et
publiés sur `dev`. S4 est intégré à `dc8a9c7`. P4.3.1 a été publiée à
`d2e9ca7` avec le correctif APP-06 et la préparation de la transition vers Clisati.
Les réserves de portabilité et les validations natives complémentaires
restent planifiées en P5 avec la sécurité de distribution. P5 doit utiliser une
chaîne Go maintenue et épinglée, vérifier les dépendances et la provenance
des artefacts et définir le canal de signalement des vulnérabilités.
Après remédiation et renommage, un seul audit différentiel final reste prévu
avant publication. Il vérifiera la fermeture
des constats bloquants, les risques résiduels explicitement acceptés et les
artefacts effectivement distribués.

L’exécution native a porté sur macOS arm64. Les autres résultats de
plateforme relèvent des scans source ou de la compilation. Le PTY est
une simulation, le fuzzing était borné et la couverture ne mesure pas
l’absence de vulnérabilité. Ce bilan n’est pas une certification.


## Remédiation S2 du 10 décembre 2026

S2 a été implémenté depuis `317d1db` et publié sur `dev` à `c4f0135`. Le tableau ci-dessous
actualise le suivi. Les constats et résultats de l’audit initial restent
consignés ci-dessus.

| Constat | État du correctif S2 |
| --- | --- |
| APP-01 | L’écriture exige une progression reconnue ou une destination encore absente. Les cas étrangers et ambigus sont protégés. |
| APP-03 | Les lectures de stockage contrôlent le type, l’identité et les limites de 16 Mio et 64 Kio. Les autres entrées relèvent de S4. |
| APP-04 | Les conflits observables bloquent la publication. La première création est sans écrasement. Une fenêtre résiduelle existe pour une entrée existante. |
| RST-01 | La reconnaissance est resserrée sur la forme émise par les sérialiseurs v1 historiques. |
| RST-02 | Le parent et la cible sont épinglés pour la suppression, avec relecture bornée et vérification avant unlink. La mutation par nom reste distincte du contrôle. |

Les tests, analyses, différences de plateforme et limites figurent dans le
[rapport S2](STORAGE_WRITE_SAFETY.md).

### Suite de la revue indépendante

Le complément traite le refus d’écriture NetBSD en l’absence de preuve
d’une configuration sans ACL, la suspension des soumissions TUI après
publication incertaine et l’application immédiate de la langue après une
publication confirmée avec avertissement. La preuve expérimentale APP-01
couvre le refus et la préservation des données synthétiques en CLI et
TUI côté S2. Le RED d’enregistrement sur la base reste non exécuté.
Après la relecture finale ciblée, le mainteneur accepte S2, l’architecture
`internal/storage` et l’absence du RED expérimental de bout en bout
d’APP-01. APP-01, APP-03 pour le stockage, RST-01 et les trois corrections
S2-ACL-01, S2-TUI-01 et S2-TUI-02 sont acceptés comme corrigés. APP-04 et
RST-02 sont réduits. Leurs risques résiduels sont acceptés dans le modèle
local à un seul écrivain. La validation native NetBSD et S2-PORT-01
relèvent de P5. Le mainteneur a publié `dev` à `c4f0135` et supprimé la
branche de travail de S2.
[Décision](DECISIONS.md#2026-12-10--acceptation-définitive-de-s2) ·
[Complément S2 et preuves](STORAGE_WRITE_SAFETY.md#complément-après-revue-indépendante).

## Remédiation S3 du 10 décembre 2026

Les parcours TUI de réponse et de filtrage ont déclenché `pbpaste` sur la
base synthétique. Le correctif les remplace par la réception du collage
encadré du terminal. Le test PTY exécute les commandes effectivement
retournées par les modèles et les sentinelles n’observent plus
d’invocation. Le graphe Go contient toujours `atotto/clipboard` via
Bubbles. Le mainteneur valide les preuves RED → GREEN et le collage
natif sous PTY, accepte la dépendance transitive et clôt APP-02. La
recette physique Ghostty est facultative et n’a pas été réalisée.

À la clôture de S3, le périmètre S4 comprenait la réception du collage
encadré, les autres entrées hors stockage et APP-05. Les alertes
historiques des scanners restent consignées. [Rapport S3](CLIPBOARD_SAFETY.md).

## Remédiation S4 du 10 décembre 2026

Le correctif borne les entrées restantes d’APP-03 sur les
parcours documentés, dont la réception TUI avant Bubble Tea v1.3.4.
Pour APP-05, les contrôles des valeurs dynamiques sont échappés
avant affichage et le refus des formats étrangers conserve un message
de catégorie. Les garanties, preuves et limites figurent dans le
[rapport S4](INPUT_DIAGNOSTICS_SAFETY.md). Le mainteneur accepte le
correctif, les validations automatisées et les limites résiduelles du
collage terminal. La validation native est limitée à macOS ARM64. S4
a été intégré et publié sur `dev` à `dc8a9c7`.
[Décision d’acceptation](DECISIONS.md#acceptation-s4).
