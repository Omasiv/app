# 0273: Dark is true black, with neutral greys and lilac highlights

- Status: accepted
- Date: 2026-12-30
- Deciders: user (OLED on every device and the website, lilac highlights kept), Claude Code (the values)
- Supersedes: point 7 of ADR 0127 for the default palette's dark colours, which are no longer Pressroom's
- Related: 0274 (two palettes and an accent), 0247 (the launch screen), 0270 (a page and its bar have one colour)

## Context

The default dark look was a violet grey, with violet in the text, the lines and the cards too. The user doesn't like it, and wants an OLED
look on the phone, the Mac and the website. The accent stays lilac.

## Decision

1. **The default palette's dark page is `#000000`.** Cards, lines and text are greys with almost no tint. Lilac (`#a39cff`) is only for what is
   highlighted: links, choices, buttons and symbols. Contrast was black already.
2. The launch screen is black too, so nothing changes colour as the app opens.
3. The app's own accent colour is lilac too, so the Mac's sidebar no longer has the system's blue symbols.
4. The website's dark colours follow, with the same page, text and accent.
5. The Mac's sidebar keeps the system's material, so it is a dark grey beside the black page. Black was tried, and the user chose the system's.
6. Light colours and the mark stay as they are. What becomes of the other palettes is in ADR 0274.

## Consequences

- Everyone in dark gets the new look with the update.
- A card differs from the page by little, so a border or a card's own fill has to show an edge: a shadow can't be seen on black.
- The website's dark pictures show the app, and have to be taken again.

## Alternatives considered

- **A fifth palette, OLED:** the look the user doesn't like would stay the one that everybody sees first.
- **Light in neutral greys too:** not asked for.

## Verification

A test holds the values, and 4.5:1 for text, muted text, accent and red on the page and on cards. How it looks is checked on a screen by the user.
