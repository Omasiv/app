import { describe, expect, it } from "vitest";
import type { MapGraph } from "@omasiv/bridge";
import { connectedPart } from "../../src/maps/researchMap";

type Kind = "plan" | "entry" | "note" | "tag";

const node = (key: string, type: Kind, x: number | null = null, y: number | null = null) => ({
  key,
  type,
  title: key,
  note: "",
  color: "",
  url: "",
  manual: false,
  missing: false,
  x,
  y,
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

const keys = (ns: { key: string }[]) => ns.map((n) => n.key).sort();

describe("connectedPart", () => {
  it("is null when the map has no node with that key", () => {
    expect(connectedPart(graph([node("plan:p", "plan")], []), "entry:s:x.md")).toBeNull();
  });

  it("takes everything connected, however many steps away", () => {
    const chain = ["n1", "n2", "n3", "n4", "n5", "n6", "n7", "n8"];
    const g = graph(
      [node("plan:p", "plan"), ...chain.map((k) => node(k, "note"))],
      [edge("plan:p", "n1"), ...chain.slice(1).map((k, i) => edge(chain[i]!, k))],
    );
    expect(keys(connectedPart(g, "plan:p")!.nodes)).toEqual(
      ["n1", "n2", "n3", "n4", "n5", "n6", "n7", "n8", "plan:p"].sort(),
    );
  });

  it("leaves out nodes the key does not reach", () => {
    const g = graph(
      [node("plan:p", "plan"), node("note:a", "note"), node("note:alone", "note")],
      [edge("plan:p", "note:a")],
    );
    expect(keys(connectedPart(g, "plan:p")!.nodes)).toEqual(["note:a", "plan:p"]);
  });

  it("follows links in either direction and keeps tags on the way", () => {
    const g = graph(
      [node("entry:s:a.md", "entry"), node("tag:release", "tag"), node("note:b", "note")],
      [edge("note:b", "tag:release"), edge("tag:release", "entry:s:a.md")],
    );
    const part = connectedPart(g, "entry:s:a.md")!;
    expect(keys(part.nodes)).toEqual(["entry:s:a.md", "note:b", "tag:release"]);
    expect(part.edges).toHaveLength(2);
  });

  it("does not connect across excluded or vanished edges", () => {
    const g = graph(
      [node("plan:p", "plan"), node("note:a", "note"), node("note:b", "note")],
      [edge("plan:p", "note:a", { excluded: true }), edge("plan:p", "note:b", { vanished: true })],
    );
    expect(keys(connectedPart(g, "plan:p")!.nodes)).toEqual(["plan:p"]);
  });

  it("keeps a saved position exactly and places the rest", () => {
    const g = graph(
      [node("plan:p", "plan", 40, 90), node("note:a", "note")],
      [edge("plan:p", "note:a")],
    );
    const { positions } = connectedPart(g, "plan:p")!;
    expect(positions["plan:p"]).toEqual({ x: 40, y: 90 });
    expect(positions["note:a"]).toBeDefined();
  });
});
