import { describe, expect, it } from "vitest";
import type { MapEdge } from "@omasiv/bridge";
import {
  filterCandidates,
  planNode,
  positionsOf,
  toEdge,
  isWebUrl,
  validColour,
  webAddress,
  type MapCandidate,
} from "../../src/maps/mapOps";

describe("isWebUrl", () => {
  it("accepts http and https addresses only", () => {
    expect(isWebUrl("https://example.com/x")).toBe(true);
    expect(isWebUrl("http://example.com")).toBe(true);
    expect(isWebUrl("javascript:alert(1)")).toBe(false);
    expect(isWebUrl("file:///etc/passwd")).toBe(false);
  });
});

describe("webAddress", () => {
  it("normalises an http or https address the way the core keys a link", () => {
    expect(webAddress("HTTPS://Example.com/post/#top")).toEqual({
      key: "url:https://example.com/post",
      url: "https://example.com/post",
    });
    expect(webAddress("  http://example.com/  ")).toEqual({
      key: "url:http://example.com",
      url: "http://example.com",
    });
  });

  it("keeps a query and encodes the edge separator", () => {
    expect(webAddress("https://example.com/a?b=1|2")?.key).toBe(
      "url:https://example.com/a?b=1%7C2",
    );
  });

  it("refuses anything that is not a web address", () => {
    expect(webAddress("javascript:alert(1)")).toBeNull();
    expect(webAddress("file:///etc/hosts")).toBeNull();
    expect(webAddress("example.com")).toBeNull();
    expect(webAddress("")).toBeNull();
  });
});

describe("planNode", () => {
  it("is a plan with no key, which the core generates", () => {
    expect(planNode("  Launch  ", " Notes ")).toEqual({
      key: "",
      type: "plan",
      title: "Launch",
      note: "Notes",
      color: "",
      url: "",
    });
  });
});

describe("filterCandidates", () => {
  const list: MapCandidate[] = [
    {
      key: "note:1",
      type: "note",
      title: "Garden ideas",
      detail: "plants",
      onMap: false,
      node: {} as never,
    },
    {
      key: "saved:2",
      type: "saved",
      title: "A post",
      detail: "a.example",
      onMap: true,
      node: {} as never,
    },
  ];

  it("matches the title or the detail, ignoring case", () => {
    expect(filterCandidates(list, "GARDEN").map((c) => c.key)).toEqual(["note:1"]);
    expect(filterCandidates(list, "example").map((c) => c.key)).toEqual(["saved:2"]);
  });

  it("returns everything for an empty query", () => {
    expect(filterCandidates(list, "  ")).toHaveLength(2);
  });
});

describe("toEdge", () => {
  it("keeps only the fields an edge op carries", () => {
    const graphEdge = {
      from: "a",
      to: "b",
      kind: "tag",
      reason: "shared",
      label: "",
      manual: false,
      annotated: false,
      vanished: false,
      excluded: false,
    } as MapEdge & Record<string, unknown>;
    expect(toEdge(graphEdge)).toEqual({
      from: "a",
      to: "b",
      kind: "tag",
      reason: "shared",
      label: "",
    });
  });
});

describe("validColour", () => {
  it("accepts an empty colour and hex colours only", () => {
    expect(validColour("")).toBe(true);
    expect(validColour("#2f6fdd")).toBe(true);
    expect(validColour("#abc")).toBe(true);
    expect(validColour("red")).toBe(false);
    expect(validColour("url(x)")).toBe(false);
  });
});

describe("positionsOf", () => {
  it("takes the saved position of each node that has one", () => {
    const nodes = [
      { key: "a", x: 1, y: 2 },
      { key: "b", x: null, y: null },
    ] as const;
    expect(positionsOf({ nodes: nodes as never })).toEqual({ a: { x: 1, y: 2 } });
  });
});
