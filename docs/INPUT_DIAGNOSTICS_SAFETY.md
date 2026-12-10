# S4 — Robustesse des entrées et sécurisation des diagnostics

Correctif local du 10 décembre 2026 sur `fix/input-diagnostics-safety`,
depuis `e03e9e26b8bae2b0bd153f3d3beb58260c94646e`. `dev` et la référence
locale `origin/dev` pointent sur ce commit d’intégration de S3. Le
mainteneur accepte S4 pour intégration dans `dev`.
[Décision d’acceptation](DECISIONS.md#acceptation-s4).

## APP-03 — Frontières d’entrée

| Parcours | Mesure |
| --- | --- |
| Réponse textuelle TUI | 1 024 runes et 2 048 octets UTF-8. Les limites s’appliquent à l’insertion entière, brouillon compris, au clavier comme au collage. |
| Filtre actif TUI | 128 runes et 256 octets UTF-8. Le widget Bubbles dispose du même plafond en runes afin d’éviter la troncature silencieuse à son ancienne limite de 64. |
| Réception TUI Unix | Le lecteur réassemble l’ouverture encadrée avant de la remettre à Bubble Tea v1.3.4. Il conserve au plus 2 048 octets de contenu et une fermeture partielle. Il refuse les séquences UTF-8 invalides avant que Bubble Tea puisse en supprimer des octets. |
| CLI textuelle | 1 024 runes et 2 048 octets par réponse ou action de lot, hors fin de ligne. Une ligne trop longue est écartée en entier avec une mémoire bornée. Un collage reconnu est écarté jusqu’à sa fermeture, même s’il contient des fins de ligne. |
| Capture réelle Unix | La capture ignore les collages encadrés en mémoire constante. Elle borne aussi les séquences de contrôle à 4 096 octets par segment analysé et limite leur réception dans le temps. |

La TUI attend jusqu’à 50 ms pour distinguer Échap seul du début d’une
séquence. Une ouverture de collage identifiable dispose d’une seconde
pour se compléter. La réception complète dispose de trois secondes
depuis le premier Échap. La capture conserve la distinction Échap/touche
et applique elle aussi un délai total de trois secondes. La CLI
textuelle démarre ce délai quand elle reconnaît une ouverture. Sur Unix,
elle borne l’attente de données supplémentaires sur un descripteur réel
de type `*os.File`. Une saisie ordinaire peut attendre indéfiniment.

Le modèle TUI reçoit un refus de taille dès que la trame trop longue
se ferme dans le délai. Si le délai expire avant la fin, il affiche
le refus et ignore la suite jusqu’au marqueur de fermeture. Les octets
écartés ne sont jamais livrés comme touches de navigation, soumissions
ou captures. Une réponse refusée conserve le brouillon, le curseur,
les compteurs et les fichiers. Une édition du brouillon autorise ensuite
une nouvelle soumission. La CLI textuelle et la capture cessent le
parcours quand une trame déjà reconnue reste ouverte après le délai
ou rencontre une fin de flux.

Bubble Tea conserve ses événements clavier, le rendu et le mode de
collage encadré. Le lecteur Unix gère le mode brut, arrête la lecture
avant de restaurer le terminal et rend le descripteur à l’application
avant la capture dédiée. Les champs Bubbles continuent à désactiver le
collage externe de S3. Les commandes pédagogiques restent comparées comme
du texte. Les protections de stockage et de reset S1/S2 continuent à
s’appliquer aux soumissions.

## APP-05 — Diagnostics

Les diagnostics CLI et TUI échappent les contrôles C0/C1, DEL, les
contrôles bidirectionnels, les séparateurs Unicode de ligne et de
paragraphe et les octets UTF-8 invalides des valeurs dynamiques.
Les caractères imprimables, dont les accents, restent lisibles. Les
chemins et les identifiants locaux affichés entre guillemets utilisent
leur représentation échappée. Le texte final peut recevoir les styles
ANSI de l’application. Les causes techniques restent disponibles au
code appelant et les diagnostics conservent leur localisation EN/FR.

La complétion intégrée de Cobra écrit certains diagnostics directement
sur stderr. Le contrôle des arguments intervient avant ce traitement.
Les valeurs refusées par le stockage produisent une catégorie de refus
et, si utile, un chemin échappé. Le contenu des fichiers étrangers et
les détails de leur parseur restent hors du diagnostic.

## Limites et alternatives

Le mainteneur accepte explicitement les limites résiduelles du collage
terminal décrites ci-dessous.

- La garantie porte sur les trames de collage correctement délimitées.
  Au-delà de 50 ms entre Échap et le caractère suivant, Échap est traité
  comme une touche. Le premier marqueur de fin ferme la trame. Le
  protocole ne distingue pas un marqueur littéral dans le contenu.
  Une rafale sans marqueurs peut encore être interprétée comme des
  touches ou des lignes distinctes. En mode canonique, la CLI reçoit
  les octets après traitement par la discipline du terminal.
- Sur la TUI, la protection du brouillon après expiration suppose
  d’ignorer les touches jusqu’à la fermeture du cadre. Un signal pris
  en charge peut arrêter le programme pendant cette attente. Si le
  flux s’arrête au milieu d’un cadre, le programme ferme la TUI et
  signale l’interruption. Le processus ne contrôle pas les octets que
  le terminal pourrait livrer après la fin de la CLI ou de la capture.
- Sur une CLI alimentée par un `io.Reader` arbitraire, le délai est
  vérifié entre les lectures. Un appel de lecture bloquant dépend
  du lecteur fourni par l’appelant. La réception TUI avant Bubble Tea
  est protégée sur les TTY Unix. Les autres plateformes conservent
  le lecteur Bubble Tea et les limites au niveau des champs.
- Un parseur VT complet sous contrôle de l’application donnerait accès
  à davantage de frontières de séquence. Une montée de version de
  Bubble Tea pourrait aussi remplacer l’adaptateur si sa réception
  expose les mêmes garanties. Ces pistes nécessiteraient de requalifier
  les touches, le cycle du terminal et les intégrations Bubbles.
- La preuve PTY est native sur macOS ARM64. Les compilations Linux et
  FreeBSD amd64 vérifient la construction. La validation native sur ces
  systèmes, la recette physique Ghostty et un nouvel audit des scanners
  relèvent d’autres contrôles.

## Validations locales

Le mainteneur accepte les validations automatisées consignées ici.
La validation native est limitée à macOS ARM64.

Les essais ont utilisé des données synthétiques et HOME/XDG isolés.
La configuration Go conserve `go 1.23.0` et les dépendances épinglées.
Context7 a confirmé l’interface publique de `WithInput`. Les détails
du lecteur ont été vérifiés dans la source locale épinglée à v1.3.4.

| Contrôle | Résultat |
| --- | --- |
| TDD et tests ciblés | RED → GREEN sur les limites des lignes et du filtre, les contrôles des diagnostics, la complétion Cobra, le texte UTF-8 fragmenté, les trames TUI et l’interruption d’un collage CLI sous PTY. Les tests existants couvrent notamment les réponses légitimes et les refus S1/S2/S3. |
| `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...` et `go build -mod=readonly ./...` | Réussis avec Go 1.27.5 sur macOS ARM64. |
| `GOTOOLCHAIN=go1.23.0` | Suite complète `go test -count=1 ./...` et `go build -mod=readonly ./...` réussis sur macOS ARM64. |
| Campagne PTY réelle du binaire | Réussie avec `testdata/capture_pty.py`. Elle couvre notamment l’ouverture fragmentée, les collages trop longs et hors délai, la reprise après une fermeture tardive, la restauration du terminal, les raccourcis authentiques et les sentinelles de presse-papiers. |
| Fuzzing ciblé `FuzzPasteInput` | 8 604 exécutions, campagne de six secondes avec deux workers, aucun échec. |
| Builds croisés `linux/amd64` et `freebsd/amd64` | Réussis avec `go build -mod=readonly ./...`. |
| Formatage Go, `git diff --check HEAD` et liens locaux modifiés | Contrôlés. |

**Verdict accepté.** APP-03 est corrigé dans le périmètre retenu et APP-05
sur les parcours examinés. L’intégration de S4 dans `dev` clôturera le
chantier de sécurité applicative S1 à S4.

La prochaine mission est P4.3.1, consacrée au cadrage Clisati, à la
disponibilité du nom, aux chemins XDG et aux permissions, dont APP-06.
Les réserves de portabilité, les validations natives complémentaires
et la sécurité de distribution restent planifiées en P5. Un seul audit
différentiel final reste prévu avant publication.

Message de commit retenu
`fix(security): bound terminal inputs and sanitize diagnostics`.
