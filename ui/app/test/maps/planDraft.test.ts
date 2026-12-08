import { describe, expect, it } from "vitest";
import type { MapGraph } from "@omasiv/bridge";
import { planContextOf } from "../../src/maps/planDraft";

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
  x: null,
  y: null,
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

describe("planContextOf", () => {
  it("is null when the map holds no such planned node", () => {
    const g = graph([node("entry:s:a.md", "entry")], []);
    expect(planContextOf(g, "plan:none", "Map", "map-1")).toBeNull();
    expect(planContextOf(g, "entry:s:a.md", "Map", "map-1")).toBeNull();
  });

  it("gives the idea's title, its map, and the graph to draw from", () => {
    const g = graph([node("plan:p", "plan", "Idea")], []);
    expect(planContextOf(g, "plan:p", "Writing", "map-1")).toMatchObject({
      title: "Idea",
      mapTitle: "Writing",
      mapId: "map-1",
      key: "plan:p",
      graph: g,
    });
  });
});
