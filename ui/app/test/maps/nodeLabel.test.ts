import { describe, expect, it } from "vitest";
import {
  isStub,
  labelBudget,
  declutter,
  SELECTED,
  type LabelBox,
} from "../../src/maps/labelLayout";
import { nodeLabel, urlLabel } from "../../src/maps/nodeLabel";
import { MIN_NODE_PX, NODE_H, nodeScale } from "../../src/maps/MapShapes";

const n = (over: Partial<Parameters<typeof nodeLabel>[0]>) => ({
  key: "note:n1",
  type: "note",
  title: "",
  note: "",
  url: "",
  ...over,
});

describe("nodeLabel", () => {
  it("uses the title when it says something", () => {
    expect(nodeLabel(n({ title: "  Garden plan " }))).toBe("Garden plan");
  });

  it("never shows a bare id, timestamp or https stub when something better exists", () => {
    expect(
      nodeLabel(n({ title: "083014", note: "Ideas for the spring launch plan today now" })),
    ).toBe("Ideas for the spring launch");
    expect(
      nodeLabel(
        n({
          key: "entry:site1:content/posts/2024-01-05-hello-world.md",
          type: "entry",
          title: "083014",
        }),
      ),
    ).toBe("hello world");
    expect(
      nodeLabel(n({ type: "saved", title: "https…", url: "https://www.example.com/blog/post" })),
    ).toBe("example.com/blog/post");
  });

  it("shows a link as its domain and a short path", () => {
    expect(
      nodeLabel(
        n({ type: "url", title: "https://www.example.com/", url: "https://www.example.com/" }),
      ),
    ).toBe("example.com");
    expect(urlLabel("https://example.com/a/very/long/path/to/an/article")).toBe(
      "example.com…th/to/an/article",
    );
    expect(urlLabel("javascript:alert(1)")).toBeNull();
  });

  it("falls back to the title or key when nothing better exists", () => {
    expect(nodeLabel(n({ title: "2024" }))).toBe("2024");
    expect(nodeLabel(n({ title: "" }))).toBe("note:n1");
  });
});

describe("label budget and stubs", () => {
  it("allows few labels zoomed out and more as the zoom opens", () => {
    expect(labelBudget(0.1)).toBe(12);
    expect(labelBudget(0.3)).toBe(30);
    expect(labelBudget(0.6)).toBeGreaterThan(30);
    expect(labelBudget(1)).toBe(Infinity);
  });

  it("caps declutter at the budget but always keeps the selection", () => {
    const labels: LabelBox[] = Array.from({ length: 40 }, (_, i) => ({
      key: `k${String(i).padStart(2, "0")}`,
      x: i * 100,
      y: 0,
      w: 40,
      h: 10,
      priority: i,
    }));
    labels.push({ key: "sel", x: 5000, y: 0, w: 40, h: 10, priority: SELECTED });
    const kept = declutter(labels, 2, 12);
    expect(kept.size).toBe(13);
    expect(kept.has("sel")).toBe(true);
    expect(kept.has("k39")).toBe(true);
    expect(kept.has("k00")).toBe(false);
  });

  it("treats a cut label of under four letters as no label", () => {
    expect(isStub("Cu…")).toBe(true);
    expect(isStub("Curr…")).toBe(false);
    expect(isStub("Cur")).toBe(false);
  });
});

describe("nodeScale", () => {
  it("grows hubs, within a bound, and respects the setting", () => {
    expect(nodeScale(1.6, 0, 1)).toBeCloseTo(1.6);
    expect(nodeScale(1.6, 8, 1)).toBeGreaterThan(1.6);
    expect(nodeScale(1.6, 500, 1)).toBeCloseTo(1.6 * 1.8);
    expect(nodeScale(2.4, 3, 1)).toBeGreaterThan(nodeScale(1.6, 3, 1));
  });

  it("never lets a node fall under the pixel floor on screen", () => {
    for (const zoom of [0.05, 0.1, 0.25, 1]) {
      const px = NODE_H * nodeScale(0.6, 0, zoom) * zoom;
      expect(px).toBeGreaterThanOrEqual(MIN_NODE_PX - 1e-9);
    }
  });
});
