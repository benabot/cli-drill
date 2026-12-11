# CLI-Drill — Synthèse pour la roadmap de lancement public

> **Document de travail — 10 novembre 2026**  
> **Périmètre :** synthèse des échanges sur la présentation GitHub, le README, les démonstrations, le Wiki, la visibilité du dépôt et la distribution du logiciel.  
> **Statut :** propositions à intégrer ultérieurement à la roadmap, **pas** liste de fonctionnalités déjà livrées ni ordre d'exécution immédiatement validé.  
> **Dépôt officiel depuis le renommage :** <https://github.com/benabot/clisati>

Le diagnostic du README et les exemples de cette feuille de route font
partie du cadrage de novembre. Pour l’usage depuis les sources, consulter
le [README actuel](../README.md) et la [revue P4.2](P42_RELEASE_CONSISTENCY.md).
Le [backlog de lancement](../TODO.md#lancement-public-p3-p6) suit les travaux.

## Mise à jour du 10 décembre 2026 — Transition vers Clisati

**Clisati** associe CLI (*Command-Line Interface*) et *sati*, terme pāli
lié à l’attention, à la mémoire et au rappel. La recherche préliminaire
est actualisée en [P4.3.1](CLISATI_TRANSITION.md#disponibilite-du-nom).
La recherche dans les registres de logiciels publics n’a pas révélé
d’homonyme tiers exact. Des marques proches et les limites d’accès
aux registres restent à examiner avant diffusion.

Le mainteneur a renommé le dépôt en
[`benabot/clisati`](https://github.com/benabot/clisati), configuré le
remote SSH `git@github.com:benabot/clisati.git` et confirmé le fetch.
P4.3.2 est intégrée dans `dev` à `a445967` et livre le binaire `clisati`,
le module `github.com/benabot/clisati` et l’entrée `cmd/clisati/`.
Le 11 décembre, le mainteneur a accepté P4.3.3 après la recette dans
Terminal macOS, Ghostty et iTerm et a publié `dev` à `2cfec30`. Il a
validé le rendu clair du README sur GitHub. Le balisage et les SVG ont
été contrôlés en P4.3.4. Le rendu sombre attend sa confirmation visuelle
humaine. Le mainteneur a accepté et publié P4.3.5 sur `dev` à
`7a95d2a`, puis a supprimé la branche de travail. P4 et la transition
Clisati sont clôturées. [Clôture](DECISIONS.md#cloture-p4).
[Publication](DECISIONS.md#publication-p433) · [Charte](BRAND.md).
La palette cyan, menthe et fuchsia et les slogans
**Make your terminal second nature.** et **Learn the terminal by doing.**
sont conservés.

P4.2 et les lots S1 à S4 sont intégrés et publiés. Le correctif XDG
APP-06 est publié avec P4.3.1 à `d2e9ca7`. La [stratégie de compatibilité
mise en œuvre](CLISATI_TRANSITION.md#compatibilite-p432) fait partie du
[renommage P4.3](../TODO.md#p43--renommage-et-identité-clisati).

P5 mettra en œuvre la licence et préparera les cibles, GoReleaser, GitHub Actions, les
binaires, Homebrew et les paquets Debian sous l’identité Clisati.
P6 appliquera cette identité aux canaux publics GitHub et aux
démonstrations CleanShot X. La [refonte P6.1](../TODO.md#p6--readme-wiki-et-lancement-github)
prévoit deux README reliés en tête (`README.md` en anglais,
`README.fr.md` en français), un en-tête compact et un titre principal
accessible sans doublon visuel avec la bannière. Les liens de recette
interne quitteront la présentation principale. Les badges, les démonstrations
réelles et les instructions d’installation seront vérifiés sur la version
distribuée. Les sections numérotées ci-dessous conservent le cadrage de
novembre et ses exemples historiques, dont les anciennes adresses et commandes.
Le [backlog](../TODO.md#lancement-public-p3-p6) porte l’ordre actuel.

<a id="presence-publique-p6-p7"></a>

### Présence publique en P6 et site vitrine optionnel en P7

| Canal GitHub | Rôle au lancement P6 |
| --- | --- |
| Dépôt principal | Code source, README bilingue et contributions. |
| GitHub Pages | Site officiel principal, complet, bilingue, accessible et écoconçu. Il présente l’identité visuelle, le logiciel et ses fonctionnalités en détail, les démonstrations, les chapitres et la philosophie pédagogiques, l’installation multiplateforme et la feuille de route. Il renvoie vers le Wiki, les Releases et les contributions. |
| GitHub Wiki | Référence documentaire approfondie EN/FR, guides et référence CLI. |
| GitHub Releases | Téléchargement des installateurs et binaires préparés et vérifiés en P5. |
| GitHub Issues et Discussions | Suivi des anomalies dans Issues et échanges communautaires dans Discussions. |

La première release utilise les adresses GitHub, sans achat ni réservation
de nom de domaine. Le parcours de découverte mène de la présentation ou
du README vers le Wiki et les téléchargements de la release.

Après la première release, P7 pourra apporter une vitrine minimaliste
complémentaire et valoriser le projet dans le portfolio professionnel
du mainteneur. Elle proposera une présentation synthétique de Clisati,
une identité graphique soignée, une démonstration principale et quelques
fonctionnalités essentielles. Elle dirigera vers GitHub Pages, le dépôt
et les téléchargements. Le dépôt envisagé est `benabot/clisati-website`.
Le site combinerait Nuxt 4, TypeScript,
génération statique (SSG), internationalisation EN/FR et CSS natif,
avec hébergement et déploiement automatisé sur Netlify. Les objectifs
couvrent écoconception, accessibilité et performance, avec un site
statique sans backend, base de données ni traceur tiers.

Si P7 est réalisé, GitHub Pages conserve son rôle et son contenu complet.
Le Wiki conserve son rôle documentaire. L’absence d’achat de nom de
domaine vaut aussi pour P7.
[Décision de présence publique](DECISIONS.md#presence-publique-clisati).

### Politique Git et publication officielle

- **P5.0 — Politique Git et versionnement.** Le mainteneur a validé
  SemVer et `v1.0.0` pour la première stable. `main` est réservée aux
  versions stables.
  `dev` reçoit les branches temporaires par fast-forward, sans PR
  obligatoire. Le mainteneur a accepté P5.0 et vérifié via l’API GitHub
  les trois protections actives le 11 décembre 2026. P5.0 est intégrée
  et publiée sur `dev` à `4ba82ab`.
- **P5.1, puis P5.1.1 — Fondations.** P5.1 est acceptée localement et sera
  clôturée après intégration et publication sur `dev`. P5.1.1 qualifiera
  l’autonomie à l’exécution et mutualisera avec P5.2 les qualifications
  natives encore requises. [Acceptation P5.1](DECISIONS.md#acceptation-p51).
- **P5.2 et P5.3 — Distribution et candidate.**
  P5.2 étudiera les contrôles CI obligatoires, éprouvera la chaîne sur
  un snapshot et vérifiera le tag, le commit et l’autorisation. À la
  convergence de P5.2 et P5.3, publier obligatoirement `v1.0.0-rc.1` en
  **Pre-release** sur GitHub pour qualifier les binaires, archives,
  installateurs et canaux réels. Prévoir un canal Homebrew de test distinct
  si nécessaire. Le tap stable est réservé aux versions stables.
- **P6.6 — Publication officielle.** Après validation et autorisation
  explicite, le mainteneur intègre `dev` dans `main` et publie le tag
  stable sur le commit exact autorisé. Le tag déclenche la chaîne qui
  publie artefacts et checksums puis actualise le tap Homebrew. Un push
  de branche ne déclenche aucune release publique.

[Acceptation et protections actives](DECISIONS.md#acceptation-p50) ·
[Candidate obligatoire](../TODO.md#p51-premiere-candidate) ·
[P6.6](../TODO.md#p66-publication-officielle).

### Distribution retenue pour Clisati

- **Licence MIT (`SPDX: MIT`).** La licence, le badge du README actuel et
  les notices tierces sont livrés dans P5.1. Reprendre le badge et la
  section de licence dans chaque README public. P5.2 incorporera les
  notices confirmées pour les artefacts.
- **Cibles initiales.** Valider nativement macOS et Linux sur ARM64 et
  AMD64. Garder les BSD expérimentaux jusqu’à qualification native et
  placer Windows hors du périmètre initial.
- **Chaîne Go.** Le module déclare Go 1.26.0. Les contrôles P5.1 portent
  sur Go 1.26.12 et 1.27.5.
  Épingler en CI/CD une version corrective stable et maintenue pour les
  artefacts et tester la branche minimale maintenue ainsi que la stable
  retenue. [Matrice et évaluation du stockage](COMPATIBILITY.md).
- **Binaires et installateur macOS.** Vérifier les identités Developer ID
  Application et Developer ID Installer du mainteneur. Signer les binaires
  macOS ARM64 et AMD64 avec Hardened Runtime lorsque applicable. Produire
  un installateur universel `.pkg` signé, le notariser avec `notarytool`,
  joindre le ticket avec `stapler` et vérifier signatures et Gatekeeper.
  Valider l’installation, la mise à jour et la désinstallation en préservant
  les données utilisateur. Intégrer le processus à GitHub Actions et
  GoReleaser, avec protection des certificats privés, clés privées et
  identifiants de notarisation. Ces éléments restent hors de Git.
  [Notarisation Apple](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution).

### Mise à jour du 11 décembre 2026 — P5.1.1

**Shell Independence & Runtime Dependencies Audit** est un jalon bloquant
avant la première release publique. Il doit établir l’autonomie du binaire
distribué hors ligne, sans outil tiers installé ni personnalisation de
shell. La qualification s’appuiera sur les preuves locales de P5.1
et les contrôles natifs de P5.2.
[Périmètre et critères d’acceptation](../TODO.md#p511-shell-independence).

**Shell-agnostic. Zero third-party runtime dependencies. Fully offline.**
Ce positionnement pourra être utilisé après validation sur les artefacts
distribués. L’inventaire, la matrice de compatibilité réelle et le rapport
des validations et limites alimenteront `docs/COMPATIBILITY.md`, les
sections **Requirements** et **Prérequis** des README EN/FR et la
documentation approfondie du Wiki.

## 1. Objectif général

Préparer CLI-Drill à une diffusion publique crédible et simple pour les utilisateurs :

1. Un **logiciel V2 stable et réellement utile**, centré sur l'apprentissage du terminal par la pratique.
2. Un **README GitHub soigné et concis** qui explique la proposition de valeur en quelques secondes.
3. Des **GIF authentiques** montrant la TUI et de vraies séances d'entraînement.
4. Une **documentation utilisateur GitHub Wiki**, distincte des documents d'architecture du dépôt.
5. Une **installation sans compilation** sur macOS et Linux.
6. Une **présence dans les communautés de développeurs** afin d'obtenir des utilisateurs, des retours, des contributions et, indirectement, des étoiles GitHub.

**Principe directeur :** ne pas chercher des étoiles avant d'avoir un logiciel convaincant, une démonstration fidèle et un parcours d'installation court. Le README favorise la conversion des visiteurs ; l'utilité du produit et sa diffusion amènent les visiteurs.

## 2. Positionnement de CLI-Drill V2

### Proposition de valeur envisagée

- **Nom :** CLI-Drill.
- **Slogan existant à conserver :** *Make your terminal second nature.*
- **Formule complémentaire envisagée :** *Learn the terminal by doing.*
- **Description anglaise proposée :**

  > A free, offline terminal trainer for Unix commands, keyboard shortcuts and modern CLI tools. Practice in short, interactive sessions.

La rédaction finale doit rester exacte : le mot *free*, les systèmes annoncés et les fonctionnalités présentées dépendent des choix de licence, de la distribution et du comportement réellement validé.

### Différenciation à mettre en avant

- Exercices courts et répétables de **rappel actif** plutôt que simple encyclopédie de commandes.
- **Véritable capture de raccourcis clavier**, par exemple `Ctrl+A`, avec correction immédiate.
- Saisie et correction d'expressions shell, **sans exécuter les commandes de l'utilisateur**.
- TUI en Go (Bubble Tea), complétée par une CLI.
- Fonctionnement local, sans compte ni télémétrie ; exercices accessibles hors ligne après installation.
- Trois familles pédagogiques envisagées :
  - **Unix & Shell Fundamentals** ;
  - **Keyboard Shortcuts** ;
  - **Modern CLI & macOS**.

La V2 abandonne l'ancien positionnement centré sur le scan des dotfiles et la génération de chapitres à partir de ceux-ci. **Le README et les pages documentaires doivent être synchronisés avec le code réellement disponible, pas avec une intention de produit.**

## 3. Inspiration : README GitHub de référence

| Référence | URL | Ce qu'il faut retenir pour CLI-Drill |
| --- | --- | --- |
| **Gum — Charmbracelet** | <https://github.com/charmbracelet/gum> | Démonstration immédiate d'un outil de terminal, exemples visuels, lisibilité. |
| **zoxide** | <https://github.com/ajeetdsouza/zoxide> | Explication concise, installation, exemples directement exécutables. |
| **bat** | <https://github.com/sharkdp/bat> | Documentation technique structurée sans perdre le lecteur. |
| **Sniffnet** | <https://github.com/GyulyVGC/sniffnet> | Forte identité graphique, captures, rubriques bien hiérarchisées. |
| **Excalidraw** | <https://github.com/excalidraw/excalidraw> | Présentation du produit et du projet open source. |
| **Actual Budget** | <https://github.com/actualbudget/actual> | Sobriété, aperçu produit et accès rapide à la documentation. |
| **shadcn/ui** | <https://github.com/shadcn-ui/ui> | Minimalisme : peu de texte, liens essentiels. |
| **HTTPie CLI** | <https://github.com/httpie/cli> | Usage progressif, exemples concrets. |
| **navi** | <https://github.com/denisidoro/navi> | Démonstration d'un outil CLI et prise en main. |
| **MonitorControl** | <https://github.com/MonitorControl/MonitorControl> | Référence pour la présentation d'une application macOS. |
| **Best README Template** | <https://github.com/othneildrew/Best-README-Template> | Modèle de sections (à adapter, pas à copier intégralement). |
| **Awesome README** | <https://github.com/matiassingers/awesome-readme> | Collection d'exemples à explorer. |
| **Standard Readme** | <https://github.com/RichardLitt/standard-readme> | Cohérence et maintenance de la documentation. |
| **readme.so** | <https://readme.so/> | Outil de composition par sections. |

**Orientation stylistique retenue dans la discussion :** s'inspirer surtout de **Gum** pour la démonstration, de **zoxide** pour l'efficacité documentaire, et conserver l'identité actuelle de CLI-Drill. Pas de réécriture graphique gratuite.

## 4. Refonte du README public

### Diagnostic issu du fichier README examiné

Le `README.md` fourni au cours de l'échange (snapshot du **7 novembre 2026**) avait déjà plusieurs atouts :

- Bannière `docs/assets/cli-drill-hero.webp` issue de la TUI réelle.
- Palette distinctive **cyan, menthe et fuchsia**.
- Slogan *Make your terminal second nature.*
- Badges et liens de navigation.
- Exemples de commandes et de sorties terminal.
- Présentation du mode de capture réel des raccourcis.
- Versions anglaise et française.

Ses problèmes identifiés :

- Environ **950 lignes / 33 Ko** : particulièrement long et largement dupliqué en deux langues.
- Description encore largement centrée sur les **dotfiles**, malgré le retrait en cours de fonctions liées au scan, à l'annuaire et à la génération.
- Une note d'avertissement indique que certaines commandes ont été supprimées, puis des sections ultérieures les expliquent toujours.
- Installation trop détaillée dès la page d'accueil ; informations d'architecture et de stockage trop présentes.
- Risque de chiffres ou de badges obsolètes à mesure que la V2 évolue.
- Le snapshot de novembre indiquait l’absence de fichier de licence.
  Le mainteneur a depuis choisi MIT et sa mise en œuvre reste prévue en P5.

Ces constats se rapportent au **snapshot fourni**, pas à une vérification du dépôt distant au jour d'une future exécution.

### Structure cible

Viser un README principal d'environ **200 à 350 lignes** (repère indicatif, pas contrainte rigide) :

1. **Hero** : bannière existante, slogan, description très courte, badges justifiés, choix de langue.
2. **Demo** : **un seul GIF principal** représentant le parcours typique.
3. **Why CLI-Drill?** : problème résolu et public cible.
4. **Features** : quatre ou cinq fonctions essentielles, réelles et vérifiées.
5. **Quick Start** : une installation simple et un premier exercice.
6. **Learning Paths** : les trois familles d'apprentissage.
7. **How It Works** : principe pédagogique, correction, progression locale, sécurité de la simulation.
8. **CLI Reference** : tableau bref des commandes réellement disponibles.
9. **Development / Contributing** : instructions de compilation et tests, lien vers la documentation technique.
10. **Project Status / Roadmap** : liens vers `PROJECT_STATE.md`, backlog et releases.
11. **License / Author** : informations exactes et vérifiées.

### Versions linguistiques

- `README.md` **en anglais** : entrée principale internationale.
- `README.fr.md` **en français** : traduction complète des informations destinées aux utilisateurs.
- Sélecteur **English / Français** en tête des deux fichiers.
- Éviter deux documentations entières dans un seul README.
- Prévoir une règle de maintenance : une modification importante dans une langue doit être reportée dans l'autre.

### Éléments à conserver / éviter

**Conserver :** la vraie bannière, l'identité couleur, les démonstrations authentiques, les exemples de raccourcis, la précision technique.

**Éviter :** accumulation de badges, animations décoratives, grands inventaires de packages, commandes obsolètes, captures artificielles, fonctionnalités futures présentées comme disponibles.

### Exemple de bloc de présentation (proposition)

```markdown
# CLI-Drill

**Make your terminal second nature.**

Learn the terminal by doing: interactive exercises for Unix commands,
keyboard shortcuts and modern CLI tools.

[English](README.md) · [Français](README.fr.md)
```

Ce bloc est une **orientation éditoriale**, pas un remplacement prêt à committer de la bannière HTML existante.

## 5. GIF et démonstrations avec CleanShot X

### Outil retenu

**CleanShot X**, déjà possédé et utilisé, est privilégié. Il permet la capture et la préparation visuelle avec options de curseur, annotations/commentaires et zoom. Il n'est **pas nécessaire d'introduire VHS ou asciinema** pour la première série de GIF.

**Alternatives différées :**

- [VHS](https://github.com/charmbracelet/vhs) : enregistrements reproductibles avec fichiers `.tape`, utiles si les démos doivent être automatisées.
- [asciinema](https://github.com/asciinema/asciinema) + [agg](https://github.com/asciinema/agg) : capture et rendu d'une session terminal.

### Captures à réaliser

| Fichier proposé | Contenu réel à capturer | Destination |
| --- | --- | --- |
| `demo-overview.gif` | Accueil TUI → choisir un chapitre → lancer une session → recevoir une correction. | **README**, immédiatement sous la bannière. |
| `demo-shortcuts.gif` | Exercice `Ctrl+A` : consigne → vraie touche → correction → exercice suivant. | Wiki : raccourcis clavier. |
| `demo-training.gif` | Réponse à une question sur une commande Unix → correction / explication → progression. | Wiki : exercices et guide utilisateur. |

### Paramètres indicatifs

- Capturer **seulement la fenêtre du terminal**, avec un thème homogène.
- Préparer un cadrage proche de **900 à 1 100 px** de large.
- Viser **12 à 15 images/s** pour un GIF quand le rendu reste lisible.
- Préférer **8 à 20 secondes** par démonstration ; éviter les longueurs inutiles.
- Afficher les touches pressées lorsqu'elles sont pédagogiquement nécessaires.
- Masquer le curseur de souris lorsqu'il ne sert pas à expliquer une interaction.
- Réserver le zoom et les annotations aux informations difficiles à percevoir.
- Chercher un poids **inférieur à ~5 Mo** pour le GIF principal (objectif de performance, à tester).
- Aucun contenu fictif présenté comme sortie du programme ; utiliser une version stable et des données de démo.
- Vérifier la lisibilité, le temps de chargement et les contrastes sur GitHub desktop et mobile.

### Emplacement des médias

```text
cli-drill/
├── README.md
├── README.fr.md
└── docs/
    └── assets/
        ├── cli-drill-hero.webp
        ├── demo-overview.gif
        ├── demo-shortcuts.gif
        └── demo-training.gif
```

Intégration possible dans un README :

```html
<p align="center">
  <img src="docs/assets/demo-overview.gif"
       alt="CLI-Drill: choose a chapter and complete a terminal exercise"
       width="820">
</p>
```

## 6. Documentation utilisateur sur GitHub Wiki

### Choix de départ

Créer un **GitHub Wiki** associé au dépôt public. L’adresse cible est celle
du [Wiki de Clisati](https://github.com/benabot/clisati/wiki).

Le wiki est facile à éditer en Markdown, accepte les images/GIF et dispose de son **propre dépôt Git**. Il convient au stade initial du projet ; son contenu ne doit pas devenir une duplication des spécifications de développement.

### Activation et travail local

1. Depuis les paramètres du dépôt : **Settings → General → Features → Wikis** (si non activé).
2. Créer la page initiale `Home` depuis l'onglet **Wiki**.
3. Créer `_Sidebar.md` pour la navigation et, si utile, `_Footer.md`.
4. Cloner le dépôt Wiki **après sa création** :

```bash
git clone https://github.com/benabot/cli-drill.wiki.git
cd cli-drill.wiki
```

5. Modifier les pages Markdown localement, puis publier avec Git après relecture.

```bash
git add .
git commit -m "docs: add user guide"
git push
```

Le dépôt wiki a un cycle de publication distinct : tenir compte de cette limite lors des changements de fonctionnalités et des releases.

### Architecture documentaire envisagée

```text
CLI-Drill Wiki
├── Home
├── Getting Started
│   ├── Installation
│   └── First Training Session
├── Learning Guide
│   ├── Unix & Shell Fundamentals
│   ├── Keyboard Shortcuts
│   ├── Modern CLI & macOS
│   ├── Exercise Types
│   └── Progress & Statistics
├── Reference
│   ├── CLI Commands
│   ├── Keyboard Controls
│   └── Troubleshooting
└── Development
    └── Contributing
```

Les noms et découpages précis restent ajustables ; ne créer les pages détaillées qu'une fois leurs comportements validés.

### Séparation des responsabilités

| Support | Fonction |
| --- | --- |
| `README.md` | Vitrine, GIF principal, installation, premier usage. |
| `README.fr.md` | Même rôle, en français. |
| GitHub Wiki | Documentation d'utilisation, tutoriels, captures, FAQ, référence CLI. |
| `docs/` dans le dépôt | Spécification, architecture, décisions, conception et documents internes versionnés avec le code. |
| `PROJECT_STATE.md`, `TODO.md`, `AGENTS.md` | État réel, backlog et consignes agents. |

Conserver les documents techniques dans le dépôt source et **les lier** depuis le wiki au lieu de les recopier.

Pour les GIF stockés dans le dépôt principal, utiliser une URL absolue vers une branche ou, mieux pour une documentation de version, vers un tag/commit stable. Exemple **uniquement après publication** du fichier sur `main` :

```markdown
![Shortcut training](https://raw.githubusercontent.com/benabot/cli-drill/main/docs/assets/demo-shortcuts.gif)
```

### Rôle du Wiki après le lancement

Le Wiki reste le point d’accès aux guides détaillés EN/FR. La présentation
sur GitHub Pages et l’éventuel site vitrine P7 renvoient vers ces guides
pour garder une seule version de la documentation utilisateur.

## 7. Visibilité du dépôt et étoiles GitHub

### Distinction essentielle

- **Découverte** : des développeurs apprennent que CLI-Drill existe.
- **Conversion** : ils comprennent la proposition de valeur, examinent le README, testent le logiciel et choisissent éventuellement de mettre une étoile.
- **Adoption** : ils continuent à l'utiliser, remontent des problèmes ou contribuent.

Le README, les GIF et la page About favorisent la **conversion**. Les communautés, les articles, les recommandations et la présence sur le Web favorisent la **découverte**. Les releases fiables et les bons exercices favorisent l'**adoption**.

### Préparer la fiche du dépôt

- **Description About** courte, compréhensible et cohérente avec la V2.
- **Topics** proposés, à sélectionner selon le contenu réel : `cli`, `terminal`, `tui`, `go`, `bubbletea`, `shell`, `unix`, `macos`, `keyboard-shortcuts`, `learning`, `developer-tools`.
- **Social Preview** statique dans la palette du projet (repère proposé : **1280 × 640 px**), différente du GIF du README.
- **Licence open source** explicitement choisie et ajoutée avant de se présenter comme projet sous une licence déterminée.
- **GitHub Actions** de test, badge CI si réellement opérationnelle.
- **Releases** publiées avec notes de version, fichiers téléchargeables et vérification d'intégrité.
- **Issues** pour les anomalies, avec indications pour les signaler et les
  reproduire. **Discussions** pour les échanges communautaires.

### Communautés à cibler après stabilisation

- **Show HN** sur Hacker News : <https://news.ycombinator.com/show>
- **r/commandline** : <https://www.reddit.com/r/commandline/>
- **r/golang** : <https://www.reddit.com/r/golang/>
- **DEV Community** : <https://dev.to/>
- **LinkedIn** : présentation technique, démonstration et retour d'expérience.

Respecter les règles de chaque communauté. Montrer une démonstration et demander des **retours d'utilisation**, plutôt que publier le même appel aux étoiles partout.

### Mesure de l'impact

Examiner **GitHub → Insights → Traffic** (fenêtre et métriques disponibles selon GitHub) : vues, visiteurs uniques, clones et provenances. Mesurer aussi les téléchargements de releases, issues utiles et retours de tests lorsqu'ils existent.

Jalons évoqués à titre **indicatif et non prédictif** :

- **25 étoiles** : premiers signaux d'intérêt.
- **100 étoiles** : objectif de visibilité initiale, avec de vrais utilisateurs.
- **500 étoiles** : jalon d'audience plus large, sans valeur garantie ni condition de réussite du logiciel.

**Critère de succès plus solide que les étoiles :** des utilisateurs qui installent CLI-Drill, terminent des séances et reviennent l'utiliser.

## 8. Simplifier l'installation et préparer la distribution

### Problème à résoudre

Le parcours historique décrit dans le README nécessite Go, Git, le clonage et une compilation (`go install ./cmd/cli-drill`). Il reste utile **pour contribuer**, mais il est trop long comme seule option d'essai du produit.

### Canaux envisagés

| Public / système | Méthode cible | Statut dans ce document |
| --- | --- | --- |
| macOS Apple Silicon (ARM64) | Binaire GitHub Release et Homebrew | **À construire / vérifier** |
| macOS Intel (AMD64) | Binaire GitHub Release et Homebrew | **À construire / vérifier** |
| Linux AMD64 | Archive GitHub Release ; paquet `.deb` | **À construire / vérifier** |
| Linux ARM64 | Archive ; `.deb` éventuel | **À prioriser ensuite** dans le cadrage de novembre. La [décision du 10 décembre 2026](#distribution-retenue-pour-clisati) inclut désormais Linux ARM64 dans la première diffusion. |
| Développeur Go | `go install` distant | **À vérifier sur le module réel** |
| Fedora/RHEL | Paquet `.rpm` | **Plus tard** |
| Debian/Ubuntu, installation par nom | Dépôt APT signé ou inclusion dans les dépôts | **Plus tard** |

### Commandes cibles (non garanties aujourd'hui)

**Homebrew avec tap et formule**, si ce mode est retenu :

```bash
brew install benabot/tap/cli-drill
```

Alternative **Homebrew Cask**, si la filière de publication choisie le nécessite :

```bash
brew install --cask benabot/tap/cli-drill
```

Ces deux formes correspondent à des stratégies distinctes. **Vérifier au moment de l'implémentation** les recommandations et possibilités de GoReleaser/Homebrew, puis n'en documenter qu'une comme méthode officielle.

**Linux avec un `.deb` téléchargé depuis une release** (nom fictif illustratif) :

```bash
sudo apt install ./cli-drill_VERSION_amd64.deb
```

Ceci **n'équivaut pas** à `sudo apt install cli-drill`. Cette dernière commande implique un dépôt APT configuré, signé et maintenu, ou la présence du paquet dans une distribution.

**Go, si les préconditions du module sont remplies :**

```bash
go install github.com/benabot/cli-drill/cmd/cli-drill@latest
```

### Outil d'automatisation envisagé : GoReleaser

Documentation : <https://goreleaser.com/>

Chaîne envisagée en novembre. Le tag `v0.1.0` du schéma était un exemple
historique. Le [versionnement P5.0](DECISIONS.md#decision-p50-versionnement)
fixe la première stable à `v1.0.0`.
Le [cycle complété en P5.1](DECISIONS.md#cycle-v1) impose la candidate
`v1.0.0-rc.1` en amont et réserve l’actualisation du tap stable au
déclenchement stable.

```text
Tag Git validé (ex. v0.1.0)
           |
           v
GitHub Actions : tests et vérifications
           |
           v
       GoReleaser
           |
           +--> Exécutables macOS/Linux (ARM64/AMD64)
           +--> Archives téléchargeables
           +--> Checksums SHA-256
           +--> GitHub Releases + notes
           +--> Paquets .deb (.rpm plus tard)
           +--> Actualisation Homebrew, selon méthode retenue
```

Fichiers pressentis : `.goreleaser.yaml`, `.github/workflows/release.yml`, et, pour un tap, une formule ou un Cask dans `benabot/homebrew-tap`.

GoReleaser doit être évalué avec la **version et la configuration réellement utilisées** ; ne pas supposer qu'il gère automatiquement toutes les étapes sans configuration, secrets et droits GitHub appropriés.

### Validation de release et sécurité

- Mettre en œuvre la [licence MIT choisie](#distribution-retenue-pour-clisati).
- Compiler à partir d'un **tag Git immuable/validé**, pas d'un état local arbitraire.
- Lancer les tests Go et les vérifications statiques avant publication.
- Vérifier les versions et systèmes réellement supportés.
- Publier des **checksums** et, si possible, établir une provenance vérifiable des artefacts.
- Contrôler les permissions des workflows et des éventuels secrets du tap.
- Tester installation, exécution de `cli-drill --help`, ouverture de la TUI, mise à jour et désinstallation.
- Ne pas annoncer macOS ou Linux « supporté » sans validation correspondante.

### Ce qui n'est pas prioritaire

- Image disque `.dmg` : différée. Le `.pkg` universel est retenu pour P5.
- Script `curl | sh` présenté comme voie principale : à éviter ; un script exigerait une attention supplémentaire aux checksums, plateformes, chemins et erreurs.
- Dépôt APT signé, paquets RPM et soumission à `homebrew/core` : à étudier **après** l'existence d'une distribution fiable et demandée.

## 9. Backlog proposé pour une future roadmap

> **Aucun élément ci-dessous n'est marqué « terminé ».** Les cases signalent des propositions à évaluer lorsque la V2 est prête, non des tâches dont l'exécution a été autorisée maintenant.

### Phase A — Prérequis produit et cohérence (bloquant avant promotion)

- [ ] Vérifier le périmètre **réel** de CLI-Drill V2 à partir du code, des tests et des spécifications à jour.
- [ ] Stabiliser les parcours TUI/CLI, la correction des réponses et la persistance de progression.
- [ ] Valider un premier lancement utilisable sans configuration.
- [ ] Vérifier les parcours de raccourcis réels, l'arrêt propre et le comportement hors ligne.
- [ ] Supprimer du futur README les références aux commandes et fonctionnalités abandonnées.
- [ ] Intégrer la licence MIT déjà choisie et les notices tierces nécessaires.

### Phase B — Expérience GitHub et README (P0 lancement)

- [ ] Produire `README.md` anglais, clair et condensé.
- [ ] Produire `README.fr.md` et les liens entre langues.
- [ ] Conserver `docs/assets/cli-drill-hero.webp` et la palette actuelle.
- [ ] Rédiger les rubriques Why, Features, Quick Start, Learning Paths et Project Status.
- [ ] Vérifier chaque exemple de commande, lien et capture sur la release cible.
- [ ] Ajouter seulement les badges justifiés (version, Go, CI, licence, plateforme si pertinente).
- [ ] Configurer About, Topics et Social Preview.
- [ ] Préparer le [site officiel GitHub Pages](#presence-publique-p6-p7)
  complet, bilingue, accessible et écoconçu.

### Phase C — Démonstrations visuelles (P0 lancement)

- [ ] Capturer `demo-overview.gif` avec **CleanShot X**.
- [ ] Capturer `demo-shortcuts.gif` avec la visualisation des touches.
- [ ] Capturer `demo-training.gif` avec une correction authentique.
- [ ] Optimiser poids, lisibilité et durée des GIF.
- [ ] Intégrer **un** GIF principal au README et les autres dans la documentation.

### Phase D — Distribution (P0/P1 lancement)

- [ ] Vérifier les cibles Go/macOS/Linux et les modes de compilation.
- [ ] Mettre en place GoReleaser et GitHub Actions pour des releases testées.
- [ ] Publier archives macOS ARM64/AMD64 et Linux AMD64, puis ARM64 si validé.
- [ ] Publier checksums et notes de version.
- [ ] Choisir formule **ou** Cask Homebrew, puis créer `benabot/homebrew-tap` si nécessaire.
- [ ] Tester installation, upgrade et désinstallation Homebrew sur les architectures prises en charge.
- [ ] Produire des `.deb` et tester l'installation locale `apt install ./…` (P1).
- [ ] Vérifier l'installation distante `go install ...@latest` (P1).

### Phase E — Documentation utilisateur (P1, après stabilisation des parcours)

- [ ] Activer le Wiki GitHub et créer la page `Home`.
- [ ] Créer `_Sidebar.md` et la navigation de base.
- [ ] Documenter Installation, First Training Session, Keyboard Shortcuts, CLI Commands, Exercise Types, Progress et Troubleshooting.
- [ ] Relier les GIF du dépôt sans duplication inutile.
- [ ] Ajouter liens vers `docs/`, `PROJECT_STATE.md` et contribution ; pas de copie des spécifications.
- [ ] Définir comment synchroniser les mises à jour du wiki avec chaque release.

### Phase F — Lancement et retours (P1 après release stable)

- [ ] Préparer une courte présentation avec un GIF et un exemple d'usage concret.
- [ ] Présenter CLI-Drill à des développeurs testeurs et recueillir les problèmes rencontrés.
- [ ] Publier dans quelques communautés pertinentes en respectant leurs règles.
- [ ] Suivre GitHub Traffic, téléchargements, remontées d'issues et retours qualitatifs.
- [ ] Améliorer le produit à partir de l'usage réel avant d'amplifier la communication.

### Phase G — Plus tard (non bloquant)

- [ ] Paquets RPM.
- [ ] Dépôt APT signé / éventuelle distribution officielle.
- [ ] Demande d'intégration à `homebrew/core` si les critères sont réunis.
- [ ] Captures VHS automatisées si l'entretien manuel des GIF devient coûteux.
- [ ] Examiner le site vitrine P7 si un besoin apparaît après la première release.

## 10. Dépendances et ordre recommandé

```text
V2 stable et vérifiée
      |
      +--> Définition du message et des commandes publiques
      |        |
      |        +--> README EN / FR
      |        +--> GIF CleanShot X
      |        +--> GitHub Pages et Wiki utilisateur EN / FR
      |
      +--> Tests et choix de licence
               |
               +--> GoReleaser + GitHub Releases
                         |
                         +--> Homebrew
                         +--> .deb (ensuite)

README et Pages + démonstrations + installation simple + release stable
      |
      +--> Communication publique et mesure des retours
```

Les phases de rédaction, de capture et d'outillage peuvent se préparer en parallèle, mais **ne doivent pas être publiées comme fonctionnelles avant validation**.

## 11. Critères d'acceptation proposés pour « prêt à promouvoir »

- [ ] Un nouvel utilisateur comprend **ce que fait CLI-Drill en 30 secondes** sur GitHub.
- [ ] Le README affiche une **démonstration réelle** et des fonctionnalités présentes dans la version disponible.
- [ ] Le premier entraînement peut être lancé sans éditer de fichier de configuration.
- [ ] Les exemples d'installation ne nécessitent pas de compilation pour les plateformes annoncées « faciles à installer ».
- [ ] Les tests et la validation des releases sont reproductibles.
- [ ] Les systèmes/architectures annoncés ont été testés.
- [ ] La prérelease `v1.0.0-rc.1` a été publiée et les binaires, archives,
  installateurs et canaux de distribution effectifs ont été qualifiés.
- [ ] [P5.1.1](../TODO.md#p511-shell-independence) est validée avant la première
  release publique. Les prérequis, la compatibilité publiée et les
  limites correspondent aux preuves obtenues sur les artefacts distribués.
- [ ] Une licence claire et des informations de contribution sont présentes.
- [ ] Le Wiki EN/FR reflète le comportement de la release et le README.
- [ ] Le site officiel GitHub Pages couvre les contenus prévus en EN/FR
  et répond aux objectifs d’accessibilité et d’écoconception. Les liens
  vers le Wiki, les Releases et les contributions sont vérifiés.
  Les Issues et Discussions couvrent leurs usages respectifs.
- [ ] Le dépôt a une description About, des Topics et un aperçu social pertinents.
- [ ] Les nouvelles fonctionnalités annoncées disposent d'une note de version et d'une documentation actualisée.

## 12. Arbitrages et questions à trancher ultérieurement

Les questions ci-dessous proviennent du cadrage de novembre. Pour les canaux
publics et les langues de la documentation, appliquer la
[décision du 10 décembre](#presence-publique-p6-p7).

1. **Licence** : laquelle convient au projet et à la stratégie de distribution ?
2. **Langues de l'interface** : le snapshot du README mentionne des menus anglais/français et des leçons françaises ; quelle politique adopter avant de promouvoir le projet à l'international ?
3. **Version minimale / plateformes** : quels systèmes et architectures sont effectivement testés et supportés ?
4. **Homebrew** : tap et formule, ou tap et Cask, selon l'état de l'écosystème lors de l'implémentation ?
5. **Média** : quel parcours capture le mieux la différence entre CLI-Drill et un simple quiz ?
6. **Wiki** : documentation anglaise uniquement au lancement ou traduction de quelques pages principales ?
7. **Métriques** : quels retours utilisateurs permettent d'évaluer l'utilité réelle au-delà des étoiles ?
8. **Release** : quels contrôles de sécurité/qualité devront bloquer la publication ?

## 13. Ressources et liens pratiques

- Dépôt officiel : <https://github.com/benabot/clisati>
- GitHub Wiki cible : <https://github.com/benabot/clisati/wiki>
- GitHub Help — Wikis : <https://docs.github.com/en/communities/documenting-your-project-with-wikis>
- GitHub Help — READMEs : <https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes>
- GitHub Help — Releases : <https://docs.github.com/en/repositories/releasing-projects-on-github>
- GoReleaser : <https://goreleaser.com/>
- Homebrew : <https://docs.brew.sh/>
- VHS : <https://github.com/charmbracelet/vhs>
- asciinema : <https://github.com/asciinema/asciinema>
- agg : <https://github.com/asciinema/agg>
- Gum : <https://github.com/charmbracelet/gum>
- zoxide : <https://github.com/ajeetdsouza/zoxide>
- Awesome README : <https://github.com/matiassingers/awesome-readme>

---

## Note d'utilisation dans la roadmap

Ce document doit être **fusionné sélectivement** dans le backlog existant une fois la V2 stabilisée. Les propositions sont à confronter à `AGENTS.md`, `SPEC.md`, `ARCHITECTURE.md`, `DECISIONS.md`, `PROJECT_STATE.md`, `TODO.md` et au code sur la branche de référence. Ne pas déclarer une tâche terminée sur la seule base de cette synthèse, ne pas remplacer les décisions historiques, et ne pas mettre en œuvre les phases de diffusion sans validation humaine.

**Résumé de la décision proposée :** privilégier la qualité d'utilisation, puis un **README inspiré de Gum et zoxide**, des **GIF réalisés avec CleanShot X**, un **GitHub Wiki simple**, une **distribution automatisée par GitHub Releases/GoReleaser/Homebrew**, des **paquets Debian ensuite**, et enfin une **promotion ciblée** auprès de communautés de développeurs.
