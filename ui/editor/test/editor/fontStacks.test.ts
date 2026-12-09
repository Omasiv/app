import { describe, expect, it } from "vitest";
import { familyStack, fontOptions, installedFamily } from "../../src/editor/editorPrefs";

describe("font families", () => {
  it("stacks an installed font by its quoted name, escaping quotes", () => {
    expect(familyStack(installedFamily("Avenir Next"))).toBe(
      "'Avenir Next', system-ui, sans-serif",
    );
    expect(familyStack(installedFamily("O'Neil Text"))).toBe(
      "'O\\'Neil Text', system-ui, sans-serif",
    );
  });

  it("lists the built-in faces first, then the installed ones", () => {
    const options = fontOptions(["Georgia"]);
    expect(options.map((o) => o.value)).toEqual([
      "sans",
      "serif",
      "charter",
      "palatino",
      "rounded",
      "mono",
      "installed:Georgia",
    ]);
    expect(options[6].style.fontFamily).toBe("'Georgia', system-ui, sans-serif");
  });
});
