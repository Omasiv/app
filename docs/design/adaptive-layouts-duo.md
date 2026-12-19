# Adaptive layouts on the iPhone Duo: evidence

Working notes behind ADR 0105. Not a decision. Each observation comes from a screenshot the product owner collected
from Apple's Settings and Safari (on the simulator) and from Apple and third-party apps found online. The file names
below are the order the screenshots were sent in. Posture labels are the product owner's where given, and otherwise
my reading. Sizes are not measured.

## Observed behaviour

| App | Cover (portrait) | Cover (landscape) | Book (landscape) | Book (portrait) | Full open | Notes |
|---|---|---|---|---|---|---|
| Settings | not captured | not captured | sidebar left (half), detail right (half) | sidebar + detail kept, narrower halves | not captured | Keeps the split in portrait. Search pinned at the foot of the sidebar. |
| Safari | one column; bars on a right rail; search pill at the bottom | one column; bars on a right rail; 6 favourites per row | one column across the hinge; top bar | one column; top bar | one column; top bar | No split at any posture. |
| Apple Music | one column: hero on top, tracklist below; right rail | not captured | hero left, tracklist right (about half each) | not captured | hero left, tracklist right; playback bar along the bottom | Split on the wide view only. |
| Sports app | not captured | not captured | not captured | not captured | summary left, event feed right (near the middle); section rail on the right | Split on the wide view only. |
| Video editor | not captured | not captured | preview one half, timeline the other | not captured | not captured | A half used for editing controls. |
| Game (half-open) | not captured | not captured | view on the top half, controls on the bottom | not captured | not captured | Half-open used for controls, not content. |
| Mail | one column; actions on a right rail | one column; actions on a right rail | list and message side by side (wide) | one column; actions in a bottom bar | one column in portrait; list and message side by side in landscape | Split only in landscape. |

## What it suggests

1. **Split in landscape, one column in portrait.** Mail, Music, the sports app and Safari follow this (Safari never
   splits). Settings is the one that keeps its split in portrait.
2. **The split follows the width, not the device name.** The wide view of a book and of a full open device both split,
   and the split point is what differs.
3. **The split point is per screen.** Mail gives the list about a third; Music gives the hero about half; the sports
   app splits near the middle.
4. **Chrome follows posture.** A right-hand rail appears on the cover and in wide landscape. Bottom bars appear in
   portrait. Both match the Duo guidance: bars move to the side on the cover.
5. **Column counts adapt.** Safari's favourites go from 4 to 6 across postures without any change to the screen's
   structure. An adaptive grid covers this.

## Decisions taken from this evidence (2026-12-19)

- Portrait stays a single column for list-to-detail screens, for now, on every target.
- The split point is set per target, not per screen, for consistency.
- Full open and iPad: the sidebar takes one third of the width.

## Measured sizes

From Apple's [iPhone Duo specs](https://www.apple.com/iphone-duo/specs/):

| Display | Size | Pixels, ppi | Physical |
|---|---|---|---|
| Cover (outer) | 5.4 inch | 1398 by 2034, 460 ppi | about 77 by 112 mm |
| Inner, open | 7.6 inch | 1878 by 2670, 430 ppi | about 158 by 111 mm (landscape when open) |
| Each book half | | | about 79 by 111 mm, less the crease |

Points are not in Apple's spec. At an assumed 3x scale: cover about 466 by 678 pt; inner open about 890 by 626 pt; each
book half about 445 by 626 pt. Confirm on a device before relying on them.

## Open questions

- Do any Omasiv screens need the half-panel shape used by the video editor and the game? None found so far.

## Sources

- Product-owner screenshots, in this order: Settings landscape book; Settings portrait book; Safari landscape full open;
  Safari landscape book; Safari portrait cover; Safari landscape cover; Safari portrait book; Safari portrait full open;
  Apple Music (portrait cover, landscape wide); sports app (wide); video editor (half-open) and game (half-open);
  Mail (six postures).
- Code: `Onboarding/OnboardingView.swift` (`usesTwoColumns`, `halvesStacked`), `Sites/SitesHome.swift` (`splitBody`,
  `phoneBody`, `wideLayout`), `Shared/HingeReader.swift`.
