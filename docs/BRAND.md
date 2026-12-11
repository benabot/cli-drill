# Identité visuelle de Clisati

Le symbole terminal repose sur trois couches cyan, menthe et fuchsia qui
évoquent les trois niveaux d’apprentissage. Le mot-symbole **CLISATI** est
angulaire et incliné. D’après le `BRAND.md` du kit original du 11 décembre
2026, le symbole a été reconstruit à partir du visuel approuvé. Le lettrage
a été vectorisé depuis le raster validé, sans substitution par une police.
Le slogan a été composé en DejaVu Sans Mono puis converti en tracés.
[Notices tierces](../THIRD_PARTY_NOTICES.md#dejavu-sans-mono--slogan-vectorisé).

- Slogan principal **Make your terminal second nature.**
- Slogan secondaire **Learn the terminal by doing.**

## Choisir une ressource

Les exports fournis sont dans [`docs/assets/brand/`](assets/brand/).

| Usage | Ressources |
| --- | --- |
| Logo principal, symbole et lettrage seuls, sur fond sombre | [Logo principal SVG](assets/brand/clisati-logo-dark.svg) |
| Symbole terminal seul pour les petits formats | [Symbole SVG](assets/brand/clisati-symbol-dark.svg) |
| Logo avec slogan principal et accents de terminal | [Composition sur fond sombre](assets/brand/clisati-lockup-dark.svg) · [Composition sur fond clair](assets/brand/clisati-lockup-light.svg) |
| Composition monochrome | [Claire sur fond sombre](assets/brand/clisati-lockup-mono-dark.svg) · [Sombre sur fond clair](assets/brand/clisati-lockup-mono-light.svg) |
| Signature web horizontale compacte sur fond sombre | [Signature web SVG](assets/brand/clisati-web-dark.svg) |
| Bannière README avec fond intégré, 1280 × 420 | [Version sombre](assets/brand/clisati-readme-dark.svg) · [Version claire et de repli](assets/brand/clisati-readme-light.svg) |
| GitHub Social Preview, image 1280 × 640 | [Social Preview PNG](assets/brand/clisati-social-dark.png) |
| Avatar carré lorsque le canal le permet | [Avatar PNG 512 × 512](assets/brand/clisati-avatar.png) |
| Favicon pour GitHub Pages et la vitrine Nuxt/Netlify | [Favicon ICO](assets/brand/favicon.ico) |
| Source de l’icône du futur installateur macOS | [Symbole vectoriel transparent](assets/brand/clisati-symbol-dark.svg) |
| Bannière texte et référence de couleurs | [Slant Spectrum ASCII](assets/brand/clisati-ascii.txt) · [Palette JSON](assets/brand/palette.json) |

Les variantes `dark` visent un fond sombre et les variantes `light` un fond
clair. Les SVG du logo, des compositions, du symbole et de la signature web
sont transparents. Les neuf SVG utilisent des tracés autonomes, sans script,
image incorporée, ressource distante ou police externe. Le Social Preview et
l’avatar sont disponibles en PNG. L’installateur pourra exporter son format
d’icône à partir du maître vectoriel à l’étape de distribution.

## Palette graphique

| Variante | Cyan | Menthe | Fuchsia | Texte | Fond de référence |
| --- | --- | --- | --- | --- | --- |
| Sombre | `#67E8F9` | `#6EE7B7` | `#E879F9` | `#F1F5F9` | `#15171E` |
| Claire | `#08788B` | `#087A58` | `#A21CAF` | `#20242C` | `#FFFFFF` |
| Mono sur sombre | `#F1F5F9` | `#F1F5F9` | `#F1F5F9` | `#F1F5F9` | `#15171E` |
| Mono sur clair | `#20242C` | `#20242C` | `#20242C` | `#20242C` | `#FFFFFF` |

## Bannière terminal

Le dessin Slant Spectrum est en ASCII strict et en gras lorsque le profil le
permet. Le rendu conserve exactement les colonnes du fichier source. Il applique
`column * 7 / 42`, borné de 0 à 6, à chaque colonne à partir de zéro, espaces
compris. La signature reste en anglais dans les deux interfaces.

| Index | True Color sombre | True Color clair | Contraste clair sur blanc | 256 couleurs clair / sombre | 16 couleurs clair / sombre |
| --- | --- | --- | --- | --- | --- |
| 0 | `#22D3EE` | `#0E7490` | 5,36:1 | 30 / 45 | 6 / 14 |
| 1 | `#67E8F9` | `#087E97` | 4,73:1 | 31 / 123 | 4 / 6 |
| 2 | `#6EE7B7` | `#047857` | 5,48:1 | 29 / 121 | 2 / 10 |
| 3 | `#2DD4BF` | `#0F766E` | 5,47:1 | 30 / 44 | 6 / 6 |
| 4 | `#818CF8` | `#4F46E5` | 6,29:1 | 61 / 105 | 4 / 12 |
| 5 | `#C084FC` | `#9333EA` | 5,38:1 | 91 / 177 | 5 / 13 |
| 6 | `#E879F9` | `#A21CAF` | 6,32:1 | 127 / 213 | 5 / 13 |

La palette JSON conserve la variante sombre dans `terminal_spectrum` et
décrit la variante claire dans `terminal_spectrum_light`. Les rapports sont
calculés pour des couleurs sRGB sur blanc `#FFFFFF`. Les sept teintes claires
passent le repère de 4,5:1 pour du texte de taille normale.
[Méthode de calcul et seuil WCAG 2.2](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html).

Une ligne vide sépare le logo de `> Make your terminal second nature. _`.
Le chevron reprend l’index 2, le curseur fixe l’index 6. Le slogan hérite du
texte par défaut du terminal. Le fond et sa transparence appartiennent au
terminal. Lip Gloss choisit la variante au lancement selon le fond signalé
par le terminal. La variante sombre sert de repli quand aucun fond clair
n’est détecté. Le contraste réel dépend du fond, notamment s’il est transparent
ou personnalisé, et des couleurs de la palette du terminal pour les profils
indexés. En monochrome ou avec `NO_COLOR=1`, les caractères et les espaces sont
conservés.

Sur fond clair, le titre **Actions** utilise l’index 23, les titres et les
descriptions les index 235 et 240, et la sélection les index 90 et 91. Le
marqueur vertical utilise aussi l’index 91. Ces couleurs donnent entre 7,11:1
et 15,13:1 sur blanc avec la palette xterm standard en 256 couleurs.

Le dessin complet requiert 40 colonnes utiles et 16 lignes après réservation
des raccourcis d’accueil. Le format compact `> CLISATI_` requiert 10 colonnes
utiles et 7 lignes après cette réservation. Son slogan demande 33 colonnes et
9 lignes. En dessous, l’accueil privilégie le menu. Le cadre de la TUI ajoute
deux colonnes de marge de chaque côté à partir de 12 colonnes terminal.

## Règles d’utilisation

- Conserver les tracés, les proportions, le lettrage et la disposition de chaque
  composition. Laisser une marge autour du signe et utiliser le symbole seul
  lorsque le lettrage ou le slogan deviendrait illisible.
- Choisir la variante selon le fond et vérifier le contraste dans le support
  final. Utiliser une déclinaison monochrome pour un support en une seule encre.
- Décrire la marque et le slogan visible dans le texte alternatif de la bannière
  lorsqu’elle apporte ces informations. Dans le README, l’image suit la
  préférence claire ou sombre du lecteur, avec un repli vers la version claire.
  [Documentation GitHub](https://docs.github.com/en/get-started/writing-on-github/getting-started-with-writing-and-formatting-on-github/basic-writing-and-formatting-syntax#the-picture-element)
- Employer les SVG de bannière à la place des deux exports PNG équivalents.
  La planche comparative et le raster de conception restent dans le dossier
  source du mainteneur. L’ancienne bannière WebP reste une ressource
  historique dont la provenance doit être vérifiée. Elle est exclue des
  futurs artefacts. [Suivi](../TODO.md#p51-banniere-webp).

## Bannières du README sur GitHub

Le README de P4.3.3, publié sur `dev` à `2cfec30`, fournit les deux
sources SVG au moyen de `<picture>`. Chaque source a sa condition de thème,
et l’image de repli claire porte l’alternative textuelle avec le nom et le
slogan. P4.3.4 a vérifié ce balisage et les deux fichiers. Le mainteneur a
validé le rendu clair sur GitHub. La confirmation visuelle humaine du rendu
sombre reste ouverte. [Suivi de la publication](DECISIONS.md#publication-p433).

## Recette physique

Le mainteneur a accepté le rendu de P4.3.3 après la recette physique du
11 décembre 2026 dans Terminal macOS sur fond blanc, Ghostty sur fonds colorés
et iTerm sur fond noir. Le pied de page légèrement pâle sur blanc reste une réserve
non bloquante. [Résultats de la recette](DECISIONS.md#acceptation-p433).

Depuis la racine du dépôt, compiler dans un dossier temporaire pour isoler
la progression et les préférences de la recette.

```sh
brand_recipe_dir=$(mktemp -d)
mkdir -p "$brand_recipe_dir/bin" "$brand_recipe_dir/data"
go build -mod=readonly -o "$brand_recipe_dir/bin/clisati" ./cmd/clisati
XDG_DATA_HOME="$brand_recipe_dir/data" "$brand_recipe_dir/bin/clisati"
```

1. Sur fond sombre dans une fenêtre d’environ 80 × 24, vérifier les cinq lignes
   en gras, les bandes de couleur verticales et la ligne vide avant la signature.
   Le curseur doit rester fixe et le fond du terminal visible.
2. Relancer sur fond blanc avec la même commande. Vérifier la lisibilité des
   sept bandes, du slogan, des titres et des descriptions du menu. Déplacer la
   sélection avec les flèches et vérifier le titre, la description et le marqueur
   de l’action sélectionnée. Vérifier la transparence si elle est activée.
3. Réduire vers 40 × 12, puis 32 × 12 et enfin environ trois lignes de haut.
   Vérifier le format compact avec slogan, le format compact seul, puis le menu
   seul. Ouvrir un entraînement avec Entrée, revenir à l’accueil avec Échap puis
   `g`, et agrandir la fenêtre. La bannière doit se réafficher entière.
4. Quitter avec `q` et relancer avec
   `NO_COLOR=1 XDG_DATA_HOME="$brand_recipe_dir/data" "$brand_recipe_dir/bin/clisati"`.
   Vérifier le même alignement, puis la sortie `q` vers le shell.
