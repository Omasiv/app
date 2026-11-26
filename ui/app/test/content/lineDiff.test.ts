import { expect, test } from "vitest";
import { hunks, lineDiff } from "../../src/content/lineDiff";

test("a replacement preserves surrounding lines and the final newline", () => {
  expect(lineDiff("one\nold\nthree\n", "one\nnew\nthree\n")).toEqual([
    { kind: "same", text: "one" },
    { kind: "del", text: "old" },
    { kind: "add", text: "new" },
    { kind: "same", text: "three" },
    { kind: "same", text: "" },
  ]);
});

test("hunks keep context around changes and fold the remaining lines", () => {
  const diff = lineDiff("a\nb\nc\nd\ne\nf\ng", "a\nb\nc\nnew\ne\nf\ng");
  expect(hunks(diff, 1)).toEqual([
    { kind: "gap", count: 2 },
    {
      kind: "lines",
      lines: [
        { kind: "same", text: "c" },
        { kind: "del", text: "d" },
        { kind: "add", text: "new" },
        { kind: "same", text: "e" },
      ],
    },
    { kind: "gap", count: 2 },
  ]);
  expect(hunks(lineDiff("unchanged", "unchanged"))).toEqual([{ kind: "gap", count: 1 }]);
});

test("large bodies use a complete replacement without losing lines", () => {
  const before = Array.from({ length: 2001 }, (_, n) => `old ${n}`).join("\n");
  const after = Array.from({ length: 2001 }, (_, n) => `new ${n}`).join("\n");
  const diff = lineDiff(before, after);
  expect(
    diff
      .filter((line) => line.kind === "del")
      .map((line) => line.text)
      .join("\n"),
  ).toBe(before);
  expect(
    diff
      .filter((line) => line.kind === "add")
      .map((line) => line.text)
      .join("\n"),
  ).toBe(after);
});
