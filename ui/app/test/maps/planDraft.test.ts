import { describe, expect, it } from "vitest";
import type { MapGraph } from "@omasiv/bridge";
import {
  canOpenResearch,
  planContextOf,
  RESEARCH_LIMIT,
  visibleResearch,
  type PlanResearchItem,
} from "../../src/maps/planDraft";

type Kind = "plan" | "entry" | "note" | "tag";

const node = (key: string, type: Kind, title = key, missing = false) => ({
  key,
  type,
  title,
  note: "",
  color: "",
  url: "",
  manual: false,
  missing,
});

const edge = (
  from: string,
  to: string,
  extra: { excluded?: boolean; vanished?: boolean } = {},
) => ({
  from,
  to,
  kind: "link",
  reason: "links to",
  label: "",
  manual: false,
  annotated: false,
  vanished: !!extra.vanished,
  excluded: !!extra.excluded,
});

const graph = (nodes: ReturnType<typeof node>[], edges: ReturnType<typeof edge>[]) =>
  ({ nodes, edges, excluded: [], view: {}, truncated: false, warnings: [] }) as unknown as MapGraph;

const keys = (items: PlanResearchItem[]) => items.map((i) => i.key);

describe("planContextOf", () => {
  it("is null when the map holds no such planned node", () => {
    const g = graph([node("entry:s:a.md", "entry")], []);
    expect(planContextOf(g, "plan:none", "Map")).toBeNull();
  });

  it("counts steps outward and stops at three", () => {
    const g = graph(
      [
        node("plan:p", "plan", "Idea"),
        node("note:a", "note", "A"),
        node("note:b", "note", "B"),
        node("note:c", "note", "C"),
        node("note:d", "note", "D"),
      ],
      [
        edge("plan:p", "note:a"),
        edge("note:a", "note:b"),
        edge("note:b", "note:c"),
        edge("note:c", "note:d"),
      ],
    );
    const ctx = planContextOf(g, "plan:p", "Map");
    expect(ctx?.research.map((i) => [i.key, i.steps])).toEqual([
      ["note:a", 1],
      ["note:b", 2],
      ["note:c", 3],
    ]);
  });

  it("follows links in either direction", () => {
    const g = graph(
      [node("plan:p", "plan"), node("note:a", "note", "A")],
      [edge("note:a", "plan:p")],
    );
    expect(keys(planContextOf(g, "plan:p", "Map")!.research)).toEqual(["note:a"]);
  });

  it("does not count a tag as a step", () => {
    const g = graph(
      [node("plan:p", "plan"), node("tag:release", "tag", "release"), node("note:a", "note", "A")],
      [edge("plan:p", "tag:release"), edge("tag:release", "note:a")],
    );
    const [item] = planContextOf(g, "plan:p", "Map")!.research;
    expect(item).toMatchObject({ key: "note:a", steps: 1, via: "release" });
  });

  it("never lists tags as items", () => {
    const g = graph(
      [node("plan:p", "plan"), node("tag:release", "tag", "release")],
      [edge("plan:p", "tag:release")],
    );
    expect(planContextOf(g, "plan:p", "Map")!.research).toEqual([]);
  });

  it("skips excluded and vanished edges", () => {
    const g = graph(
      [node("plan:p", "plan"), node("note:a", "note"), node("note:b", "note")],
      [edge("plan:p", "note:a", { excluded: true }), edge("plan:p", "note:b", { vanished: true })],
    );
    expect(planContextOf(g, "plan:p", "Map")!.research).toEqual([]);
  });

  it("marks missing nodes and names the node a path came through", () => {
    const g = graph(
      [node("plan:p", "plan"), node("note:a", "note", "A"), node("note:b", "note", "B", true)],
      [edge("plan:p", "note:a"), edge("note:a", "note:b")],
    );
    const items = planContextOf(g, "plan:p", "Map")!.research;
    expect(items.find((i) => i.key === "note:b")).toMatchObject({
      steps: 2,
      via: "A",
      missing: true,
    });
  });
});

describe("canOpenResearch", () => {
  const at = (key: string, missing = false): PlanResearchItem => ({
    key,
    title: key,
    label: "",
    reason: "",
    missing,
    steps: 1,
    via: "",
  });

  it("opens notes, saved items, entries and web links", () => {
    for (const key of ["note:a", "saved:b", "entry:s:posts/a.md", "url:https://example.com/x"]) {
      expect(canOpenResearch(at(key))).toBe(true);
    }
  });

  it("does not open missing items, reader items or non-web links", () => {
    expect(canOpenResearch(at("note:a", true))).toBe(false);
    expect(canOpenResearch(at("reader:f:g"))).toBe(false);
    expect(canOpenResearch(at("url:javascript:alert(1)"))).toBe(false);
  });
});

describe("visibleResearch", () => {
  const item = (key: string, steps: number): PlanResearchItem => ({
    key,
    title: key,
    label: "Note",
    reason: "",
    missing: false,
    steps,
    via: "",
  });

  it("keeps only the items within the chosen depth", () => {
    const items = [item("a", 1), item("b", 2), item("c", 3)];
    expect(visibleResearch(items, 1).shown.map((i) => i.key)).toEqual(["a"]);
    expect(visibleResearch(items, 2).total).toBe(2);
  });

  it("caps the list and reports the count before the cap", () => {
    const items = Array.from({ length: RESEARCH_LIMIT + 7 }, (_, i) => item(`n${i}`, 1));
    const { shown, total } = visibleResearch(items, 3);
    expect(shown).toHaveLength(RESEARCH_LIMIT);
    expect(total).toBe(RESEARCH_LIMIT + 7);
  });
});
