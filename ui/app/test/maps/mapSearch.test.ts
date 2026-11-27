import { describe, expect, it } from "vitest";
import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { searchNodes } from "../../src/maps/mapSearch";

const node = (key: string, title: string, type = "note", note = ""): MapGraphNode =>
  ({
    key,
    type,
    title,
    note,
    color: "",
    url: "",
    missing: false,
    manual: false,
    x: null,
    y: null,
  }) as MapGraphNode;
const edge = (from: string, to: string, kind = "link"): MapGraphEdge =>
  ({ from, to, kind, reason: "" }) as MapGraphEdge;

describe("searchNodes", () => {
  it("ranks exact, then prefix, then word, then substring, then tag", () => {
    const nodes = [
      node("a", "Big garden"),
      node("b", "Gardening"),
      node("c", "Garden"),
      node("d", "Regarden plan"),
      node("e", "Shed"),
      node("t", "garden", "tag"),
    ];
    const edges = [edge("e", "t", "tag")];
    const keys = searchNodes(nodes, edges, "garden").map((n) => n.key);
    expect(keys.slice(0, 2).sort()).toEqual(["c", "t"]);
    expect(keys.indexOf("c")).toBeLessThan(keys.indexOf("b"));
    expect(keys.indexOf("b")).toBeLessThan(keys.indexOf("a"));
    expect(keys.indexOf("a")).toBeLessThan(keys.indexOf("d"));
    expect(keys.indexOf("d")).toBeLessThan(keys.indexOf("e"));
  });

  it("breaks ties by number of connections and ignores case", () => {
    const nodes = [node("a", "Alpha one"), node("b", "Alpha two"), node("x", "X")];
    const edges = [edge("b", "x"), edge("b", "a")];
    expect(searchNodes(nodes, edges, "ALPHA").map((n) => n.key)).toEqual(["b", "a"]);
  });

  it("matches a node's tags and finds nothing for an empty query", () => {
    const nodes = [node("a", "Post"), node("t", "travel", "tag")];
    expect(searchNodes(nodes, [edge("a", "t", "tag")], "trav").map((n) => n.key)).toContain("a");
    expect(searchNodes(nodes, [], "  ")).toEqual([]);
  });
});
