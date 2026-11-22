import { describe, expect, it } from "vitest";
import { EditorState } from "@codemirror/state";
import { markdown } from "@codemirror/lang-markdown";
import { ensureSyntaxTree } from "@codemirror/language";
import { activeFormats } from "../../src/editor/actions";

const at = (doc: string, from: number, to = from) => {
  const state = EditorState.create({
    doc,
    selection: { anchor: from, head: to },
    extensions: [markdown()],
  });
  ensureSyntaxTree(state, state.doc.length, 1000);
  return [...activeFormats(state)].sort();
};

describe("activeFormats", () => {
  it("sees inline formats around the selection", () => {
    expect(at("a **bold** b", 4, 8)).toEqual(["bold"]);
    expect(at("a *it* b", 3, 5)).toEqual(["italic"]);
    expect(at("a `x` b", 3, 4)).toEqual(["code"]);
    expect(at("[t](u)", 1, 2)).toEqual(["link"]);
    expect(at("***both***", 4, 6)).toEqual(["bold", "italic"]);
  });
  it("is off when only part of the selection has it", () => {
    expect(at("a **bold** b", 0, 8)).toEqual([]);
  });
  it("sees the block the cursor is in", () => {
    expect(at("## Title", 4)).toEqual(["h2"]);
    expect(at("> said", 3)).toEqual(["quote"]);
    expect(at("- one", 3)).toEqual(["list"]);
    expect(at("1. one", 4)).toEqual(["olist"]);
    expect(at("```\ncode\n```", 6)).toEqual(["codeblock"]);
  });
});
