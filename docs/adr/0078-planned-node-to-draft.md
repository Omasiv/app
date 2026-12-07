# 0078: Planned node to draft

- Status: accepted (2026-12-04)
- Builds on mind maps (ADR 0068) and the new-entry editor (ADR 0038 routing, entry drafts on `<collection>/<slug>` branches).

## Context

A Planned node is the one thing a map owns (ADR 0068). M7 phase 5 turns it into a real draft, so that a map becomes part of the writing workflow: the research around an idea sits beside the draft while it is written. The research must not reach the publishable file by default.

## Decision

- A Planned node has a Start draft action. A dialog picks the site and collection. The editor opens on the new-entry screen with the node's title prefilled and a Research column beside the body.
- The Research column lists the nodes linked to the planned node (notes, saved items, entries, links, tags), with the reason for each edge. It is read from the map at open and is not written anywhere.
- The draft file gets nothing from the map. The title is the only thing carried over, and only as the title the author saves.
- The link back is made when the draft file first exists (the first Create, or the first image added), not when the app is closed. It is one map op, `draftPlan` (key = the plan key, newKey = `entry:<siteId>:<path>`, text = the saved title). The op changes the node's type to entry and keeps its edges, annotations, exclusions and position. It refuses a non-plan source and a non-entry target.
- The link reads the map's latest revision just before it writes, so a refresh made meanwhile is not a conflict. A failed link leaves the draft saved and shows an error; it is never silent.
- The screen address carries the map and the plan key (`?map=<id>&plan=<key>`). Nothing else is stored in the address.

## Consequences

- The publishable file is unchanged by the research. Moving research into the draft, if the author wants that, is a later, explicit action.
- A planned idea turns into an entry node the moment its draft file exists, even if the author never publishes it. The node keeps pointing at the draft's path; publishing keeps the path, so the link holds.
- If the plan node is gone when the author opens the draft, the draft is made without a link and the author is told.
- Research is shown, not opened: its rows do not navigate yet.
- A draft that is made by the "stay" save path (saving on the way elsewhere) is linked too, because the link happens at file creation, not at navigation.
