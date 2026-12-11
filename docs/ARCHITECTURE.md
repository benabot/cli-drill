# Clisati V2 — Architecture cible

**Cible du 7 novembre 2026, complétée par P2.0 le 8 novembre 2026 ; réalisation partielle.**
L'[état courant](../PROJECT_STATE.md) décrit le code disponible ; la
[spécification](SPEC.md) définit les comportements V2 et les garanties de données.

## Flux cible

```text
Chapitres YAML intégrés -> chargement et validation
                                 |
 Préférences pédagogiques -> sélection outils / niveau
                                 |
                   ordre de séance en mémoire
                                 |
                         entraînement CLI / TUI
                                |
                    correction -> progression JSON locale
```

Le module `github.com/benabot/clisati` est à la racine, le point d’entrée dans `cmd/clisati/`,
l'embarquement dans `data/defaults.go` et le corpus dans `data/chapters/`.
Les données éditables sont des sources pédagogiques maintenues dans le projet ;
aucun dossier utilisateur ne remplace automatiquement le corpus intégré.

## Packages conservés

| Package | Responsabilité cible |
| --- | --- |
| `internal/app` | Commandes Cobra, orchestration TUI / entraînement dédié et chargement/enregistrement des préférences minimales. |
| `internal/chapter` | Modèle pédagogique, chargement et validation YAML, projection des modules et des acquis actifs, filtrage et ordre des séances en mémoire. |
| `internal/exercise` | Types d'exercices, correction pure et normalisation adaptée au contexte. |
| `internal/progress` | Compteurs, décodage compatible et reconnaissance JSON v1 avant mutation. |
| `internal/storage` | Lectures bornées, observation des fichiers, contrôle des collisions et mutations relatives au parent ouvert. |
| `internal/i18n` | Catalogue de messages EN/FR pour la CLI, la TUI et la capture dédiée. |
| `internal/terminalinput` | Limites communes de saisie et de réception du collage. |
| `internal/tui` | Navigation, choix de séance, saisie, feedback et rendu Bubble Tea. |
| `internal/xdg` | Sélection d’un dossier de données sous une base absolue, avec compatibilité du chemin `cli-drill/`. |

Conserver ces frontières. Aucun package de services, interface de stockage,
registre de moteurs ou framework de session supplémentaire n'est nécessaire.
Répartir éventuellement les gros fichiers dans leur package existant lorsque
cela aide un changement ciblé ; ne pas engager une réorganisation générale.

## Compléments minimaux P2

La [spécification](SPEC.md) porte le contrat des métadonnées et des préférences.
`chapter` projette les outils sélectionnables à partir des métadonnées intégrées
et fournit le prédicat d'éligibilité, sans registre d'installation, scanner,
ancien catalogue ou nouveau package `config`.

En P2.4, `chapter.SessionFilter` fournit les exercices éligibles pour les
décomptes et prépare une copie du chapitre au lancement. Les moteurs reçoivent
cette copie avec sa liste filtrée et son ordre fixé. Pour la capture, la TUI
transmet le chapitre préparé dans son résultat et `app` l'utilise directement.
Les éléments conservent leurs clés `chapter-id/item-id`. L'ordre et le curseur
restent en mémoire. La révision des erreurs et les retries restent distincts
du parcours initial, avec les règles P1 d'enregistrement par soumission.

En P2.6, `chapter.Visit` découpe cette liste en lots de six et garde le
curseur en mémoire. Le parcours intégral utilise le même ordre en un seul
lot. Le bilan et les erreurs passent par `chapter.BatchResult` en CLI et
TUI. Les erreurs peuvent former une passe distincte sans déplacer le curseur
de la visite. La TUI délègue la liste préparée au moteur CLI lorsque le
parcours contient des captures.

