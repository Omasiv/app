import { describe, expect, it } from "vitest";
import { formatKeys } from "../../src";

describe("formatKeys", () => {
  it("uses symbols on macOS", () => {
    expect(formatKeys("$mod+Shift+k", "mac")).toBe("⌘⇧K");
    expect(formatKeys("$mod+[", "mac")).toBe("⌘[");
    expect(formatKeys("Alt+Enter", "mac")).toBe("⌥↩");
  });
  it("uses words elsewhere", () => {
    expect(formatKeys("$mod+Shift+k", "other")).toBe("Ctrl+Shift+K");
    expect(formatKeys("$mod+\\", "other")).toBe("Ctrl+\\");
  });
});
