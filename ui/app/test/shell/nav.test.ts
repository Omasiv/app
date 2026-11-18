import { describe, expect, it } from "vitest";
import { initialNav, navReducer, type NavAction, type NavState, type Screen } from "../../src/shell/nav";

const a: Screen = { kind: "collection", siteId: "s", collection: "posts" };
const b: Screen = { kind: "drafts", siteId: "s" };
const c: Screen = { kind: "collection", siteId: "s", collection: "pages" };
const st = (screen: Screen, extra: Partial<NavState> = {}): NavState => ({ screen, dirty: false, back: [], forward: [], ...extra });
const run = (s: NavState, ...actions: NavAction[]) => actions.reduce(navReducer, s);

describe("navReducer", () => {
  const cases: { name: string; from: NavState; actions: NavAction[]; want: NavState }[] = [
    { name: "go when clean moves and records history", from: st(a), actions: [{ type: "go", screen: b }], want: st(b, { back: [a] }) },
    { name: "go when dirty asks", from: st(a, { dirty: true }), actions: [{ type: "go", screen: b }], want: st(a, { dirty: true, pending: { type: "go", screen: b } }) },
    { name: "confirm leaves and clears dirty", from: st(a, { dirty: true, pending: { type: "go", screen: b } }), actions: [{ type: "confirmLeave" }], want: st(b, { back: [a] }) },
    { name: "cancel stays", from: st(a, { dirty: true, pending: { type: "go", screen: b } }), actions: [{ type: "cancelLeave" }], want: st(a, { dirty: true }) },
    { name: "confirm without pending does nothing", from: st(a, { dirty: true }), actions: [{ type: "confirmLeave" }], want: st(a, { dirty: true }) },
    { name: "setDirty", from: st(a), actions: [{ type: "setDirty", dirty: true }], want: st(a, { dirty: true }) },
    { name: "go to the same screen is a no-op", from: st(a, { dirty: true }), actions: [{ type: "go", screen: { ...a } }], want: st(a, { dirty: true }) },
    { name: "replace moves without history or the dirty check", from: st(a, { dirty: true, back: [c] }), actions: [{ type: "replace", screen: b }], want: st(b, { back: [c] }) },
    { name: "back and forward", from: st(a), actions: [{ type: "go", screen: b }, { type: "go", screen: c }, { type: "back" }, { type: "back" }, { type: "forward" }], want: st(b, { back: [a], forward: [c] }) },
    { name: "go after back drops forward", from: st(a), actions: [{ type: "go", screen: b }, { type: "back" }, { type: "go", screen: c }], want: st(c, { back: [a] }) },
    { name: "back with nothing behind does nothing", from: st(a), actions: [{ type: "back" }], want: st(a) },
    { name: "back when dirty asks first", from: st(b, { back: [a], dirty: true }), actions: [{ type: "back" }], want: st(b, { back: [a], dirty: true, pending: { type: "back" } }) },
    { name: "confirmed back", from: st(b, { back: [a], dirty: true }), actions: [{ type: "back" }, { type: "confirmLeave" }], want: st(a, { forward: [b] }) },
  ];
  for (const t of cases) it(t.name, () => expect(run(t.from, ...t.actions)).toEqual(t.want));
  it("starts loading", () => expect(initialNav).toEqual(st({ kind: "loading" })));
  it("keeps at most 50 screens of history", () => {
    let s = st(a);
    for (let i = 0; i < 60; i++) s = navReducer(s, { type: "go", screen: { kind: "drafts", siteId: String(i) } });
    expect(s.back).toHaveLength(50);
  });
});