Le fichier de préférences est facultatif, séparé de la progression ; `app`
porte des fonctions concrètes de lecture/enregistrement et `xdg` son chemin.
Pas de framework de configuration, de service de session ou d'interface de
stockage générique. La préparation de séance ne déclenche aucune écriture.
La correction reste dans `exercise` via `chapter.Item.MatchAnswer`, et chaque
réponse passe par `progress.RecordAnswer` et le stockage commun durci en S2.
Le résolveur XDG reste sans effet de bord. `app` sélectionne le dossier avant
le chargement de la langue, conserve le choix toute l’invocation et signale
un emplacement invalide quand un chemin par défaut est requis. À la première écriture,
`storage` demande les modes `0700` pour les répertoires manquants et
`0600` pour les nouveaux fichiers.
[Politique XDG et compatibilité historique](CLISATI_TRANSITION.md#compatibilite-p432).

## Séquence initiale des retraits P0 — historique

Les retraits ci-dessous décrivent le travail prévu au moment de la décision.
Ils sont désormais réalisés selon [l'état courant](../PROJECT_STATE.md) ;
ne pas les transformer en nouvelles tâches à exécuter.

| Élément actuel | Retrait prévu et condition |
| --- | --- |
| `internal/detect` | Scanner et filtrage de sources dotfiles ; retirer leurs consommateurs CLI/TUI. |
| `internal/shell/zsh` | Parsing statique des alias et fonctions ; aucun remplacement par un autre shell. |
| `internal/markdown` | Extraction depuis les documents utilisateur ; aucun parser Markdown requis par le corpus YAML. |
| `internal/config` | Chargement et création du TOML dotfiles ; ne pas supprimer les fichiers TOML existants. |
| `internal/catalog` | Annuaire, déduplication et recherche ; découpler auparavant les types pédagogiques qui le référencent. |
| Génération dans `chapter` | Retirer `GenerateFromCatalog`, écriture de leçons générées et conversion `ToCatalog`. |
| Chemins de configuration dans `xdg` | Retirer les helpers devenus inutilisés, sans nettoyage des dossiers utilisateur. |

Avant P0.3, `chapter.Item` dépendait de `catalog.EntryType` et `catalog.Source`.
Le découplage décrit dans l'état courant conserve les données pédagogiques
utiles dans `chapter`, sans nouvelle abstraction de catalogue ni conversion
des YAML utilisateur conservés.

## CLI, TUI et vérifications du terminal

La CLI courante propose `chapters`, `train [chapter-id]`, `stats`, `reset --yes`
et `prefs`, avec `--progress` pour sélectionner le fichier de progression.
L’aide et la génération de complétion sont fournies par Cobra.
[Surface vérifiée en P4.2](P42_RELEASE_CONSISTENCY.md#commandes-et-options).
`init`, `scan`, `generate`, `directory`, `search`,
`show` et `--config`, ainsi que les écrans et états associés, ont été retirés
dans P0.2 ; voir l'état courant pour les limites et preuves.

Réutiliser le navigateur de chapitres pour la vue Keyboard shortcuts et les
composants de progression pour My progress. Conserver les moteurs textuel et
de capture dédié : leurs entrées et leur rendu ont des contraintes différentes.
Le retour à l’accueil après capture reste orchestré par `app`. La TUI démarre
avec `tea.WithAltScreen()`.

L’accueil rend la bannière Slant Spectrum en Go avec Lip Gloss. Le profil de
couleur est détecté sur la sortie TUI. L’encodage des canaux True Color utilise
les entiers de `x/ansi` pour conserver les valeurs RGB exactes. Le modèle conserve
les rendus complet et compact et choisit entre eux et le menu seul selon
l’espace disponible, recalculé au redimensionnement. Les ressources graphiques
documentaires restent hors du binaire. [Charte et comportements adaptatifs](BRAND.md).

Sur Unix, un lecteur garde la trame de collage à taille bornée avant
de la remettre à Bubble Tea sous forme de `KeyMsg.Paste`. Il arrête la
lecture avant de restaurer le mode terminal et de rendre le descripteur
à la capture dédiée. Le modèle traite le collage avant la navigation
et vérifie son contexte, ses caractères et la taille de l’insertion
complète. Les liaisons de collage externe restent désactivées dans
les champs Bubbles.

La capture dédiée active le mode de collage encadré pendant la
lecture brute et ignore le collage en mémoire constante avec un délai
total. La CLI textuelle borne chaque ligne, y compris la dernière ligne
sans saut de ligne. Les valeurs dynamiques des diagnostics sont échappées avant
les styles de l’application.
[Frontières et limites S3](CLIPBOARD_SAFETY.md) ·
[Frontières et limites S4](INPUT_DIAGNOSTICS_SAFETY.md).

Les contrôles techniques du terminal restent nécessaires : entrée/sortie TTY,
dimensions, rendu couleur et sans couleur, activation et restauration du mode
brut. L'abandon de l'introspection ne concerne que les dotfiles et la détection
des outils installés. Ne pas supprimer `x/term`, `TERM` ou `NO_COLOR` au titre
de cette simplification ; conserver leurs usages techniques appropriés.

Avant d'activer la TUI ou la capture brute, vérifier les capacités nécessaires
et traiter leurs erreurs. Le premier chapitre choisi par défaut est textuel.
Si la TUI ne peut fonctionner, guider vers un entraînement CLI textuel sans
couleur ; si la capture n'est pas possible, expliquer la limite sans la valider
artificiellement. Aucun support universel d'ANSI ou de raccourcis macOS n'est promis.

## Corpus bilingue P3.3

Chaque YAML de `data/chapters/` définit un seul chapitre et une seule liste
d’exercices. Les blocs `text.en` et `text.fr` contiennent les titres et
descriptions du chapitre ainsi que les consignes et explications de chaque
exercice. Le chargeur du corpus embarqué valide les deux blocs avant de
fournir une vue dans la langue enregistrée. Un champ inconnu, une traduction
manquante ou un choix incohérent provoque une erreur de chargement.

Les métadonnées et les réponses techniques de portée `shared` restent
communes. Pour une réponse naturelle de portée `localized`, la forme
principale et les variantes naturelles sont définies dans chaque bloc de
langue. Les variantes techniques communes restent dans `answer.accepted`
au niveau de l’exercice. La graphie historique française `execution` est
admise comme forme sans accent de `exécution`.

Pour les QCM, `choices` donne les IDs dans l’ordre d’affichage et
`answer.choice_id` désigne le choix correct. Chaque bloc de langue fournit
un libellé par ID. Les IDs initiaux ont été attribués une fois dans l’ordre
historique (`choice-1`, `choice-2`, etc.). Garder ces IDs lorsque les libellés
ou l’ordre changent. La TUI compare l’ID sélectionné et la CLI accepte le
libellé correspondant dans la langue active, ainsi que les alias déclarés.

Une sauvegarde de langue en TUI applique la vue aux séances suivantes. La
capture dédiée reçoit les exercices déjà projetés. Les deux vues partagent
les clés de progression `chapter-id/item-id`.

## Règles partagées et données

Partager la correction et l'enregistrement des tentatives entre les interfaces :
réponse soumise, correction, mise à jour puis sauvegarde. Le feedback et la
navigation restent propres à chaque interface. Une fonction concrète ou une
fonction de rappel suffit si un point de partage est nécessaire ; ne pas
introduire un bus d'événements ni fusionner les boucles d'interface.

La progression reste en JSON version 1, avec les mêmes champs, clés et nom de fichier.
La [politique de compatibilité](SPEC.md#7-progression-et-donnees-heritees) impose
la conservation intégrale des données héritées. Aucun code de migration ne doit
purger, déplacer ou réécrire automatiquement les JSON, YAML ou TOML utilisateur.
L'entraînement enrichit la progression sans retirer les anciens résultats ;
les indicateurs du corpus actif filtrent les identifiants dans leur projection.

Les deux schémas sont validés dans leurs packages. `progress.Load` lit
avec les défauts historiques et `progress.Save` calcule l’édition à partir
de la progression reconnue dans l’observation qu’il essaie de remplacer.
`app` conserve l’observation chargée avec le brouillon de préférences.
Les lectures de consultation et les mutations ont des autorisations
distinctes. La collision entre les deux stockages est contrôlée par
chemins résolus et identité des entrées.

`internal/storage` ouvre le parent, inspecte par `fstatat` sans suivre le
lien terminal, ouvre le fichier en mode non bloquant et compare l’identité
du descripteur avant et après lecture. La taille est bornée jusque dans
le lecteur. Une observation de fichier existant garde aussi une empreinte
des octets pour la vérification avant mutation. La classe du refus est
traduite dans `i18n`.

L’écriture utilise un temporaire voisin, le vérifie, le synchronise et le
ferme. Le remplacement d’une entrée existante passe par `renameat` après
contrôle. Pour une entrée absente, la publication refuse au niveau du
système toute destination apparue ensuite. `reset` conserve la
confirmation en CLI et garde le descripteur ouvert de la reconnaissance
à `unlinkat`. Ces opérations restent dans un modèle local à un écrivain.
Le répertoire parent n’est pas synchronisé après publication.
Un résultat de publication incertaine empêche la TUI de relancer une
séance, dont le passage vers la capture dédiée. Une publication confirmée
avec avertissement reste une sauvegarde réussie pour l’application des
préférences.
[Contrat et limites S2](STORAGE_WRITE_SAFETY.md) ·
[Évaluation d’`os.Root` et portabilité](COMPATIBILITY.md#portabilité-du-stockage-sécurisé).

## Risques de migration

- Les scripts utilisant les commandes retirées et les utilisateurs habitués à
  leur corpus personnel devront adapter leur parcours, même si leurs fichiers
  restent intacts. Ne pas ajouter de commandes de remplacement par défaut.
- Les anciens identifiants peuvent désigner des apprentissages personnels :
  ne pas réutiliser ces clés pour le nouveau corpus et lui attribuer de faux acquis.
- La suppression de packages peut emporter des dépendances encore utiles à la
  capture ou aux couleurs ; vérifier les usages avant de retirer une dépendance.
- Un premier chapitre exigeant le mode brut exclurait certains terminaux ;
  garder le démarrage textuel et tester les capacités manquantes.
- Les retraits P0, le stockage P1.1 et les travaux d'entraînement ont des preuves
  et statuts distincts ; ne pas annoncer toute la fiabilité V2 après les seuls
  retraits P0. Consulter l'état courant avant de replanifier un correctif.

## Dépendances

Conserver Cobra, Bubble Tea, Bubbles, Lip Gloss, `x/term` et YAML.
Le retrait de `BurntSushi/toml` après suppression de ses usages est consigné
dans P0.3. Le module déclare Go 1.26.0 depuis P5.1.
[Compatibilité et versions testées](COMPATIBILITY.md) ·
[Inventaire de redistribution](../THIRD_PARTY_NOTICES.md).

`atotto/clipboard` v0.1.4 reste indirecte via `bubbles/textinput` v0.21.0.
Les chemins d’accès applicatifs ont été supprimés dans S3.

### Autonomie du binaire distribué

Le binaire courant charge le corpus embarqué et corrige les réponses
sans lancer le shell ni les outils enseignés. La qualification hors ligne,
sans dépendance tierce obligatoire à l’exécution, reste à effectuer sur
les artefacts distribués. Le lancement direct et les lancements depuis un
shell doivent suivre les mêmes parcours
applicatifs à capacités terminal équivalentes. Les propriétés du terminal
guident la TUI et la capture. L’accès au mode textuel doit rester possible
lorsque ces capacités sont insuffisantes.

P5.1.1 examinera les modules Go directs et transitifs, les usages de
`os/exec` et leurs appels à `exec.Command` et `exec.LookPath`, les
exécutables externes, les liens dynamiques et CGO, ainsi que l’usage des
variables d’environnement et tout accès à des configurations shell.
L’inventaire classera les dépendances selon leur rôle à la compilation,
à l’exécution, en développement ou pendant les tests. Il identifiera
aussi les fonctionnalités facultatives, leurs éventuels prérequis et les
outils présents uniquement dans le corpus. La présence d’un module Go
dans le graphe ne suffit pas à établir un prérequis sur la machine cible.
[Critères de qualification des artefacts](../TODO.md#p511-shell-independence).

## Séquence de migration et vérification

Le [backlog](../TODO.md#branches-atomiques-proposees) retrace l’ordre des lots
historiques. P0 a fixé le corpus intégré, puis retiré la surface dotfiles et
ses composants. P1 et P2 ont fiabilisé l’entraînement, révisé le corpus et
adapté la navigation.

Les tests de migration devront utiliser des copies synthétiques de données
version 1 et d'anciens fichiers YAML/TOML. Vérifier qu'un premier lancement
ne les modifie pas, et que les entraînements conservent les résultats historiques.
Tester le terminal disponible et ses limites, la saisie, les sorties et le
retour TUI. Les cas détaillés figurent dans la [spécification](SPEC.md).

Les [consignes du dépôt](../AGENTS.md#politique-de-changement-et-git) fixent
les règles actuelles de validation et d’intégration de chaque lot.
