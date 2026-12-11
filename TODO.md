# Backlog — Clisati V2

**Mis à jour le 11 décembre 2026.** P3 est clôturée à `93e5760`. P4.1 a été
acceptée, intégrée et publiée sur `dev` à `d366138`. P4.2 a été
acceptée, intégrée et publiée sur `dev` à `af762ba`. Le correctif de
reset (S1) a été accepté, intégré et publié sur `dev` à `317d1db`.
S2 est accepté, intégré et publié sur `dev` à `c4f0135`.
S3 et S4 sont intégrés et publiés sur `dev` à `e03e9e2` et `dc8a9c7`.
P4.3.1 est intégrée et publiée à `d2e9ca7`. P4.3.2 est intégrée dans `dev`
à `a445967`. P4.3.3 est acceptée, intégrée et publiée sur `dev` à `2cfec30`.
P4.3.4 et son complément sur la politique de release sont intégrés et
publiés sur `dev` à `d32f68b`. Le mainteneur a accepté P4.3.5, l’a intégrée
et publiée sur `dev` à `7a95d2a`, puis a supprimé la branche de travail.
P4 et la transition Clisati sont clôturées. P5.0 est intégrée et publiée
sur `dev` à `4ba82ab`. P5.1 est acceptée, intégrée et publiée sur `dev`
à `e6334c4` et `13a1019`. P5.1.1 est acceptée localement, intégrée et
publiée sur `dev` à `cae098d`. P5.2.1 est acceptée localement et sera
clôturée après intégration et publication sur `dev`. P5.2.2 est la
prochaine mission.
[Validation bilingue](docs/P34_BILINGUAL_VALIDATION.md) ·
[Rapport P4.1](docs/P41_LEGACY_REFERENCES.md) ·
[Rapport P4.2](docs/P42_RELEASE_CONSISTENCY.md).

### Rappel historique P0 à P2

