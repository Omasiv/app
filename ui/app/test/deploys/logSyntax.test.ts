import { expect, test } from "vitest";
import { highlightLine } from "../../src/deploys/logSyntax";

test("marks errors, warnings, commands and successes as whole lines", () => {
  expect(highlightLine("Error: build failed").tone).toBe("err");
  expect(highlightLine("npm warn deprecated foo@1.0.0").tone).toBe("warn");
  expect(highlightLine("$ pnpm run build").tone).toBe("cmd");
  expect(highlightLine("✓ built in 4.2s").tone).toBe("ok");
  expect(highlightLine("plain text here").tone).toBeUndefined();
});

test("picks out URLs, paths, durations and versions inside a line", () => {
  const l = highlightLine(
    "Fetched https://registry.npmjs.org/x in 120ms from src/pages/index.astro v1.2.3",
  );
  const kinds = (k: string) =>
    l.pieces.filter((p) => p.kinds.includes(k as never)).map((p) => p.text);
  expect(kinds("url")).toEqual(["https://registry.npmjs.org/x"]);
  expect(kinds("time")).toEqual(["120ms"]);
  expect(kinds("path")).toEqual(["src/pages/index.astro"]);
  expect(kinds("num")).toEqual(["v1.2.3"]);
});

test("keeps the colours the tool wrote and removes the codes", () => {
  const l = highlightLine("\u001b[31mfailed\u001b[0m to \u001b[1mbuild\u001b[0m");
  expect(l.pieces.map((p) => p.text).join("")).toBe("failed to build");
  expect(l.pieces[0]!.kinds).toContain("red");
  expect(l.pieces[2]!.kinds).toContain("bold");
  expect(l.tone).toBe("err");
});

test("never loses text", () => {
  for (const s of ["", "  ", "a/b.c", "\u001b[2K\u001b[1Gready", "1.2.3.4", "https://x.y/z)"]) {
    expect(
      highlightLine(s)
        .pieces.map((p) => p.text)
        .join(""),
    ).toBe(s.replace(/\u001b\[[0-9;?]*[A-Za-ln-z]/g, ""));
  }
});
