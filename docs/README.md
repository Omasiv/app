# Documentation

## Start here

- [Foundation](foundation.md): the current product, architecture, built scope and roadmap snapshot.
- [M7 scope](m7.md): agreed feature direction, starting with mind maps; detailed design remains ahead.
- [Guided onboarding design](superpowers/specs/2026-11-29-guided-onboarding-design.md): the add-site scenes and step map ([ADR 0071](adr/0071-guided-onboarding-motion.md)).
- [Reader cleanup MCP setup](omasiv-mcp.md): build and register `omasiv-mcp` with an assistant ([ADR 0070](adr/0070-reader-cleanup-mcp.md)).
- [Repository plan](plan.md): the original desktop v0 plan and its dated build-list notes. Use ADRs and the code for current decisions and behavior.
- [Architecture decisions](#architecture-decisions): accepted decisions, numbered in order.
- [Design research](design/): feasibility work, product research and design briefs. These record their original date and context; they are not implementation specifications.
- [Implementation plans and specs](superpowers/): task plans and design specs kept as project history. Check the current ADR and code before reusing one.

The code is authoritative for behavior. An accepted ADR records the decision; a later ADR may amend or supersede it. `.handoff/` contains local session notes and is not part of the tracked documentation.

## Architecture decisions

ADRs live in [`adr/`](adr/). The number is the decision's stable reference. Later implementation updates belong in the relevant ADR or a new ADR that links to it; keep superseded decisions for context.

## Design and research

Documents under [`design/`](design/) are dated research and proposals. The Add Site and UI briefs describe earlier design exercises. Current UI conventions live in `AGENTS.md` and the shared component gallery.
