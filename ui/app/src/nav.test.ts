import { describe, expect, it } from "vitest";
import { initialNav, navReducer, type NavState, type Screen } from "./nav";

const col: Screen = { kind: "collection", siteId: "s", collection: "posts" };
const other: Screen = { kind: "drafts", siteId: "s" };

describe("navReducer", () => {
  const cases: { name: string; from: NavState; action: Parameters<typeof navReducer>[1]; want: NavState }[] = [
    { name: "go when clean moves", from: { screen: col, dirty: false }, action: { type: "go", screen: other }, want: { screen: other, dirty: false } },
    { name: "go when dirty asks", from: { screen: col, dirty: true }, action: { type: "go", screen: other }, want: { screen: col, dirty: true, pending: other } },
    { name: "confirm leaves and clears dirty", from: { screen: col, dirty: true, pending: other }, action: { type: "confirmLeave" }, want: { screen: other, dirty: false } },
    { name: "cancel stays", from: { screen: col, dirty: true, pending: other }, action: { type: "cancelLeave" }, want: { screen: col, dirty: true } },
    { name: "confirm without pending does nothing", from: { screen: col, dirty: true }, action: { type: "confirmLeave" }, want: { screen: col, dirty: true } },
    { name: "setDirty", from: { screen: col, dirty: false }, action: { type: "setDirty", dirty: true }, want: { screen: col, dirty: true } },
    { name: "go to the same screen is a no-op", from: { screen: col, dirty: true }, action: { type: "go", screen: { ...col } }, want: { screen: col, dirty: true } },
    { name: "replace ignores dirty (after save or load)", from: { screen: col, dirty: true }, action: { type: "replace", screen: other }, want: { screen: other, dirty: false } },
  ];
  for (const c of cases) it(c.name, () => expect(navReducer(c.from, c.action)).toEqual(c.want));
  it("starts loading", () => expect(initialNav).toEqual({ screen: { kind: "loading" }, dirty: false }));
});