P0.1 à P0.3 et P1.1 à P2.4 sont terminées.
Le corpus P2.5 est publié. P2.6 est terminée et publiée sur `dev` à `91efab0`
après recette macOS avec Ghostty. La [feuille de route de lancement](#lancement-public-p3-p6)
prépare les travaux P3.1 à P6. Le stockage initial (`25c344b`) est complété par les
corrections acceptées de `fix/progress-storage-hardening` (P1.1b).
Migration fonctionnelle V2 partielle. P1.2 est terminée et validée : implémentation
`e7b4170` et complément de tests `a60c819`, depuis `dev` à `1f61cb9`.
Son intégration et sa publication sur `dev` sont réalisées à `be2bf2b`.
P1.3 est terminée, validée et intégrée dans `dev` à `db40d00`.
P1.4 est terminée et validée après recette réelle dans Terminal.app sous macOS.
P1 est clôturée et intégrée dans `dev` à `ef9b0a5`. P2.0 est terminée et
approuvée le 8 novembre 2026, intégrée et publiée à `91f13c6`.
P2.1 est terminée et validée le 8 novembre 2026 sur `feat/pedagogical-metadata`,
base `91f13c6`. La finalisation autorise commit, intégration par fast-forward
dans `dev` et publication de `origin/dev`, en conservant la branche de travail.
P2.1 est intégrée et publiée à `ab2096c`. P2.2 est intégrée et publiée à
`3ecdf9c` après huit essais manuels dans Terminal.app le 9 novembre 2026.
P2.3 est intégrée et publiée à `1e0c396` après six essais manuels le même jour.
P2.4 est intégrée et publiée sur `origin/dev` à `f096eec` après huit tests
manuels réussis dans Terminal.app.

## P0 — Simplification du périmètre

- [x] Formaliser la vision V2 et la distinguer de l'implémentation dans les documents.
- [x] Charger exclusivement les chapitres intégrés pour CLI/TUI et leur liste,
  sans charger les anciens YAML utilisateur ; conserver intégralement leurs fichiers.
- [x] Retirer la lecture et les diagnostics du TOML dotfiles de la surface CLI/TUI
  (P0.2), sans toucher aux anciens fichiers utilisateur.
- [x] Retirer `init`, `scan`, `generate`, `directory`, `search`, `show`,
  `--config` et les écrans Configuration, Scan et Annuaire.
- [x] Découpler les métadonnées de `chapter` du catalogue ; retirer génération,
  conversion vers l'annuaire, packages abandonnés et dépendance TOML (P0.3 intégrée).
  Conserver le corpus, les moteurs, les contrôles terminal et le chemin JSON existant.
- [x] Conserver les vérifications techniques TTY, dimensions, couleurs et capture
  clavier ; ne pas les confondre avec la détection d'outils ou de dotfiles.
- [x] Tester sur des données synthétiques que le changement de chargement ne
  supprime, ne déplace, ne réécrit ni ne purge les anciennes données JSON/YAML/TOML.
  Le premier lancement et les consultations ne doivent provoquer aucune migration écrite.

## P1 — Fiabilité des entraînements — terminée et validée

Clôture validée le 8 novembre 2026 après réussite des huit tests manuels P1.4
dans Terminal.app sous macOS, sans défaut bloquant ou important. Les compléments
non réalisés sont conservés explicitement dans la section différée ci-dessous.

- [x] Sauvegarder atomiquement la progression ; conserver les champs et résultats
  historiques, refuser l'écrasement silencieux d'un JSON invalide ou non pris en charge
  (P1.1 terminée, corrections P1.1b acceptées). Temporaire voisin, Sync, fermeture et renommage ;
  nouveaux fichiers privés et modes POSIX existants conservés. Un seul écrivain,
  sans garantie contre une coupure électrique ni copie des ACL/attributs étendus.
  P1.1b traite exclusivement les `null` invalides, l'ouverture des cibles en écriture
  sans troncature et les tests d'erreurs et d'ordre des opérations `Sync`/`Close`.
- [x] Partager la règle d'enregistrement CLI/TUI ; persister chaque réponse
  réellement soumise, sans doublon lors du feedback, d'un retour ou d'une sortie
  (P1.2 terminée et validée). Sauvegarde avant feedback ; erreur visible et réponse
  TUI conservée pour une nouvelle tentative de sauvegarde.
- [x] Ne pas créer de tentative pour l'aide, une solution affichée, la navigation
  ou un EOF vide ; tester retries, EOF après réponse et interruption
  (P1.2 terminée et validée). Validations sans texte ignorées ; compteurs v1 inchangés.
- [x] P1.4 : afficher et sélectionner les choix des cinq QCM dans la TUI avec
  flèches/j/k, Entrée, feedback et explication ; réutiliser correction P1.3 et
  enregistrement P1.2. Tests du corpus, interruptions, sauvegarde unique et erreurs
  réussis ; recette réelle dans Terminal.app validée.
- [x] P1.4 : lancer directement Keyboard shortcuts lorsqu'un seul chapitre de
  capture existe ; réutiliser le moteur dédié et conserver le navigateur sinon.
  Start training et Browse chapters conservent leurs comportements existants.
  Essais sous pseudo-terminal et recette réelle dans Terminal.app réussis.
- [x] Recette Terminal.app préalable rapportée par l'utilisateur : bannière,
  palette, navigation, aide complète, footer compact aux dimensions testées,
  redimensionnement, thèmes, progression et capture validés. Pas de refonte de layout.
- [x] Corriger les commandes sans effacer casse, options ou espaces significatifs ;
  garder les variantes explicites et la normalisation des raccourcis
  (P1.3 terminée et validée). Routage commun par `chapter.Item.MatchAnswer` ;
  espaces normalisés uniquement pour mots/pipes simples, autres commandes
  littérales, noms pédagogiques nus tolérants à la casse et raccourcis dédiés.
  Corpus et progression inchangés ; variantes, QCM, faux positifs, parcours
  CLI/TUI et sept mutations testés. Les équivalences complexes non déclarées
  et changements de casse des libellés de workflow ne sont pas déduits.
  Après revue : collage multiligne refusé avant Bubbles (terminal et `Ctrl+V`),
  sans tentative ni écriture ; reprise après édition et tabulations de bord
  testées dans les deux interfaces, raccourcis inchangés.
- [x] Donner priorité à la saisie des réponses et des filtres avant les raccourcis globaux (navigation P0.2).
- [x] Valider la capture réelle, les interruptions, la restauration du terminal et
  le retour TUI dans Terminal.app sous macOS. Les compléments relatifs aux terminaux
  indisponibles et aux cas d'erreur restent différés.
- [x] Démarrer directement un chapitre textuel depuis Start training, sans configuration
  ni activation implicite de capture brute (P0.2).

<a id="p2--feuille-de-route-pedagogique"></a>

## P2 — Feuille de route pédagogique

La [décision P2.0](docs/DECISIONS.md#2026-11-08--p20--evolution-pedagogique)
complète la V2. L'audit pédagogique des 68 exercices est déclaré validé par la
demande du 8 novembre 2026 : appliquer ses orientations, sans refaire cet audit
ni rouvrir P1. Les contrats YAML, filtres, ordre et préférences sont définis dans
la [spécification](docs/SPEC.md), qui fait référence pour les détails.

Ordre de réalisation **P2.0 → P2.1 → P2.2 → P2.3 → P2.4 → P2.5 → P2.6**.
Chaque sous-phase fonctionnelle fait l'objet d'une mission et d'une validation
distinctes.

### P2.0 — Cadrage documentaire — terminée et validée

Dépendance : P1 validée, base `ef9b0a5`.

- [x] Définir le périmètre terminal/CLI, les modules manuels, les trois niveaux,
  le mélange et l'exception guidée ; conserver les décisions historiques.
- [x] Décrire les métadonnées additives, les préférences séparées et les garanties P1.
- [x] Ordonner les sous-phases et préciser leur acceptation.

Acceptation : documents cohérents, liens locaux valides, diff limité aux références
Markdown autorisées et `git diff --check` réussi. Aucun Go, YAML, dépendance,
README ou fichier de configuration créé/modifié. Après validation documentaire,
la finalisation du 8 novembre 2026 autorise commit, fast-forward et publication
de ce seul cadrage ; aucun développement P2.1 n'est engagé.

### P2.1 — Métadonnées pédagogiques rétrocompatibles — terminée et validée

Dépendance : P2.0. Ne pas encore activer les filtres sur le corpus non annoté.

**Statut du 8 novembre 2026 : terminée et validée par l'utilisateur sur
`feat/pedagogical-metadata`, base `91f13c6`.**
Les champs, défauts et contrôles ci-dessous sont implémentés, testés et approuvés.
La validation de P2.2 est décrite ci-dessous. Tests ciblés et complets sans cache, vet, formatage Go
et diff contrôlés ; détails et limites dans [PROJECT_STATE.md](PROJECT_STATE.md).
Le corpus P2.1 de 10 YAML/68 exercices reste conservé comme fixtures de référence
dans P2.2. Les clés et mécanismes P1 sont préservés et aucun
filtre n'est activé.

- [x] Ajouter `difficulty` et `tools` à l'exercice, `family` et `learning_order`
  au chapitre selon SPEC ; conserver les champs historiques et les deux moteurs.
- [x] Valider les valeurs, listes de modules et identifiants sans nouveau catalogue.

Acceptation : les fixtures YAML historiques sans difficulté se chargent comme
Beginner, sans réécriture ni changement d'identifiants ; l'ordre absent reste
prudemment guidé. Valeurs explicites invalides, types inconnus, doublons de clés
et incohérences de QCM sont diagnostiqués. Les tests couvrent les trois niveaux,
les outils multiples, l'ancien format et le corpus intégré inchangé. Aucun import
automatique des YAML utilisateur, aucune modification du JSON de progression v1.

### P2.2 — Premier corpus V2 jouable et annoté — terminée et validée

Dépendance : P2.1. Appliquer l'audit validé, sans nouvelle revue exhaustive.

**Recette humaine validée le 9 novembre 2026 dans Terminal.app.** Les huit
essais ont réussi, dont le parcours Unix, les QCM CLI, la capture et la relecture
de la progression après interruption. Le corpus P2.2 comptait 39 exercices
dans neuf chapitres. Les tests sur fixtures confirment la conservation des résultats
historiques JSON v1. La durée des mini-leçons reste à confirmer par l'usage.
[Corpus et identifiants](docs/CORPUS_P2.md) · [Détail des validations](PROJECT_STATE.md)

- [x] Fournir un premier lot court dans les trois familles, avec un chapitre
  textuel Beginner du socle Unix utilisable sans outil tiers ni configuration.
- [x] Retirer du corpus actif les dépendances aux alias/fonctions personnels,
  workflows dotfiles et questions sur les logiciels graphiques hors périmètre.
  Le cas `Marked 2` est résolu par ce retrait, sans changer le correcteur P1.3.
- [x] Déclarer famille et ordre du chapitre, difficulté de chaque exercice et
  tous les modules tiers requis ; rendre chaque consigne autonome.
- [x] Documenter pour chaque clé conservée, nouvelle ou retirée le maintien ou
  changement d'apprentissage. Réorganiser les familles sans renommer les clés
  historiques pertinentes ni transférer de faux acquis.
- [x] Lever le complément différé d'affichage des choix QCM en CLI texte avant
  de déclarer ces leçons jouables dans les deux interfaces.

Acceptation : chaque famille est jouable ; les chapitres visent cinq à dix minutes.
Consignes, solutions, variantes, explications et portabilité sont vérifiées dans
les références officielles utiles. Les scénarios fournissent leur contexte sans
état réel ni réponse préalable ; aucune commande saisie n'est exécutée.
Tous les exercices tiers sont annotés avant d'activer leur sélection. Premier
lancement et consultations laissent les fixtures historiques JSON/YAML/TOML
intactes ; les entraînements enrichissent le JSON sans perdre les résultats retirés.
Essais pédagogiques CLI texte, TUI et capture compatibles réalisés,
y compris choix QCM visibles et diagnostics des captures indisponibles.

### P2.3 — Sélection manuelle et préférences minimales — terminée et validée

Dépendance : P2.2, pour ne pas exposer des exercices tiers non annotés.
Implémentation sur `feat/cli-preferences` depuis `3ecdf9c`, validée le
9 novembre 2026 dans Terminal.app et publiée sur `dev` à `1e0c396`.
Voir les [commandes et le parcours TUI](PROJECT_STATE.md#p23--sélection-manuelle-et-préférences-minimales-terminée-et-validée).

- [x] Permettre d'activer séparément les modules tiers issus du corpus et de
  choisir le niveau par défaut ; conserver le socle Unix toujours accessible.
- [x] Ajouter le stockage facultatif de préférences décrit dans SPEC, distinct
  de la progression, avec des fonctions concrètes dans les packages existants.
- [x] Raccorder les choix CLI/TUI aux composants existants, sans refonte de
  navigation ; conserver `--config` et les commandes de scan hors de l'interface.

Acceptation : sans préférences, le socle Beginner démarre sans création de
préférences et sans installation tierce. Chaque module peut être activé/désactivé
sans scan ; un exercice multi-outils exige tous ses modules. Une modification
enregistrée est relue après relance ; un choix ponctuel n'est pas persisté. Absence, JSON invalide,
version inconnue, outil retiré et échec d'écriture suivent les diagnostics et
protections de SPEC. Aucun changement d'outils/niveau ne modifie la progression
v1 ou les anciens YAML/TOML ; `--progress` et `reset --yes` gardent leur périmètre.
Le prédicat d'éligibilité par module est disponible pour la préparation commune
de séance P2.4 ; aucun filtre n'est appliqué aux séances dans P2.3.

- [x] Recette humaine du 9 novembre 2026 : six tests Terminal.app réussis
  (défauts sans fichier, activation CLI, persistance, annulation et sauvegarde
  TUI, désactivation/navigation), sans anomalie signalée.

### P2.4 — Séances filtrées, guidées et mélangées — terminée

Implémentée sur `refactor/session-order` depuis `1e0c396`, puis intégrée et
publiée sur `origin/dev` à `f096eec`. Voir le [fonctionnement livré et les
limites](PROJECT_STATE.md#p24--séances-filtrées-guidées-et-mélangées).

- [x] Permettre de choisir Beginner, Intermediate ou Advanced au lancement de la
  séance, y compris depuis une fiche chapitre ; filtrer par niveau exact.
- [x] Former une liste éligible puis mélanger une seule fois par nouvelle séance
  ordinaire/révision ; garder l'ordre en mémoire jusqu'à la sortie.
- [x] Pour un chapitre guidé, proposer Apprendre en ordre éditorial et Réviser
  en ordre aléatoire, sans marqueur persistant de première séance.
- [x] Adapter les décomptes et accès Start training / Keyboard shortcuts aux
  exercices éligibles, sans refonte visuelle ; calculer les acquis actifs par
  intersection d'identifiants, sans purger l'historique.

- [x] Valider les huit tests manuels dans Terminal.app.

Acceptation : pour zéro, un ou plusieurs exercices, chaque liste est une
permutation exacte de l'ensemble éligible, sans omission ni doublon. Deux tirages
identiques sont permis ; les tests vérifient l'invariant, pas une différence
systématique. Aide, feedback, retour de capture, redimensionnement, erreur de
sauvegarde puis nouvelle tentative ne changent pas l'ordre ou la clé enregistrée.
Les filtres et préférences restent figés pendant la séance. Une sélection vide
explique la cause sans tentative ni écriture ; le socle reste consultable.
Apprendre conserve l'ordre filtré et Réviser remélange ; retry/révision des erreurs
ajoutent uniquement les réponses réellement soumises selon P1.2. Les tests et
essais couvrent CLI, TUI et capture, avec conservation des résultats v1 retirés,
compteurs cumulés et absence de faux acquis. Le corpus source ne change pas d'ordre.

<a id="p25--enrichissement-par-chapitre-et-par-niveau--en-cours"></a>

### P2.5 — Enrichissement par chapitre et par niveau — corpus publié

Les parcours P2.2 à P2.4 sont validés. Le [lot 1 Unix/Shell](docs/CORPUS_P25_LOT1.md)
ajoute 18 exercices dans trois chapitres et relit les 39 exercices existants.
Le premier lot est terminé et validé après la recette finale dans Ghostty
sur macOS le 10 novembre 2026 : T01 à T08 sont réussis, dont T07. Les 57
exercices sont acceptés. Le lot 1 est intégré et publié sur `dev` à `b809151`.
Le lot 2 ajoute 18 exercices, soit 75 au total. Il est terminé et validé
après la recette finale sous Ghostty sur macOS le 10 novembre 2026.
Il est intégré et publié sur `dev` à `4320650`.
[Rapport du lot](docs/CORPUS_P25_LOT2.md)

- [x] Vague 1 « Repères, fichiers et droits » publiée sur `dev` à
  `f97718a` : 46 ajouts dans `00` et `12`, 121 au total.
  [Rapport de vague](docs/CORPUS_P25_WAVE1.md).
- [x] Vague 2 « Flux, processus et environnement » publiée sur `dev` à
  `fd37fe4`. Les 48 ajouts dans `11` et `13` portent le corpus à 169 exercices.
  [Rapport de vague](docs/CORPUS_P25_WAVE2.md).
- [x] Vague 3 intégrée à `dev` à `a6af7b4`. Les 23 ajouts portent `01` à
  12 Beginner, 11 Intermediate et 8 Advanced. La base compte 192 exercices.
  [Rapport de vague](docs/CORPUS_P25_WAVE3.md)
- [ ] Valider la révision pédagogique de la vague 3.
- [x] Intégrer `14-recherche-texte-unix` à `dev` à `0178ab9`. Ses 48
  exercices portent le corpus publié à 240 exercices dans 13 chapitres.
  [Rapport](docs/CORPUS_P25_UNIX_TEXT.md)
- [ ] Faire la recette du chapitre 14 et mesurer la durée d'une séance
  Intermediate de 22 exercices.
- [x] Intégrer les 13 indispensables du lot sécurité des fichiers et
  processus à `dev` à `c9ad59c`. Le corpus publié compte 253 exercices.
  [Rapport du lot](docs/CORPUS_P25_UNIX_SAFETY_PROCESSES.md)
- [x] Intégrer les neuf indispensables de navigation et flux à `dev` à
  `d8b383a`. Le corpus publié compte 262 exercices.
  [Rapport du lot](docs/CORPUS_P25_UNIX_BASICS_FLOWS.md)
- [x] Implémenter et tester les 14 propositions utiles de l'audit,
  les parcours Git et outils modernes et le recentrage de `07` à `09`.
  Le corpus de 446 exercices dans 13 chapitres est publié sur `dev` à `ef5d6ba`.
  [Rapports par jalon](docs/CURRICULUM.md#enrichissement-par-lots)
- [x] Vérifier des parcours représentatifs lors de la recette P2.6.
  Les preuves par scénario figurent dans le [rapport](docs/P26_FINAL_ACCEPTANCE.md).
  Les ACL et `lsof` restent facultatifs.

Le minimum indicatif est de 30 exercices pour un chapitre général. Le volume
et la répartition des niveaux suivent les compétences à couvrir. Le référentiel
conserve la planification initiale des lots et le repère historique de 360
exercices. [Priorités P2.5](docs/CURRICULUM.md#enrichissement-par-lots)

Acceptation par lot : nouveaux identifiants pour nouveaux apprentissages,
métadonnées complètes, variantes explicites, explications et contexte vérifiés,
autonomie en ordre aléatoire et parcours guidé essayés. Décompte du corpus par
chapitre et par niveau, équilibre des formats et progression examinés.
Une lacune est documentée et reste ouverte si la seule solution est un doublon
ou une difficulté artificielle.
Aucune installation tierce nécessaire, aucune exécution pédagogique et aucune
extension de schéma de progression, moteur adaptatif ou répétition espacée.

### P2.6 — Recette d'ensemble validée sur macOS

Clôture intégrée et publiée sur `dev` à `91efab0` après la recette macOS.

- Lot 1 (sécurité et capture) publié dans `dev` à `fb29a22`.
- Lot 2 (lisibilité et navigation) publié dans `dev` à `0b8bddb`.
  Les commandes restent visibles pendant la lecture paginée, et la CLI
  propose un parcours textuel si la TUI est indisponible.
- Lot 3 (séances courtes et progression) publié dans `dev` à `1f53b29`.
  [Contrat des lots et des reprises](docs/SPEC.md#répondre-comprendre-et-poursuivre).
- [x] Lot 4 : contrôles automatisés et essais sous pseudo-terminal sur macOS,
  compilation croisée Linux/BSD et documentation. Une sortie involontaire
  en CLI textuelle a été reproduite. [Rapport et preuves](docs/P26_FINAL_ACCEPTANCE.md).
- [x] Exécuter H01 à H11 sous macOS avec Ghostty. Apprendre a duré 1 min 20 s
  (6/6) et Réviser 1 min 58 s (4/6).
  [Observations physiques](docs/P26_FINAL_ACCEPTANCE.md#checklist-physique-sur-mac).
- [x] Valider P2.6 sur macOS. Le mainteneur a confirmé les flèches H08,
  Ctrl+B/F et le séparateur CLI après correction sur
  `fix/p26-physical-acceptance`. Les réserves H05 et H09 sont consignées
  dans le [rapport de clôture](docs/P26_FINAL_ACCEPTANCE.md#critères-de-clôture).
- La validation native sur Linux et BSD reste à faire. La compilation
  croisée a réussi pendant le lot 4.

Améliorations non bloquantes issues de la recette P2.6 :

- [ ] Revoir la difficulté des exercices Beginner jugés difficiles pendant la
  recette.
- [ ] Examiner l'ergonomie des QCM à partir des observations de recette.

<a id="lancement-public-p3-p6"></a>

## Dépendances du lancement public

Les objectifs sont fixés par la [décision P3.0](docs/DECISIONS.md#p30-politique-linguistique-et-lancement),
à partir de la [roadmap du 10 novembre](docs/CLI-DRILL_ROADMAP_LANCEMENT_GITHUB.md).
Le tableau reprend les dépendances du lancement, y compris les étapes
de préparation déjà réalisées.

| Moment | Travaux et conditions |
| --- | --- |
| Préparation commune | Mettre en œuvre la licence MIT choisie et qualifier les cibles de distribution, auditer les références V1, inventorier les textes et concevoir la localisation. |
| Ordre des prochains lots | Intégrer et publier le lot accepté [P5.2.1](#p521-snapshots) sur `dev`, puis ouvrir P5.2.2. |
| Version candidate | Publier la prérelease obligatoire `v1.0.0-rc.1` à la convergence de P5.2 et P5.3. Qualifier les artefacts et canaux réels avant la stable. |
| Lancement | La release publique bilingue exige traductions et recettes validées, binaires et installateurs vérifiés, validation de [P5.1.1](#p511-shell-independence), README fidèle, Pages et Wiki EN/FR, licence et contribution. Les annonces suivent un essai complet de découverte, d’installation et de première séance. La [publication officielle P6.6](#p66-publication-officielle) et la communication requièrent une autorisation explicite. P7 est optionnel après la première release. |

Le choix entre bêta technique et sortie publique unique reste ouvert.
Une bêta apporte des retours plus tôt sur les plateformes et l'installation,
avec une diffusion et un suivi supplémentaires. Une sortie unique concentre
la préparation sur une version et reporte ces retours après sa publication.
Les critères de lancement restent les mêmes dans les deux cas.

<a id="p3--internationalisation-fren"></a>

## P3 — Internationalisation EN/FR

La [spécification](docs/SPEC.md#politique-linguistique-p3) fixe le contrat.
Anglais universel par défaut. Français et anglais sélectionnables dans la CLI
et la TUI, avec persistance du choix et conservation des réglages existants.
Même progression JSON v1 dans les deux langues.

### P3.1 — Architecture de localisation

- [x] Inventorier les chaînes CLI/TUI, y compris aides, erreurs précoces et
  capture, ainsi que les champs du corpus. Distinguer textes affichés,
  identifiants et fragments techniques. Voir l'
  [inventaire P3.1](docs/P31_I18N_ARCHITECTURE_AUDIT.md#3-inventaire-des-points-dentrée-et-des-chaînes).
- [x] Choisir le format des ressources et les interfaces d'accès aux
  traductions. Définir la couverture vérifiable et le traitement des réponses
  conceptuelles et des QCM. Préparer un petit lot représentatif.
- [x] Auditer le chargement, la validation et l'enregistrement des préférences.
  Comparer l'extension de `preferences.json` v1 et un passage justifié en v2.
  Décrire comment la nouvelle version lira les préférences valides et
  conservera les modules et la difficulté à la mise à niveau, selon la
  [décision du 13 novembre](docs/DECISIONS.md#p30-compatibilite-des-preferences-en-pre-release).
  Définir l'accès au choix de langue en CLI/TUI.

Les choix implémentés sur `dev` à `579f0e4` sont le catalogue Go typé, les
blocs YAML `text.en`/`text.fr`, les IDs QCM et les préférences JSON v1 avec
`language` facultatif. La CLI propose `prefs --language en|fr` ; la TUI
applique la langue après sauvegarde réussie avec `s`.

La conception est prête pour P3.2 et P3.3 lorsque ses choix et compromis
sont documentés et que la matrice sur fixtures synthétiques couvre l'absence
de fichier ou de champ, `en`, `fr`, les valeurs invalides, la sauvegarde
explicite et la mise à niveau. Elle vérifie la préservation des réglages
valides et l'absence d'écriture au lancement et à la consultation.

### P3.2 — CLI et TUI

- [x] Localiser les menus, aides, navigation, réglages, feedback et diagnostics
  des deux interfaces et des deux moteurs. Rendre visible le choix de langue
  et permettre son enregistrement sans modifier les modules ni le niveau.
- [x] Vérifier le démarrage en anglais quelles que soient les variables
  régionales, la sélection explicite, l'annulation, les erreurs de lecture
  ou d'écriture et la relance dans la langue enregistrée.

L'implémentation et les contrôles automatisés sont intégrés à `579f0e4`.
La recette physique partielle et les limites sont consignées dans le
[rapport Ghostty](docs/P3_LOT4_RENDERING_FIX.md). Ces cases ne clôturent pas
la validation bilingue globale P3.4.

La recette vérifie que les deux interfaces répondent dans la langue choisie.
Les consultations et la lecture d'une préférence ancienne restent en lecture
seule. Une langue invalide produit un diagnostic sans réparation.

### P3.3 — Corpus pédagogique

- [x] Corpus implémenté le 5 décembre, intégré et poussé sur `dev` le
  7 décembre 2026 à `579f0e4`. Les 13 chapitres et 446 exercices
  actifs ont leurs titres, descriptions, consignes et explications en anglais
  et en français. Le pilote `00-premiers-pas` précède les lots navigation
  et outils CLI (01–06), lecture et édition (07–10), et Unix (11–14).
  Les 99 QCM ont 303 libellés par langue, dont 57 libellés techniques communs.
  Les trois réponses libres naturelles sont localisées. Les 344 autres
  réponses libres, commandes et raccourcis gardent leurs formes communes.
  Le [contrat YAML](docs/ARCHITECTURE.md#corpus-bilingue-p33) décrit le chargement.
- [x] Audit éditorial statique EN/FR communiqué pour les 446 exercices,
  dont 99 QCM et trois réponses naturelles. Les écarts P2/P3 ont donné lieu
  au lot correctif décrit ci-dessous ; l'audit ne vaut pas validation globale.
- [x] Corrections implémentées localement dans 26 exercices, dix YAML et
  deux fichiers de tests sur `content/p33-editorial-fixes`. Les validations
  annoncées et les invariants vérifiés sont consignés dans le
  [rapport du lot](docs/P33_EDITORIAL_FIXES.md).
- [x] Revoir le diff correctif ciblé. Revue du 7 décembre terminée, avec
  deux constats majeurs, un mineur et aucun bloquant.
- [x] Corriger les quatre consignes EN/FR concernées dans Atuin, Micro et
  ripgrep en conservant les réponses admises.
- [x] Exécuter les validations automatisées finales du lot local. Suites Go
  et race, vet, build, formatage, invariants et capture/rendu PTY réussis.
- [x] Correctif accepté, commité à `07edd91`, intégré par fast-forward et
  publié par le mainteneur. Base de validation `dev` à `dc97f1b`.
- [x] Le mainteneur a accepté le corpus bilingue P3.3 le 7 décembre,
  avec les limites documentées.

La revue humaine valide les formulations de chaque lot. Chaque clé identifie
le même apprentissage, avec la même bonne réponse conceptuelle et le même
niveau. Les commandes gardent leur syntaxe et les séquences capturées leur
signification.

Les essais Ghostty communiqués le 5 décembre 2026 confirment un échantillon
EN/FR de `00-premiers-pas`, ses feedbacks, la conservation de l'acquis entre
langues et le défilement après redimensionnement. La campagne manuelle a été
arrêtée à la demande du mainteneur avant les QCM et les trois réponses
naturelles. La couverture physique partielle reste consignée comme preuve
historique de cette campagne.
Voir le [bilan partiel](docs/P3_LOT4_RENDERING_FIX.md#recette-physique-partielle-du-corpus-p33).

### P3.4 — Validation bilingue

- [x] Couverture automatisée obtenue pour le chargement du corpus EN/FR,
  la complétude structurelle, les identités QCM et les variantes ciblées.
- [x] Couverture automatisée obtenue pour la conservation du JSON v1
  synthétique pendant les changements de langue et la reconnaissance en
  français d’un exercice acquis en anglais, sans nouvelle tentative.
  Les tests couvrent aussi des parcours CLI/TUI, la capture et le rendu
  dans quatre variantes PTY.
- [x] Vérifier les ressources d’interface et les fragments techniques et
  définir les contrôles bloquants de la version candidate.
- [x] Compléter la matrice automatisée EN/FR sur Réviser de bout en bout,
  les QCM, les trois réponses naturelles et les diagnostics ciblés.
  Consolider les preuves d’équivalence et exécuter les suites Go et PTY.
- [x] Le mainteneur a accepté le lot P3.4 et ses limites le 7 décembre.
- [x] Le mainteneur a commité, intégré par fast-forward et publié P3.4 à
  `93e5760`. Cette intégration clôture P3 selon la
  [décision du 7 décembre](docs/DECISIONS.md#cloture-p3).

La [validation automatisée P3.4](docs/P34_BILINGUAL_VALIDATION.md) est
terminée. La campagne Ghostty historique fournit les preuves physiques
partielles consignées en P3.3. La couverture par les tests d’intégration
et PTY suffit pour ce lot selon la [politique de validation](AGENTS.md#politique-de-validation).
Le passage à l'anglais par défaut et la commande effectivement livrée pour
choisir le français figurent dans les notes de version P5.

## P4 — Nettoyage des références V1

- **P4.1 — Préparation historique à la traduction.** L’inventaire des
  textes visibles et leur harmonisation figuraient dans le cadrage avant
  P3.3. Le titre « Git essentiel » et la clé
  interne `10-workflows-dotfiles` illustrent le rôle distinct de ces champs.
- [x] **P4.1 — Inventaire, nettoyage et validations.** Descriptif bilingue
  de Git essentiel, diagnostic d’activation des modules, suivi P3/P4 et
  contrôles des aides, du corpus et de la compatibilité.
  [Rapport P4.1](docs/P41_LEGACY_REFERENCES.md).
- [x] **P4.1 — Acceptation, intégration et publication.** Lot accepté
  par le mainteneur, intégré par fast-forward et publié sur `dev` à `d366138`.
- [x] **P4.2 — Revue documentaire de la version candidate.** Aides EN/FR,
  commandes, exemples, parcours, chiffres et limites vérifiés. README et
  documentation active harmonisés. La sélection par famille dans la TUI
  reste un écart mineur documenté, sans incidence sur l’ordre des lots.
  Le mainteneur a accepté la revue et ses résultats.
  [Rapport P4.2](docs/P42_RELEASE_CONSISTENCY.md).
- [x] **P4.2 — Intégration et publication.** Avance rapide et publication
  de `dev` à `af762ba` par le mainteneur.

<a id="correctif-prioritaire-de-reset"></a>

### S1 — Sécurisation de reset

- [x] **Correctif et validation locale.** Sur `fix/progress-reset-safety`,
  la reconnaissance du JSON v1 précède toute suppression. Les tests sur
  données synthétiques couvrent les cibles étrangères, les répertoires,
  les liens terminaux, les fichiers à plusieurs liens et les préférences.
  Confirmation et refus EN/FR vérifiés. La dernière vérification d’identité
  réduit la fenêtre avant suppression. Le modèle reste celui d’un seul
  écrivain. [Preuves et limites](docs/PROGRESS_RESET_SAFETY.md).
- [x] **Audit indépendant et acceptation.** Accepté avec RST-01 et RST-02 dans
  le modèle local à un seul écrivain. [Bilan](docs/SECURITY_AUDIT.md).
- [x] **Intégration et publication.** Le mainteneur a intégré S1 par
  fast-forward et publié `dev` à `317d1db`.

### Remédiation de sécurité

- [x] **S2 — Implémentation et validation locales du stockage**
  (`fix/storage-write-safety`). Reconnaissance v1 avant mutation, lectures
  bornées, contrôles d’identité et publication atomique. APP-01, le volet
  stockage d’APP-03 et RST-01 sont traités. APP-04 et RST-02 sont réduits
  dans le modèle à un écrivain. Les résultats, alertes et limites par
  plateforme figurent dans le [rapport S2](docs/STORAGE_WRITE_SAFETY.md).
- [x] **S2 — Acceptation.** Le mainteneur accepte le lot et l’architecture
  `internal/storage`, les risques résiduels APP-04 et RST-02 et l’absence
  du RED expérimental de bout en bout pour APP-01. S2-ACL-01, S2-TUI-01 et
  S2-TUI-02 sont corrigés. La validation native NetBSD et S2-PORT-01
  relèvent de P5. [Décision](docs/DECISIONS.md#2026-12-10--acceptation-définitive-de-s2).
- [x] **S2 — Intégration et publication.** Le mainteneur a publié `dev` à
  `c4f0135` et supprimé la branche de travail S2.
- [x] **S3 — Correctif et validation locale** (`fix/clipboard-safety`).
  APP-02 corrigé par le collage natif encadré et la suppression des accès
  applicatifs au presse-papiers. La TUI borne l’insertion et la capture
  rejette les collages encadrés. [Preuves et limites](docs/CLIPBOARD_SAFETY.md).
- [x] **S3 — Acceptation.** Preuves RED → GREEN, collage natif sous PTY et
  dépendance transitive `atotto/clipboard` acceptés. Recette physique
  Ghostty facultative, non réalisée.
- [x] **S3 — Intégration dans `dev` à `e03e9e2`.** La référence locale
  `origin/dev` pointe sur le même commit.
- [x] **S4 — Correctif et validation locale** (`fix/input-diagnostics-safety`).
  APP-03 pour les entrées restantes et APP-05 pour les diagnostics.
  [Preuves et limites](docs/INPUT_DIAGNOSTICS_SAFETY.md).
- [x] **S4 — Acceptation.** APP-03 est corrigé dans le périmètre retenu et
  APP-05 sur les parcours examinés. Les validations automatisées et les
  limites résiduelles du collage terminal sont acceptées. La validation
  native est limitée à macOS ARM64. [Décision](docs/DECISIONS.md#acceptation-s4).
- [x] **S4 — Intégration et publication dans `dev` à `dc8a9c7`.**
  Les lots S1 à S4 sont clos.

### P4.3 — Renommage et identité Clisati

Après intégration de S4, préparer le changement d’identité du logiciel
avant P5. Conserver les dossiers locaux et les worktrees, la configuration
de développement, l’historique Git, les identifiants pédagogiques et les
références historiques. Le chantier ShellReflex reste hors périmètre.

- [x] **P4.3.1 — Cadrage et correction d’APP-06.** Recherche
  préliminaire sur Clisati, inventaire, stratégie de transition et
  correctif XDG validé sur macOS ARM64.
  [Résultats et réserves](docs/CLISATI_TRANSITION.md).
- [x] **P4.3.1 — Acceptation, intégration et publication.** Le mainteneur
  a intégré et publié `dev` à `d2e9ca74d5bfe2f951a0038a77bd9e9140d48918`.
  La régularisation documentaire est terminée et Go 1.23.0 a été vérifié sur cette base.
- [ ] Avant diffusion, approfondir les antériorités du nom dans les territoires
  et classes pertinents.
- [x] **P4.3.2 — Renommage technique et validation locale.** Le module
  `github.com/benabot/clisati`, le point d’entrée `cmd/clisati/`, la CLI/TUI
  EN/FR, les complétions et les scripts PTY utilisent l’identité Clisati.
  La [sélection du répertoire compatible](docs/CLISATI_TRANSITION.md#compatibilite-p432)
  passe les tests sur JSON v1 historique. Go 1.23.0 vérifié avant et après.
  [Validations P4.3.2 et limites](docs/CLISATI_TRANSITION.md#validation-p432).
- [x] **P4.3.2 — Acceptation par le mainteneur le 11 décembre 2026.**
  [Décision](docs/DECISIONS.md#acceptation-p432).
- [x] **P4.3.2 — Intégration dans `dev` par le mainteneur.** `a445967`
  figure dans `dev` et la référence locale `origin/dev`.
- [x] **P4.3.3 — Mise en œuvre de l’identité visuelle validée.** Bannière
  Slant Spectrum, format compact, bannières README et ressources graphiques.
  [Charte et recette physique](docs/BRAND.md).
- [x] **P4.3.3 — Recette physique initiale.** Le mainteneur confirme le dessin,
  la signature, le respect du fond et `NO_COLOR` sur fond clair et sombre.
- [x] **P4.3.3 — Correction du contraste sur fond blanc.** Variante True Color
  claire, styles du menu d’accueil et recette avec dossiers `bin/` et `data/`.
- [x] **P4.3.3 — Recette physique finale et acceptation technique et visuelle le 11 décembre 2026.**
  Terminal macOS sur fond blanc, Ghostty sur fonds colorés et iTerm sur fond noir.
  [Résultats et réserve acceptée](docs/DECISIONS.md#acceptation-p433).
- [x] **P4.3.3 — Intégration et publication dans `dev` à `2cfec30`.**
  Le mainteneur a supprimé la branche de travail après intégration.
- [x] **P4.3.3 — Bannière claire du README sur GitHub.** Rendu validé par le
  mainteneur.
- [ ] **P4.3.3 — Bannière sombre du README sur GitHub.** Balisage et SVG
  contrôlés en P4.3.4. Validation visuelle humaine à confirmer.
- [x] **P4.3.4 — Harmonisation documentaire réalisée localement.** Les
  références actives reflètent Clisati. Les décisions, rapports et usages
  historiques de CLI-Drill sont préservés.
  [État et contrôles](PROJECT_STATE.md#p434--harmonisation-documentaire-intégrée-et-publiée).
- [x] **P4.3.4 — Acceptation locale par le mainteneur le 11 décembre 2026.**
  Le complément sur la politique de release est accepté. P5.0 et P6.6
  sont inscrites dans la feuille de route. Le lien historique cassé
  dans le rapport P3.1, l’absence de sélection par famille dans la TUI
  et la validation visuelle de la bannière sombre sur GitHub restent
  non bloquants. [Décision](docs/DECISIONS.md#acceptation-p434).
- [x] **P4.3.4 — Intégration et publication dans `dev` à `d32f68b`.**
- [x] **P4.3.5 — Validation locale de l’ensemble de la transition.** Suites Go
  aux deux versions, CLI et TUI EN/FR, capture et rendu PTY, invariants
  du corpus et compatibilité des données JSON v1 vérifiés sur macOS ARM64.
  [Validations et limites](docs/CLISATI_TRANSITION.md#validation-p435).
- [x] **P4.3.5 — Acceptation locale par le mainteneur le 11 décembre 2026.**
  L’ensemble des résultats, réserves et limites de validation est accepté.
  [Décision](docs/DECISIONS.md#acceptation-p435).
- [x] **P4.3.5 — Intégration et publication sur `dev` à `7a95d2a`.**
  La suppression de la branche de travail par le mainteneur et la
  [clôture de P4](docs/DECISIONS.md#cloture-p4) sont consignées.
- [x] **P4.3.6 — GitHub.** Le mainteneur a renommé le dépôt en
  [`benabot/clisati`](https://github.com/benabot/clisati), configuré le
  remote SSH `git@github.com:benabot/clisati.git` et vérifié le fetch.
  La vérification des bannières sur GitHub reste suivie en P4.3.3.

## P5 — Distribution multiplateforme

P5 prépare la distribution de Clisati après la clôture de P4.

- [x] **[P5.0 — Politique Git et versionnement des releases](#p50-politique-git-versionnement).**
  Acceptée, intégrée et publiée sur `dev` à `4ba82ab` le 11 décembre 2026.
  Le mainteneur a activé et vérifié via l’API GitHub les trois rulesets.
- [x] <a id="p51-licence-et-cibles"></a> **P5.1 — Licence MIT et qualification des plateformes.**
  Acceptée le 11 décembre 2026. Licence MIT et notices
  ajoutées, Go 1.26.0 déclaré, stockage évalué et conservé. Go 1.26.12 et
  1.27.5 passent la campagne native et PTY sur macOS ARM64 et compilent les
  quatre cibles envisagées. Intégrée et publiée sur `dev` à `e6334c4`,
  avec le complément de provenance graphique à `13a1019`.
  S2-PORT-01 reste ouvert. Les qualifications natives
  macOS AMD64 et Linux ARM64/AMD64 seront mutualisées en P5.2/P5.3
  avant leur annonce comme cibles officiellement prises en charge.
  [Matrice et réserves](docs/COMPATIBILITY.md) ·
  [Notices tierces](THIRD_PARTY_NOTICES.md).
- [x] **[P5.1.1 — Shell Independence & Runtime Dependencies Audit](#p511-shell-independence).**
  Inventaire et qualification locale macOS ARM64 acceptés, intégrés et
  publiés sur `dev` à `cae098d`. La qualification définitive
  de l’autonomie des artefacts est obligatoire avant `v1.0.0-rc.1`.
- [ ] **P5.2 — Chaîne de release.** La convergence de P5.2 et P5.3
  donne lieu à la [prérelease obligatoire](#p51-premiere-candidate).
  La publication stable suit le déroulement de P6.6.
  - [ ] <a id="p521-snapshots"></a> **P5.2.1 — GoReleaser et snapshots.**
    Configuration OSS 2.20.6 et Go 1.27.5 éprouvées localement depuis
    `cae098d`. Quatre archives et checksums vérifiés. Parcours du binaire
    macOS ARM64 extrait réussi sous confinement. Acceptée localement sans
    réserve bloquante. Intégration et publication sur `dev` en attente. [Procédure et preuves](docs/RELEASE.md).
  - [ ] **P5.2.2 — GitHub Actions, CI multiplateforme et contrôles de publication.**
    Commencer par le correctif minimal `clisati --version` et l’accès au
    SHA de compilation, avec des valeurs explicites pour les builds
    locaux, snapshots, préreleases et stables.
    [Comportement prévu](docs/DECISIONS.md#acceptation-p521).
    Tester les branches Go 1.26 et 1.27 avec leurs correctifs maintenus.
    Épingler les actions à leurs SHA complets, épingler les scanners,
    analyser les dépendances, limiter les permissions et isoler les
    accès de publication. Préparer `SECURITY.md` et les attestations
    de provenance lorsque pertinentes. Vérifier les checks CI requis
    et leur compatibilité avec les pushes fast-forward directs.
    Exécuter nativement les quatre cibles, valider leurs planchers,
    la [recette d’autonomie](docs/COMPATIBILITY.md#p511-execution),
    les prérequis TTY et stockage, Fish, SSH et le hors-ligne. Vérifier
    les licences et notices des artefacts réels et les archives de
    sources GitHub. Contrôler le SemVer, la catégorie de tag, son SHA
    résolu et l’autorisation exacte portant sur le tag et le SHA.
    Pour une stable, vérifier le commit autorisé sur `main`. Éprouver
    le refus des tags invalides, SHA divergents, autorisations absentes
    et pushes de branche. Documenter contrôles statiques, permissions
    et accès au tap, artefacts, checksums, notes et critères bloquants.
  - [ ] **P5.2.3 — Signature Apple, notarisation et PKG universel.**
    Vérifier les identités Developer ID Application et Developer ID
    Installer. Signer les binaires ARM64/AMD64 avec Hardened Runtime
    lorsque applicable. Produire et signer le `.pkg` universel avec
    `LICENSE` et `THIRD_PARTY_NOTICES.md`, notariser avec `notarytool`,
    joindre le ticket avec `stapler` et vérifier signatures et Gatekeeper.
    Intégrer le processus à GitHub Actions et GoReleaser. Conserver les
    certificats privés, clés et identifiants de notarisation hors de Git.
- [ ] **P5.3 — Installation.** Préparer le tap Homebrew et choisir formule
  ou Cask en vérifiant l'outillage retenu. Vérifier le chemin du module,
  le versionnement et l'installation distante avec `go install` avant
  de l'annoncer. Tester sur les cibles annoncées l'installation, la
  vérification d'intégrité, l'aide, la TUI et le premier entraînement
  hors ligne, ainsi que la mise à jour et la désinstallation. Valider le
  parcours `.pkg` sur macOS en vérifiant la préservation des données
  utilisateur pour ces trois opérations. Préparer un canal Homebrew de
  test distinct si nécessaire pour qualifier la candidate.
- [ ] **P5.4 — Paquets Debian, complément.** Définir la matrice `.deb`,
  produire et tester les paquets de release installés depuis un fichier
  local. La distribution par un dépôt APT reste différée.

Le premier lancement exige une licence disponible, des artefacts et
checksums vérifiés, des notes cohérentes et une installation native
reproductible pour chaque cible annoncée. Les instructions décrivent
les canaux éprouvés.
La release publique bilingue dépend de P3.4 et de la convergence P4 à P6.

<a id="p51-banniere-webp"></a>

### Ancienne bannière WebP

Vérifier la provenance et les droits de `docs/assets/cli-drill-hero.webp`.
P5.2.1 l’exclut des archives binaires et des exports Git via `export-ignore`.
En P5.2.2 ou lors de la candidate, contrôler les deux archives de sources
effectivement fournies par GitHub avant diffusion. Si les droits ne
peuvent pas être établis, traiter sa
présence dans le dépôt public avant diffusion, sans réécriture de
l’historique. Prévoir un retrait de l’arbre courant par commit ordinaire
et évaluer séparément l’accès aux révisions antérieures qui le contiennent.
[Inventaire des ressources](THIRD_PARTY_NOTICES.md#corpus-et-ressources-graphiques).

<a id="p51-premiere-candidate"></a>

### Première candidate obligatoire

À la convergence de P5.2 et P5.3, identifier le SHA de la candidate sur
`dev` ou sur une branche de stabilisation issue de `dev`. Après
[qualification définitive de l’autonomie](docs/COMPATIBILITY.md#verdict-local-et-suite-pour-les-artefacts)
des artefacts candidats et autorisation du mainteneur pour ce tag et ce SHA, publier
`v1.0.0-rc.1` avec le statut **Pre-release** sur GitHub. Si un canal
Homebrew est nécessaire pour la recette, employer un canal de test distinct.
Le tap stable est réservé à la stable.

Qualifier les binaires, archives, checksums, installateurs et canaux
effectivement publiés sur chaque cible annoncée. Consigner le SHA, les
preuves natives et les résultats d’installation, de mise à jour et de
désinstallation. Le passage de `dev` vers `main` et la publication de
`v1.0.0` interviennent en [P6.6](#p66-publication-officielle), après
validation de la candidate et autorisation explicite.
[Décision](docs/DECISIONS.md#cycle-v1).

<a id="p50-politique-git-versionnement"></a>

### P5.0 — Préparation des releases et protections actives

- **Snapshot.** Produire des artefacts de test depuis `dev` ou un commit
  candidat, en les identifiant par leur SHA. Les conserver dans le canal
  de test, sans publication stable.
- **Release candidate.** Identifier et tester le commit candidat.
  Suivre le [cycle de la première candidate](#p51-premiere-candidate)
  pour `v1.0.0-rc.1`.
- **Release stable.** Suivre [P6.6](#p66-publication-officielle) après
  validation du candidat et autorisation explicite. Seul un tag stable
  SemVer validé sur le commit autorisé de `main` peut déclencher cette
  publication. Un push de branche peut lancer des contrôles ou un
  snapshot et ne déclenche aucune release publique.

Les trois rulesets actifs sont consultables dans **Settings → Rules →
Rulesets**. L’exception du rôle `Repository admin` concerne uniquement
la création des tags `v*`. En P5.2, confirmer les droits distincts de
publication sur GitHub et d’écriture dans le tap, puis vérifier le
SemVer et l’autorisation de publication indépendamment du motif `v*`.
[Configuration vérifiée par le mainteneur](docs/DECISIONS.md#acceptation-p50).

<a id="p511-shell-independence"></a>

### P5.1.1 — Shell Independence & Runtime Dependencies Audit

Qualification locale acceptée le 11 décembre 2026 sur
`audit/shell-compatibility` depuis `13a1019`. Aucun écart bloquant sur le
binaire macOS ARM64. Le mainteneur a intégré et publié le lot sur `dev`
à `cae098d`.
Le binaire macOS ARM64 a réussi avec des environnements vierges et le
réseau effectivement bloqué. Les contrôles restants portent sur les
artefacts destinés à la distribution en P5.2/P5.3.
[Résultats et suites](docs/COMPATIBILITY.md#p511-execution) ·
[Décision](docs/DECISIONS.md#decision-p511-shell-independence).

**Critères d’acceptation**

- [ ] **Dépendances et autonomie.** Pour chaque artefact candidat, inventorier
  les dépendances obligatoires et facultatives. Distinguer les dépendances
  d’exécution, de compilation, de développement et de tests, les
  fonctionnalités facultatives et les outils uniquement enseignés. Examiner
  les usages directs et transitifs de `os/exec`, notamment `exec.Command` et
  `exec.LookPath`, les modules Go directs et transitifs, les liens dynamiques,
  CGO, les exécutables externes, les variables d’environnement et la
  détection ou lecture de configurations shell. Valider le lancement et un
  premier entraînement avec le binaire candidat, réseau indisponible,
  sans Homebrew ni outils CLI tiers installés.
- [ ] **Contextes de lancement.** Exécuter le candidat depuis Bash 3.2 natif
  de macOS, Bash 5.x, Zsh, Fish, POSIX `sh` et Dash, ainsi qu’en lancement
  direct, avec `SHELL` absente ou incohérente. Utiliser des environnements
  vierges sans dotfiles, profils, plugins ni réglages Readline personnels.
  Vérifier que le fonctionnement de base reste disponible sans Oh My Zsh,
  Oh My Bash, Prezto, Zinit, Zim, Antidote, Fisher, Starship, Pure,
  Powerlevel10k, Spaceship et Nerd Fonts.
- [ ] **Terminaux et solutions de repli.** Prioriser Terminal.app et Ghostty.
  Couvrir iTerm2, Kitty, Alacritty, GNOME Terminal, Konsole et Warp selon
  disponibilité, ainsi que tmux et les sessions SSH. Vérifier la présence
  et l’absence de TTY en entrée et en sortie, `TERM`, `COLORTERM`,
  `NO_COLOR`, UTF-8 et ANSI, les thèmes clairs et sombres, les polices
  standards, Alt, Meta et Option, le redimensionnement, le collage,
  les interruptions et la restauration du terminal. Valider l’accès
  au mode textuel lorsque la TUI est indisponible.
- [x] **Compatibilité pédagogique locale.** Les tests et la revue ciblée
  ont vérifié le socle POSIX, les contextes Bash/Readline et Zsh/ZLE,
  les modes Emacs et vi, les raccourcis des émulateurs et les
  particularités macOS/BSD et GNU/Linux. Le corpus courant ne comporte
  aucun contexte Fish explicite. Les tests ont
  confirmé l’absence d’exécution des réponses et distingué la capture
  des comportements enseignés. [Règles éditoriales](docs/SPEC.md#règles-éditoriales-communes).
- [ ] **Plateformes et preuves.** Qualifier nativement macOS et Linux sur
  ARM64 et AMD64 avec les artefacts candidats. Consigner les essais BSD
  comme expérimentaux et Windows comme hors du périmètre initial.
  Identifier, pour chaque scénario, la plateforme, l’architecture, les
  versions utiles, l’artefact, le résultat et les limites. Distinguer
  tests unitaires, PTY, exécutions natives, recettes physiques et
  compilations croisées. Rendre visibles les combinaisons non essayées.
  Réutiliser les preuves locales de P5.1 et P5.1.1. Mutualiser les recettes
  natives en P5.2 et les parcours d’installation en P5.3.
- [ ] **Livrables et clôture.** Produire un inventaire des dépendances
  obligatoires et facultatives, une matrice de compatibilité réelle et un
  rapport des validations et limites. Publier la synthèse dans
  `docs/COMPATIBILITY.md`, reporter les prérequis établis dans les sections
  **Requirements** et **Prérequis** des README EN/FR, et détailler les
  environnements et le dépannage dans le futur Wiki. Lever les écarts
  bloquants avant diffusion et limiter les engagements publics aux
  résultats établis sur la version distribuée.

Privilégier les vérifications automatisées et les corrections proportionnées.
Toute installation de logiciel ou modification des dotfiles, du shell par
défaut ou des préférences personnelles du mainteneur requiert son
autorisation.

### Validation de sécurité avant lancement

Les réserves de portabilité, les validations natives complémentaires
et la sécurité de distribution restent planifiées en P5.

- [ ] Après remédiation et renommage, réaliser l’unique audit différentiel
  final avant publication. Vérifier la fermeture des constats bloquants, consigner les
  risques résiduels explicitement acceptés et vérifier les artefacts
  effectivement distribués. Élargir la revue uniquement si le diff ou
  un nouveau risque le justifie. [Critères](docs/SECURITY_AUDIT.md#conditions-de-diffusion).

## P6 — README, Wiki et lancement GitHub

Le dépôt GitHub principal accueille le code, le README bilingue et les
contributions. Intégrer l’identité Clisati dans les README, le Wiki,
GitHub Pages et les démonstrations CleanShot X. GitHub Releases distribue
les installateurs et binaires validés en P5. Utiliser les adresses GitHub,
sans achat ni réservation de nom de domaine.
[Répartition des canaux](docs/DECISIONS.md#presence-publique-clisati).

- [ ] **P6.1 — README.** Préparer `README.md` en anglais et `README.fr.md`
  en français, avec navigation explicite entre les langues en tête.
  Compacter l’en-tête et éviter le doublon visuel du nom entre le titre
  et la bannière tout en gardant un titre principal accessible. Conserver
  les bannières et la palette Clisati. Déplacer les liens de recette
  interne hors de la présentation principale. Reprendre le badge MIT lié
  à `LICENSE` et la section Licence ou License avec les notices dans chacun
  des deux README. Intégrer les démonstrations réelles de P6.2. Associer le slogan
  **Make your terminal second nature.** au
  positionnement **Learn the terminal by doing.** Prendre Gum, zoxide et bat
  comme références de démonstration, de concision et de structure, avec
  les éléments graphiques du projet. Présenter les fonctionnalités vérifiées,
  l'installation validée, une première séance, les trois familles pédagogiques,
  le fonctionnement hors ligne et la capture réelle. Actualiser les exemples
  issus du checkout, les libellés des menus et les liens de validation selon
  la version distribuée. Ajouter les sections **Requirements** et
  **Prérequis** à partir de la qualification [P5.1.1](#p511-shell-independence).
  Renvoyer vers le Wiki,
  les releases, la licence et la contribution pour les détails.
- [ ] **P6.2 — Démonstrations CleanShot X.** Préparer trois parcours sur la
  version candidate avec des données de démo. Capturer une séance générale
  pour le GIF principal du README, puis la capture réelle d'un raccourci et
  un entraînement avec réponse, explication et progression pour le Wiki.
  Montrer la fenêtre du terminal et les touches utiles. Viser 900 à
  1 100 px de large, 12 à 15 images/s et 8 à 20 s, avec un GIF principal
  sous les 5 Mo environ. Vérifier contraste, lisibilité et chargement sur
  GitHub desktop et mobile.
- [ ] **P6.3 — Wiki EN/FR.** Commencer par quelques pages utiles avec
  navigation entre langues. Couvrir installation, premiers pas, parcours,
  modes Apprendre et Réviser, types d'exercices, raccourcis, commandes CLI,
  préférences et langue, progression et statistiques, dépannage, FAQ et
  contribution. Détailler la compatibilité observée et les limites de
  [P5.1.1](#p511-shell-independence). Lier les spécifications internes depuis le guide. À chaque
  release, relire les deux langues et les README sur le candidat, épingler
  les médias au tag ou commit correspondant, publier les mises à jour dans
  le dépôt Wiki distinct et vérifier les liens sur GitHub.
- [ ] **P6.4 — Présentation et retours.** Préparer About, Topics, Social
  Preview, badges vérifiables, licence et contribution. Utiliser GitHub
  Issues pour les anomalies et GitHub Discussions pour les échanges
  communautaires. Préparer une présentation pour les communautés
  pertinentes. Après autorisation et lancement, suivre téléchargements,
  trafic GitHub et retours volontaires sur l’installation, les séances
  terminées et le retour à l’usage. Les étoiles restent un indicateur
  secondaire de visibilité. Le produit reste sans télémétrie.
- [ ] **P6.5 — GitHub Pages.** Préparer le site officiel principal de
  Clisati, complet, bilingue, accessible et écoconçu. Intégrer l’identité
  visuelle, la présentation détaillée du logiciel et de ses fonctionnalités,
  les démonstrations, les chapitres et la philosophie pédagogiques,
  l’installation multiplateforme et la feuille de route. Lier le Wiki
  de référence, les Releases et les contributions. Vérifier la navigation
  EN/FR et les liens sur la version distribuée.

<a id="p66-publication-officielle"></a>

### P6.6 — Publication officielle

1. Vérifier les résultats de la [candidate obligatoire](#p51-premiere-candidate)
   et la qualification de ses artefacts, installateurs et canaux.
   Obtenir l’autorisation explicite du mainteneur pour `v1.0.0`
   et le commit destiné à la distribution.
2. Le mainteneur intègre `dev` dans `main` et publie `main`.
3. Vérifier que le SHA exact de publication correspond à l’autorisation,
   au candidat validé et au commit publié sur `main`. Si le SHA a changé,
   revalider ce commit et obtenir l’autorisation correspondante.
4. Le mainteneur crée et publie le tag stable SemVer sur ce commit.
5. Le tag déclenche GitHub Actions et GoReleaser. Les contrôles P5.2
   doivent réussir avant la publication.
6. Publier sur GitHub Releases les artefacts, checksums SHA-256 et notes
   de version.
7. Actualiser le tap Homebrew stable une fois les artefacts disponibles.
8. Vérifier l’intégrité et l’installation depuis les canaux publiés.
9. Consigner le tag, le SHA, la date, les canaux et les résultats.

**Reprise.** Conserver le tag publié. En cas d’échec transitoire, reprendre
la chaîne sur le même tag et SHA après vérification de l’état de GitHub
Releases et du tap. Terminer l’étape manquante si les artefacts attendus
sont identiques. Si le code ou le contenu déjà publié doit changer,
consigner l’incident et publier, après validation, une nouvelle version
corrective ou une candidate suivante (par exemple `-rc.2`). Signaler
dans les notes une version déjà distribuée qui doit être remplacée.

La recette P6 suit le parcours d'un nouveau lecteur dans chaque langue.
Il doit pouvoir comprendre rapidement le produit, l'installer puis
l'essayer. Les README restent concis, les captures montrent le programme
réel, les commandes et liens sont vérifiés, et Pages et le Wiki correspondent
à la release.

### Compléments de distribution et de documentation différés

RPM, dépôt APT signé, soumission à `homebrew/core`, autres canaux
et automatisation des captures.
Les réexaminer selon les besoins observés. Les paquets `.deb` sont suivis
en P5.4.

## P7 — Vitrine complémentaire (optionnelle)

- [ ] Décider après la première release si une vitrine minimaliste
  contribue au projet et au portfolio professionnel du mainteneur.
- [ ] Si P7 est retenu, préparer le site dans un dépôt indépendant
  `benabot/clisati-website`. Prévoir Nuxt 4, TypeScript, la génération
  statique (SSG), l’internationalisation EN/FR et le CSS natif. Netlify
  assurera l’hébergement et le déploiement automatisé. Soigner l’identité
  visuelle Clisati, présenter le logiciel en bref, montrer une
  démonstration principale et quelques fonctionnalités essentielles.
  Lier le site officiel GitHub Pages, le dépôt et les téléchargements.
  Vérifier l’écoconception, l’accessibilité et la performance. Le site
  est statique, sans backend, base de données ni traceur tiers.

La première release publique relève de P6. Le site officiel GitHub Pages
conserve son rôle et son contenu complet si la vitrine P7 est réalisée.
[Décision P6 et P7](docs/DECISIONS.md#presence-publique-clisati).

## Compléments différés après clôture de P1

Ces éléments du backlog restent ouverts ; ils ne font pas partie de la livraison
P1.4 validée et ne sont pas implémentés par sa finalisation.

P2.2 valide l'affichage des choix QCM en CLI texte. P2.4 implémente la projection
des acquis du corpus actif. `streak` reste hors des indicateurs actifs.

- [ ] Compléter les vérifications des terminaux indisponibles et des cas d'erreur
  de capture/restauration ; ne jamais créditer une touche non réellement capturée.
- [ ] Guider vers la CLI textuelle si la TUI est indisponible ; compléter les diagnostics
  de capacités terminal sans changer les données utilisateur.

## Plus tard — Sous réserve d'un besoin observé

- Import personnalisé et reprise persistante au curseur : toujours différés.
- Préférences au-delà des modules CLI, du niveau par défaut et du choix de langue
  prévu en P3 : différées.

L'enrichissement avancé, le mélange des séances et les préférences pédagogiques
minimales sont désormais dans P2. Moteur adaptatif et répétition espacée restent
hors de cette phase.

Aucune roadmap de moteurs Bash/Fish, d'IA, MCP, compte, synchronisation,
scan runtime ou capture globale macOS n'est entretenue pour le nouveau MVP.

<a id="branches-atomiques-proposees"></a>

## Branches atomiques proposées

P0.1 à P0.3 et P1.1, corrections de `fix/progress-storage-hardening` comprises,
sont terminées et intégrées dans `dev`. P1.2 est terminée et validée sur
`fix/training-recording`, avec `e7b4170` et `a60c819` ; intégration et publication
sur `dev` réalisées à `be2bf2b`. P1.3 est terminée et validée sur
`fix/exercise-correction`, intégrée dans `dev` à `db40d00`. P1.4 est terminée et
validée dans Terminal.app et intégrée à `ef9b0a5` ; P1 est clôturée. P2.0 cadre
la feuille de route pédagogique. P2.1 à P2.4 sont intégrées et publiées.
Chaque nouvelle branche part de `dev` à jour et porte un objectif cohérent.
Le mainteneur intègre les lots dans `dev` selon la
[politique Git](AGENTS.md#politique-de-changement-et-git). Chaque lot de code
doit compiler et conserver les commandes d’entraînement disponibles.
Les lignes P0/P1 ci-dessous sont historiques, sans travail à recommencer.

| Priorité / branche | Périmètre et acceptation | Validation, risque et dépendance |
| --- | --- | --- |
| P0 — `refactor/embedded-only` (intégrée) | Corpus intégré seul pour l'entraînement et sa liste ; YAML non chargés et données héritées préservées. | Tests et essais isolés CLI/TUI réussis ; risque de changement du corpus visible caractérisé ; surface TOML retirée par P0.2. |
| P0 — `refactor/remove-dotfiles-surface` (intégrée) | Retirer commandes, option et écrans dotfiles en conservant l'entraînement et les contrôles terminal. | Aide CLI et navigation ; rupture intentionnelle des anciennes commandes ; après corpus intégré seul. |
| P0 — `refactor/remove-dotfiles-internals` (intégrée) | Six packages internes ; `chapter` sans catalogue ni génération, anciens chemins supprimés, TOML retiré ; corpus et données utilisateur préservés. | Tests sans cache, vet, aide, imports et dépendances vérifiés ; essais CLI/TUI isolés et restauration terminal réussis ; intégrée dans `dev` à `8ec5c00`. |
| P1 — `fix/progress-storage` (intégrée localement) | Sauvegarde atomique et historique v1 ; aucun changement du comptage ou des appels CLI/TUI. | `25c344b` ; trois problèmes de revue corrigés par P1.1b, P1.1 terminée. |
| P1.1b — `fix/progress-storage-hardening` (intégrée localement) | Refus des `null` invalides et des cibles interdites en écriture ; injection privée de `Sync`/`Close` par appel. | Revue acceptée ; tests applicatifs, permissions non root, erreurs et ordre de `Sync`/`Close`, nettoyage et cinq mutations vérifiés ; P1.1 terminée, aucun travail P1.2. |
| P1.2 — `fix/training-recording` (terminée et validée) | Enregistrement commun par réponse via les API P1.1 ; CLI texte/clavier et TUI texte persistés ; pas de tentative vide ni de double compte sur feedback. | Revue acceptée ; identifiants exacts, vrais messages de sortie et échec suivi d'interruption vérifiés ; tests complets, vet et race réussis ; aucun travail P1.3/P1.4. |
| P1.3 — `fix/exercise-correction` (terminée et validée) | Correction partagée des cinq types, variantes YAML conservées ; aucun changement d'affichage QCM (P1.4). | Tests de casse, espaces, syntaxe, choix, raccourcis et résultats CLI/TUI ; sept mutations détectées ; refus intentionnel de faux positifs ; base `be2bf2b`, stockage P1.1/P1.2 inchangé. |
| P1.4 — `fix/terminal-training` (terminée et validée) | QCM TUI sélectionnables ; accès direct au seul chapitre clavier via la capture existante. Aucun changement de layout, YAML, correction ou stockage. | Tests complets, vet, formatage et diff réussis ; essais sous pseudo-terminal et huit tests manuels dans Terminal.app réussis. Aucun défaut bloquant ou important ; clôture de P1 validée. |
| P2.0 — `docs/p2-roadmap` (terminée et validée) | Spécification, décisions et backlog P2, documentation seulement. | Liens, cohérence, périmètre et diff ; après P1 à `ef9b0a5`. |
| P2.1 — `feat/pedagogical-metadata` (terminée et validée) | Métadonnées additives, défauts historiques et validation approuvés. | Base `91f13c6` ; tests réussis, corpus inchangé ; finalisation par commit, fast-forward et publication autorisée. |
| P2.2 — `content/v2-first-corpus` (terminée et validée) | Premier corpus révisé et annoté avec 39 exercices et choix QCM visibles en CLI. | Base `ab2096c`. Huit essais manuels réussis dans Terminal.app le 9 novembre 2026. |
| P2.3 — `feat/cli-preferences` (intégrée et publiée) | Modules manuels et préférences séparées. | Six essais Terminal.app réussis le 9 novembre 2026. Publiée sur `dev` à `1e0c396`. |
| P2.4 — `refactor/session-order` (terminée) | Préparation commune, niveau, mélange, guidage et projection des acquis. | Huit essais Terminal.app validés. Intégrée et publiée sur `origin/dev` à `f096eec`. |
| P2.5, lot 1 — `content/v2-expansion-unix-01` (intégré et publié) | Trois chapitres Unix/Shell et révision éditoriale du corpus existant. | T01 à T08 validés dans Ghostty. Publié sur `dev` à `b809151`. [Détails](docs/CORPUS_P25_LOT1.md). |
| P2.5, lot 2 — `content/v2-expansion-cli-02` (intégré et publié) | Outils CLI modernes, 18 exercices dans six chapitres. | Recette fonctionnelle et UX réussie sous Ghostty le 10 novembre 2026. Publié sur `dev` à `4320650`. [Détails](docs/CORPUS_P25_LOT2.md). |
| P2.5, vague 1 — `content/p25-wave1-paths-files` (publiée sur `dev`) | 46 exercices sur les repères, les fichiers et les droits ; 30 dans chacun des chapitres `00` et `12`. | Publiée à `f97718a` ; [contrôles et limites](docs/CORPUS_P25_WAVE1.md). |
| P2.5, vague 2 — `content/p25-wave2-flows-processes` (publiée sur `dev`) | 48 exercices sur les flux, processus et environnement. | Publiée à `fd37fe4`. [Rapport](docs/CORPUS_P25_WAVE2.md). |
| P2.5, vague 3 — `content/p25-wave3-line-editing` (intégrée sur `dev`) | 31 exercices d’édition de ligne dans Bash et Zsh. Apprentissage guidé et révision mélangée. | Intégrée à `a6af7b4`. [Contrôles et limites](docs/CORPUS_P25_WAVE3.md). |
| P2.5, chapitre 14 — `content/p25-unix-text` (intégré à `dev`) | 48 exercices sur la recherche et le traitement de texte Unix. | Intégré à `0178ab9`. [Contrôles et limites](docs/CORPUS_P25_UNIX_TEXT.md). |
| P2.5, sécurité des fichiers et processus — `content/p25-unix-safety-processes` (intégré à `dev`) | 7 exercices en `12` et 6 en `13`. | Intégré à `c9ad59c`. [Contrôles et limites](docs/CORPUS_P25_UNIX_SAFETY_PROCESSES.md). |
| P2.5, navigation et flux — `content/p25-unix-basics-flows` (intégré à `dev`) | 3 exercices en `00` et 6 en `11`. | Intégré à `d8b383a`. [Contrôles et limites](docs/CORPUS_P25_UNIX_BASICS_FLOWS.md). |
| P2.5, finalisation — `content/p25-unix-git-modern-expansion` (publiée sur `dev`) | 184 ajouts, dont 14 utiles Unix. | Publiée à `ef5d6ba`. [Contrôles par jalon](docs/CURRICULUM.md#enrichissement-par-lots). |
| P2.6 — `fix/p26-physical-acceptance` (publiée sur `dev`) | Recette validée sur macOS avec Ghostty. | Clôture à `91efab0`. [Rapport](docs/P26_FINAL_ACCEPTANCE.md) |
| P3.0 — `docs/launch-roadmap-p3-p6` | Politique linguistique et cadrage du lancement. | Base `91efab0`. [Dépendances et lots](#lancement-public-p3-p6). |
| P5.1.1 — `audit/shell-compatibility` (intégrée et publiée) | Autonomie du binaire macOS ARM64, hors ligne et dans les environnements de lancement vérifiés. | Publiée sur `dev` à `cae098d`. Qualification des artefacts en P5.2/P5.3 avant la diffusion de la candidate. [Critères](#p511-shell-independence). |

Les futurs changements de code seront vérifiés avec les tests pertinents, `go test ./...`,
`go vet ./...`, le contrôle de formatage et l'aide CLI concernée. Les tests
utilisateur emploieront des fixtures synthétiques isolées, jamais les vraies
configurations. La livraison documentaire précédente n'a pas modifié Go.
P0.1 valide le chargement intégré, P0.2 la surface utilisateur et P0.3 le retrait
des internes hérités. P1.1, corrections P1.1b comprises, termine la fiabilisation
du stockage dans son périmètre, sans modifier les entraînements.
P1 est terminée et validée. Le mainteneur a validé P2.6 sur macOS.
Les compléments différés restent explicitement ouverts.

## Archive V1 — Réalisations et abandons

La V1 a livré le module Go, Cobra, les dix chapitres intégrés, la TUI,
les moteurs textuel/clavier, le scan ZSH/Markdown, le catalogue, la génération,
le TOML et le stockage JSON. Leur état actuel est décrit dans
[l'état du projet](PROJECT_STATE.md) ; les décisions historiques restent dans
[DECISIONS.md](docs/DECISIONS.md).

Sont sortis du backlog actif : amélioration du scan, déduplication du catalogue,
génération depuis les dotfiles, préférences de configuration dotfiles et support
de nouveaux parseurs. Les corrections de sécurité propres au scanner proposées
par l'audit précédent sont remplacées par son retrait ; la sécurité des données
et du terminal reste obligatoire. La préparation historique du README bilingue
est réalisée. La prochaine refonte publique relève de P6. Les doublons de relecture
pédagogique, retour après capture et migration Bubble Tea ont été retirés.
Makefile/Taskfile, refonte visuelle et unification des moteurs ne constituent
pas des objectifs actifs.
