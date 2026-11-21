import { describe, expect, it } from "vitest";
import { diffLines } from "../../../src/content/review";

const kinds = (ops: { kind: string }[]) => ops.map((o) => o.kind);

describe("diffLines", () => {
  it("identical text has no changes", () => {
    expect(diffLines("a\nb\nc\n", "a\nb\nc\n")).toEqual([]);
  });

  it("one replaced line is a deletion then an addition, with context", () => {
    const ops = diffLines("# T\nintro\nold\noutro\nend\n", "# T\nintro\nnew\noutro\nend\n");
    expect(ops).toEqual([
      { kind: "same", text: "# T" },
      { kind: "same", text: "intro" },
      { kind: "del", text: "old" },
      { kind: "add", text: "new" },
      { kind: "same", text: "outro" },
      { kind: "same", text: "end" },
    ]);
  });

  it("adds at the end and removes from the start", () => {
    expect(kinds(diffLines("a\nb", "a\nb\nc"))).toEqual(["same", "same", "add"]);
    expect(kinds(diffLines("x\na\nb", "a\nb"))).toEqual(["del", "same", "same"]);
  });

  it("CRLF and LF are the same text", () => {
    expect(diffLines("a\r\nb\r\n", "a\nb\n")).toEqual([]);
  });

  it("a trailing newline alone is not a change", () => {
    expect(diffLines("a\nb\n", "a\nb")).toEqual([]);
  });

  it("collapses long unchanged runs between changes into a gap", () => {
    const mid = Array.from({ length: 20 }, (_, i) => `m${i}`).join("\n");
    const ops = diffLines(`a\n${mid}\nz`, `A\n${mid}\nZ`);
    const gap = ops.find((o) => o.kind === "gap");
    expect(gap?.text).toBe("16 unchanged lines");
    expect(ops.filter((o) => o.kind === "same")).toHaveLength(4);
  });

  it("20,000 lines with a few edits finishes quickly", () => {
    const base = Array.from({ length: 20_000 }, (_, i) => `line ${i}`);
    const edited = [...base];
    edited[10_000] = "changed";
    const t = performance.now();
    const ops = diffLines(base.join("\n"), edited.join("\n"));
    expect(performance.now() - t).toBeLessThan(500);
    expect(ops.filter((o) => o.kind === "add" || o.kind === "del")).toHaveLength(2);
  });

  it("two completely different huge bodies are shown as replaced, not hung on", () => {
    const a = Array.from({ length: 20_000 }, (_, i) => `a${i}`).join("\n");
    const b = Array.from({ length: 20_000 }, (_, i) => `b${i}`).join("\n");
    const t = performance.now();
    const ops = diffLines(a, b);
    expect(performance.now() - t).toBeLessThan(500);
    expect(ops.filter((o) => o.kind === "del")).toHaveLength(20_000);
    expect(ops.filter((o) => o.kind === "add")).toHaveLength(20_000);
  });

  it("a long body with an edit near each end is two small changes, not a rewrite", () => {
    const base = Array.from({ length: 3000 }, (_, i) => `line ${i}`);
    const edited = [...base];
    edited[5] = "fixed typo";
    edited.push("a new closing paragraph");
    const t = performance.now();
    const ops = diffLines(base.join("\n"), edited.join("\n"));
    expect(performance.now() - t).toBeLessThan(500);
    expect(ops.filter((o) => o.kind === "del").map((o) => o.text)).toEqual(["line 5"]);
    expect(ops.filter((o) => o.kind === "add").map((o) => o.text)).toEqual([
      "fixed typo",
      "a new closing paragraph",
    ]);
    expect(ops.length).toBeLessThan(20);
  });

  it("empty to text and text to empty", () => {
    expect(kinds(diffLines("", "a\nb"))).toEqual(["add", "add"]);
    expect(kinds(diffLines("a\nb", ""))).toEqual(["del", "del"]);
  });
});
