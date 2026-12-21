# 0168: The Library's lists are in the sidebar, and the phone starts with them

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: the Library's segmented control of Links, Notes and Maps
- Related: 0132, 0163, 0167

## Context

The Library chose between Links, Notes, Maps and Media with a segmented control above its list. The Reader chooses its
feeds in the sidebar on the Mac and the iPad, and on the phone starts with a list of them (ADR 0163). The two should work
the same way.

## Decision

1. **On the Mac and the iPad**, while the Library is open its lists are a "Library" section of the sidebar, in the place of
   the sites, as the Reader's feeds are. The sidebar's Library row opens the list that was open last.
2. **On the phone and the Duo**, the Library's tab starts with its lists, each with how many it has. A list slides in
   over them without the tabs, and the tab opens on the list that was open last.
3. **The segmented control is gone.** The list's bar shows the list's name.
4. The list that was open last is kept in the scene.

## Consequences

- Moving between the lists takes a step back on the phone, as moving between feeds does.
- Until the Library is set up, its tab shows the set-up page, as before.

## Verification

OmasivUI tests; the layout is checked by the user.
