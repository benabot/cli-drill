# S3 — Sécurisation du collage terminal

Correctif local du 10 décembre 2026 sur `fix/clipboard-safety`, depuis
`c4f01350e408201a23319ba825f3e0acc589d477`. S2 est intégré et publié sur
`dev` à cette base. Le mainteneur a accepté S3 et l’a intégré dans `dev` à `e03e9e2`.

Les mesures de réception décrites ici sont celles de S3. Le
[rapport S4](INPUT_DIAGNOSTICS_SAFETY.md) actualise le cadrage en amont
de Bubble Tea, les limites de la saisie ordinaire et les délais de collage.

## APP-02 · Cause et parcours

La TUI déclenchait deux commandes asynchrones susceptibles de lire le
presse-papiers du système avec les droits de l’utilisateur. Le backend
`atotto/clipboard` v0.1.4 utilise `pbpaste` sur macOS. Selon l’environnement,
il utilise un utilitaire Wayland, X11, Termux ou WSL sur les Unix pris en
charge. La lecture dépendait d’un exécutable résolu dans `PATH` et de son
délai de réponse. Le texte arrivait après l’interaction qui l’avait demandé.
[Backend macOS](https://raw.githubusercontent.com/atotto/clipboard/v0.1.4/clipboard_darwin.go)
· [Backend Unix](https://raw.githubusercontent.com/atotto/clipboard/v0.1.4/clipboard_unix.go).

| Parcours | Base S2 | Après S3 |
| --- | --- | --- |
| Réponse textuelle TUI | Ctrl+V retourne `pasteTrainingAnswer`, qui appelle `clipboard.ReadAll` et renvoie `trainingPasteMsg`. | Commande, message et appel supprimés. Le collage encadré insère du texte après validation. |
| Filtre de chapitres actif | `list.Update` délègue à `textinput.Update`. Le binding par défaut retourne la commande `textinput.Paste`, qui appelle `clipboard.ReadAll`. | Le binding est désactivé à la création. Le collage encadré met à jour la requête et recalcule les résultats. |
| Accueil, préférences, navigation, bilan et QCM | La réponse n’est pas éditable. Les listes d’accueil et de préférences contenaient un champ Bubbles avec le binding par défaut, alors que le filtrage y était désactivé. | Les bindings de ces champs sont désactivés aussi. Les collages livrés à ces écrans sont ignorés avec un rappel. |
| Langue et retour de capture | La langue actualise les widgets en place. Le retour de capture relance la TUI et recrée les widgets avec leurs valeurs par défaut. | Les mêmes constructeurs désactivent le binding lors d’une nouvelle TUI. Un changement de langue conserve la configuration des widgets. |
| Capture et CLI textuelle | Lecture des octets ou des lignes fournis sur l’entrée. | La capture rejette les trames de collage. Ctrl+V reste une touche capturable. La CLI textuelle conserve sa lecture par ligne. |

Le code applicatif n’importe plus `atotto/clipboard` et aucun chemin de
collage applicatif n’appelle un utilitaire externe. `go mod tidy` sous
Go 1.23.0 a déplacé v0.1.4 vers les dépendances indirectes. `go mod why -m`,
`go mod graph` et `go list -deps` confirment sa présence via
`bubbles/textinput` v0.21.0. Sur les Unix concernés, l’initialisation
transitive peut encore rechercher des noms d’utilitaires dans `PATH`.
Cette recherche ne lance aucun utilitaire. Le package `textarea` de Bubbles
ne figure pas dans les dépendances compilées de la commande.
[Textinput v0.21.0](https://raw.githubusercontent.com/charmbracelet/bubbles/v0.21.0/textinput/textinput.go)
· [List v0.21.0](https://raw.githubusercontent.com/charmbracelet/bubbles/v0.21.0/list/list.go).

## Contrat TUI

- Utiliser l’action de collage du terminal, par exemple Cmd+V sur macOS
  ou Ctrl+Maj+V dans GNOME Terminal. Quand le terminal transmet la touche
  Ctrl+V elle-même à la TUI, la réponse et le filtre affichent un rappel.
  [Ghostty](https://ghostty.org/docs/config/keybind/reference#paste_from_clipboard)
  · [GNOME Terminal](https://help.gnome.org/gnome-terminal/txt-copy-paste.html).
- Le texte est inséré au curseur dans une réponse ouverte ou dans le filtre
  actif. Unicode, accents, guillemets, pipes, opérateurs et espaces sont
  conservés. Bubbles transforme une tabulation en une espace. Un collage
  vide conserve le brouillon. Une touche Entrée séparée valide la réponse
  ou applique le filtre. Les commandes pédagogiques restent comparées comme
  du texte.
- Les retours chariot, sauts de ligne et séparateurs de ligne ou de paragraphe
  Unicode sont refusés. Les autres contrôles C0/C1, DEL et les contrôles
  bidirectionnels sont refusés, à l’exception de la tabulation pour C0.
  Un refus conserve le brouillon, le curseur, les compteurs et les fichiers.
  Dans une réponse, une édition du brouillon lève le refus avant validation.
- Les collages signalés sont ignorés dans les QCM, l’accueil, les préférences,
  les écrans de navigation et après une publication de progression incertaine
  dans la réponse. Le blocage S2 des soumissions et du passage en capture
  demeure. Le filtre reste disponible. Un collage dans le filtre peut
  recalculer la liste et sa sélection visible. Il ne valide aucun chapitre.

## Taille et durée

| Champ | Runes | Octets UTF-8 |
| --- | ---: | ---: |
| Réponse textuelle | 1 024 | 2 048 |
| Filtre de chapitres | 128 | 256 |

Les limites s’appliquent à l’insertion entière, texte déjà présent compris.
Dans le corpus bilingue de 13 chapitres et 446 exercices, la réponse
textuelle principale ou acceptée la plus longue mesure 98 runes et
98 octets au maximum. Le titre de chapitre le plus long mesure au maximum
37 runes et 37 octets. Les plafonds laissent de la place aux commandes
composées et aux recherches par plusieurs mots. Un collage dépassant un
plafond est refusé en entier. La saisie au clavier garde ses règles.

Les plafonds portent sur les runes effectivement livrées par `KeyMsg.Paste`
et leur représentation UTF-8, hors marqueurs. Ils ne mesurent ni les octets
bruts reçus, ni la capacité mémoire des slices. Bubble Tea lit par blocs de
256 octets dans `readAnsiInputs`. Une fois le début reconnu,
`detectBracketedPaste` cherche la fin. Tant qu’elle manque, les octets sont
accumulés, recopiés et examinés de nouveau. À la fin, Bubble Tea construit
les runes et omet celles décodées comme `RuneError`. La limite S3 intervient
après cette étape. Elle ne borne ni la mémoire, ni le temps de réception.
Avec un marqueur d’ouverture fragmenté, Bubble Tea peut aussi perdre le
cadrage avant de livrer des touches ordinaires. La preuve PTY S3 concerne
une ouverture reconnue, suivie d’un contenu et d’une fin fragmentés.
[Lecture ANSI v1.3.4](https://raw.githubusercontent.com/charmbracelet/bubbletea/v1.3.4/key.go)
· [Détection de trame v1.3.4](https://raw.githubusercontent.com/charmbracelet/bubbletea/v1.3.4/key_sequences.go).

Une limite sur le flux entier bloquerait aussi les touches ordinaires.
Une garde en amont doit conserver les fragments du marqueur, écarter ou
drainer la trame hors limite, puis préserver l’annulation de la lecture et
le passage de la TUI à la capture. Interposer une lecture bloquante après
le contrôle de disponibilité peut compromettre cette annulation. Le
cadrage, les bornes en mémoire et en durée et la lecture par ligne en CLI
restent à traiter en S4 (APP-03). La suppression du processus externe
retire son attente. Le terminal peut encore mettre du temps à transmettre
une trame ou omettre sa fin.

## Capture dédiée

Sur Unix avec sortie terminal et hors `TERM=dumb`, chaque lecture brute
demande le mode de collage encadré (DEC 2004) et le désactive au retour.
Cela suppose le mode désactivé à l’entrée du parcours. Les déférés
restaurent aussi l’état du terminal après lecture, erreur et signal traité.
Le délai de 50 ms distingue toujours Échap seul du début d’une séquence.
Une fois CSI reconnu, un préfixe compatible avec une ouverture de collage
dispose d’une seconde entre octets. Si ce préfixe expire, la capture s’arrête.

Après une ouverture complète, `discardCapturePaste` ne garde qu’un indice
de reconnaissance de la fin. Elle consomme le flux en mémoire constante,
y compris les collages volumineux, vides ou multilignes. Une pause entre
deux octets ne termine plus la lecture. Les octets de la trame ne deviennent
ni des raccourcis ni des actions de navigation. Un EOF ou une erreur arrête
le parcours. Un signal système traité reste opérant pendant la réception.
Sans fin de trame ni signal, la lecture reste en attente. Ctrl+C reçu comme
octet à l’intérieur de la trame fait partie du texte ignoré.

Les terminaux qui transmettent le collage comme des touches ordinaires
ne permettent pas de le distinguer d’une saisie clavier. Les marqueurs
dépendent du terminal et du transport. Un Échap isolé garde son sens
habituel. [Protocole xterm](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html#h2-Bracketed-Paste-Mode).

## Vérification

| Contrôle | Résultat |
| --- | --- |
| RED sur `c4f0135` | Le binaire exécuté sous PTY déclenche la sentinelle `pbpaste` dans la réponse et le filtre. Les essais Go montrent l’insertion indue de contrôles, le dépassement de taille, le collage après publication incertaine et la confusion de la capture après fragmentation ou interruption. |
| GREEN sur le correctif | Les sentinelles restent silencieuses. Le PTY exécute les commandes effectivement retournées par Bubble Tea. Les essais couvrent le filtre, l’accueil, les préférences, la navigation, la langue et le retour de capture. Les tests Go couvrent aussi le QCM, les caractères et tailles, les bindings, le collage en publication incertaine et la touche Ctrl+V réelle. |
| macOS ARM64, Go 1.27.5 | `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go vet ./...`, `go build -mod=readonly ./...` et `go mod verify` réussis. Les suites incluent les non-régressions de stockage et de localisation. |
| Binaire temporaire et PTY | HOME, XDG et PATH isolés. Campagne EN/FR réussie avec collage natif encadré, fragmentation, refus sans tentative et restauration de la TUI et de la capture. La progression et les préférences sont synthétiques. |
| Compatibilité | Build et suite Go complète réussis avec Go 1.23.0 sur macOS ARM64. Builds croisés Go 1.27.5 réussis sur macOS AMD64, Linux ARM64/AMD64, FreeBSD, OpenBSD, NetBSD et DragonFly AMD64, ainsi que Windows AMD64 pour le contrôle de compilation. Windows reste hors du périmètre de diffusion. |
| `govulncheck` v1.10.0, Go 1.27.5 | Aucun symbole vulnérable signalé sur macOS. L’alerte de module [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024) concerne Windows et reste visible. |
| `gosec` v2.30.0 et Staticcheck 2026.2.2 | Mêmes quatre alertes gosec depuis la base (G115 sur le descripteur, G602 sur un index déjà borné, deux G103 pour Darwin). Mêmes trois alertes Staticcheck (deux ST1005 et une SA1019 sur la détection d’ACL Darwin). Aucun masquage ajouté. |
| Diff et documentation | Aucun fichier Go à reformater, `git diff --check HEAD` réussi, liens locaux ajoutés ou modifiés vérifiés. |

Context7 a fourni une orientation API. Ses réponses mêlaient des versions,
dont des exemples v2. La revue différentielle s’appuie sur les sources des
versions épinglées, le protocole xterm et les essais du binaire. Les limites
de S1/S2, les alertes historiques de chaîne Go et la qualification native
Linux/BSD restent consignées dans le [bilan de sécurité](SECURITY_AUDIT.md)
et le [rapport S2](STORAGE_WRITE_SAFETY.md).

**Verdict d’acceptation.** APP-02 est corrigé. Le mainteneur valide les
preuves RED → GREEN et le collage natif sous PTY sur macOS ARM64. Il accepte
la dépendance transitive `atotto/clipboard`. La recette physique Ghostty
est facultative et n’a pas été réalisée.

La fragmentation de l’ouverture du collage encadré et les bornes de
mémoire et de durée de réception en amont de Bubble Tea sont reportées
à S4 (APP-03). S4 est la prochaine mission après intégration de S3.

Message de commit retenu
`fix(clipboard): use native terminal paste and disable external clipboard access`.

## Recette Ghostty facultative · moins de dix minutes

Depuis la racine du dépôt, ouvrir une séance isolée dans Ghostty.
Employer uniquement du texte synthétique.

```sh
s3_test_dir=$(mktemp -d)
go build -mod=readonly -o "$s3_test_dir/cli-drill" ./cmd/cli-drill
HOME="$s3_test_dir" XDG_DATA_HOME="$s3_test_dir/data" XDG_CONFIG_HOME="$s3_test_dir/config" \
  "$s3_test_dir/cli-drill" --progress "$s3_test_dir/progress.json"
```

1. Dans **Commencer**, coller `pwd` avec Cmd+V. Le brouillon apparaît.
   Le premier résultat arrive après Entrée.
2. À l’exercice suivant, coller deux lignes. Le diagnostic s’affiche et
   le brouillon reste intact, y compris si Entrée est pressée.
3. Dans **Parcourir les chapitres**, ouvrir le filtre avec `/` et coller
   `00-premiers-pas`. Les résultats se filtrent. Entrée applique le filtre.
4. Dans **Raccourcis clavier**, coller un mot. La capture attend toujours
   la touche demandée. Presser cette touche, puis quitter avec Échap.
   Le retour à l’accueil conserve la seule tentative réellement saisie.
