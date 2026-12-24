# Veillée — design system de Noël 2026
Une veillée de Noël en famille : vert sapin, lumière dorée, papier cadeau. Vitrine vivante : `/design.html`. Source : `cmd/server/web/style.css` (tokens en tête) et `ui.js` (composants).

## Couleurs
| Token | Valeur | Rôle sémantique |
|---|---|---|
| `--forest` | #102D24 | `--bg` |
| `--night` | #0A211B | `--bg-deep`, modale |
| `--evergreen` | #1B4936 | `--surface-raised` (avatars) |
| `--gold` | #D8B66A | `--accent` : bouton principal, rubans, filets |
| `--champagne` | #F1DDAA | `--accent-soft`, `--focus` |
| `--ivory` | #F8F3E9 | `--text`, `--surface-paper` |
| `--cream` | #EAE2D2 | papier cadeau clair |
| `--berry` | #A7473D | `--danger`, papier cadeau |

`--surface` #153a2d (cartes), `--text-soft` #c9d6c6, `--text-on-paper` #173327. L'or reste rare ; jamais de rouge vif.

## Typographie
Titres : **Gloock** (une seule graisse, sans italique : le mot mis en lumière passe en champagne). Texte : **Figtree**. Polices auto-hébergées.
Échelle : `xs` .75 · `s` .875 · `m` 1.0625 · `l` 1.375 · `xl` 1.875 rem · `display` clamp(2.5rem, 9vw, 4.5rem).
`.label` : capitales espacées (.14em), pour des métadonnées, pas au-dessus d'un titre.

## Espacement, tailles, rayons
`--s1…--s8` : 4, 8, 12, 16, 24, 32, 48, 72 px. Cible tactile 48 px. Colonne 34rem, page 60rem.
Rayons : `s` 8 (boîtes), `m` 12 (champs, panneaux), `l` 16 (cartes, modale), `pill` (boutons, notification).

## Ombres et surfaces
`--shadow-1` boutons, `--shadow-2` cartes et paquets, `--shadow-3` modale. Cartes à filet doré fin ; pas de carte dans une carte.
Fond : grain de papier, halo chaud en haut, neige discrète.

## Composants
| Composant | Classe / fonction | États |
|---|---|---|
| Bouton | `.btn`, `.primary`, `.small` | survol, appui, focus, désactivé |
| En-tête | `.nav`, `.brand` | avec ou sans personne connectée |
| Numéro | `numberTag()` `.tag` | pastille, grand format sur la page d'attente |
| Carte figurine | `figCard()` `.fig` | photo, détenteur, proposée (filet or) |
| Paquet | `present()` | rouge, vert, ivoire |
| Modale | `dialog#reveal` | emballé, ouverture, figurine |
| Avatar | `avatar()` | 40 ou 64 px |
| Progression | `progress()` | 0 à complet |
| Panneau | `.panel`, `.alert` | information, erreur |
| Séparateur | `divider` | branches de sapin et étoile |
| Notification | `toast()` | 2,8 s |
| Chargement | `.loading-block` | étoile qui scintille |

## Responsive
Mobile d'abord. Grille de figurines `auto-fill, minmax(9.5rem, 1fr)`. Sous 420 px : champs empilés, nom masqué dans l'en-tête.

## Animation
`--ease` cubic-bezier(.16,1,.3,1) ; `fast` 160, `mid` 360, `slow` 800 ms.
Un seul grand moment : l'ouverture (le paquet frémit, le couvercle s'envole, 16 étincelles dorées, la surprise monte). Ailleurs, des retours discrets.
`prefers-reduced-motion` : aucune animation, la surprise s'affiche directement.
