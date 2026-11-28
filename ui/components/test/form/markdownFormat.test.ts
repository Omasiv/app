import { describe, expect, it } from "vitest";
import {
  applyAction,
  continueList,
  insertLink,
  shortcutAction,
  togglePrefix,
  wrapSelection,
  type FormatAction,
  type FormatResult,
} from "../../src/form/markdownFormat";

type Case = [name: string, input: [string, number, number, string], want: FormatResult];

function r(value: string, selectionStart: number, selectionEnd: number): FormatResult {
  return { value, selectionStart, selectionEnd };
}

describe("wrapSelection", () => {
  const cases: Case[] = [
    ["wraps the selection", ["hello world", 0, 5, "**"], r("**hello** world", 2, 7)],
    ["inserts the pair with no selection", ["ab", 1, 1, "**"], r("a****b", 3, 3)],
    ["inserts an empty code span at the caret", ["", 0, 0, "`"], r("``", 1, 1)],
    ["unwraps a selection that includes its markers", ["**bold**", 0, 8, "**"], r("bold", 0, 4)],
    ["unwraps a selection between its markers", ["**bold**", 2, 6, "**"], r("bold", 0, 4)],
    ["toggles off a caret between a pair", ["****", 2, 2, "**"], r("", 0, 0)],
    ["wraps a word in italics", ["a b", 2, 3, "*"], r("a *b*", 3, 4)],
    ["unwraps italics between single stars", ["*x*", 1, 2, "*"], r("x", 0, 1)],
    ["does not read a bold pair as italics", ["**x**", 2, 3, "*"], r("***x***", 3, 4)],
    ["wraps code", ["run it", 0, 3, "`"], r("`run` it", 1, 4)],
    ["keeps the text around a multi-line selection", ["a\nb", 0, 3, "*"], r("*a\nb*", 1, 4)],
  ];
  it.each(cases)("%s", (_name, [value, s, e, marker], want) => {
    expect(wrapSelection(value, s, e, marker)).toEqual(want);
  });
});

describe("togglePrefix", () => {
  const cases: Case[] = [
    ["adds a bullet to each selected line", ["one\ntwo", 0, 7, "- "], r("- one\n- two", 2, 11)],
    [
      "removes the bullet when every line has it",
      ["- one\n- two", 0, 11, "- "],
      r("one\ntwo", 0, 7),
    ],
    [
      "leaves blank lines alone in a multi-line selection",
      ["a\n\nb", 0, 4, "- "],
      r("- a\n\n- b", 2, 8),
    ],
    ["adds a heading to the caret's line", ["one\ntwo", 5, 5, "## "], r("one\n## two", 8, 8)],
    [
      "does not touch the line a selection ends at the start of",
      ["one\ntwo", 0, 4, "> "],
      r("> one\ntwo", 2, 5),
    ],
    ["adds a prefix to an empty line", ["", 0, 0, "- "], r("- ", 2, 2)],
    ["quotes a line", ["said", 0, 0, "> "], r("> said", 2, 2)],
  ];
  it.each(cases)("%s", (_name, [value, s, e, prefix], want) => {
    expect(togglePrefix(value, s, e, prefix)).toEqual(want);
  });
});

describe("insertLink", () => {
  const cases: [string, [string, number, number, string?], FormatResult][] = [
    ["inserts a placeholder link and selects the url", ["", 0, 0], r("[text](url)", 7, 10)],
    ["makes the selection the link text", ["see docs", 4, 8], r("see [docs](url)", 11, 14)],
    [
      "uses the url it is given",
      ["", 0, 0, "https://example.com"],
      r("[text](https://example.com)", 7, 26),
    ],
  ];
  it.each(cases)("%s", (_name, [value, s, e, url], want) => {
    expect(url === undefined ? insertLink(value, s, e) : insertLink(value, s, e, url)).toEqual(
      want,
    );
  });
});

describe("continueList", () => {
  const cases: [string, [string, number, number], FormatResult | null][] = [
    ["continues a bullet", ["- a", 3, 3], r("- a\n- ", 6, 6)],
    ["keeps the indent of a nested bullet", ["  - a", 5, 5], r("  - a\n  - ", 10, 10)],
    ["ends the list on an empty item", ["- ", 2, 2], r("", 0, 0)],
    ["ends the list mid-document", ["a\n- ", 4, 4], r("a\n", 2, 2)],
    ["leaves a plain line to Enter", ["plain", 5, 5], null],
    ["leaves a selection to Enter", ["- a", 0, 3], null],
  ];
  it.each(cases)("%s", (_name, [value, s, e], want) => {
    expect(continueList(value, s, e)).toEqual(want);
  });
});

describe("shortcutAction", () => {
  const cases: [string, ReturnType<typeof shortcutAction>][] = [
    ["b", "bold"],
    ["B", "bold"],
    ["i", "italic"],
    ["k", "link"],
    ["j", null],
    ["Enter", null],
  ];
  it.each(cases)("maps %s", (key, want) => {
    expect(shortcutAction(key)).toBe(want);
  });
});

describe("applyAction", () => {
  const cases: [FormatAction, FormatResult][] = [
    ["bold", wrapSelection("x", 0, 1, "**")],
    ["italic", wrapSelection("x", 0, 1, "*")],
    ["code", wrapSelection("x", 0, 1, "`")],
    ["link", insertLink("x", 0, 1)],
    ["heading", togglePrefix("x", 0, 1, "## ")],
    ["list", togglePrefix("x", 0, 1, "- ")],
    ["quote", togglePrefix("x", 0, 1, "> ")],
  ];
  it.each(cases)("%s runs its helper on the selection", (action, want) => {
    expect(applyAction(action, "x", 0, 1)).toEqual(want);
  });
});
