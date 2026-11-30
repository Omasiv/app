import { describe, expect, it } from "vitest";
import { acceleratorFromKeys } from "../../src/form/shortcut";

const none = { metaKey: false, ctrlKey: false, altKey: false, shiftKey: false };

describe("acceleratorFromKeys", () => {
  it("names the key with its modifiers in shell order", () => {
    expect(
      acceleratorFromKeys({ code: "KeyN", key: "n", ...none, metaKey: true, shiftKey: true }),
    ).toBe("Cmd+Shift+N");
    expect(
      acceleratorFromKeys({ code: "KeyJ", key: "j", ...none, ctrlKey: true, altKey: true }),
    ).toBe("Ctrl+Alt+J");
  });

  it("accepts digits, function keys and Space", () => {
    expect(acceleratorFromKeys({ code: "Digit1", key: "1", ...none, metaKey: true })).toBe("Cmd+1");
    expect(acceleratorFromKeys({ code: "F5", key: "F5", ...none, metaKey: true })).toBe("Cmd+F5");
    expect(acceleratorFromKeys({ code: "Space", key: " ", ...none, altKey: true })).toBe(
      "Alt+Space",
    );
  });

  it("refuses a key without a modifier", () => {
    expect(acceleratorFromKeys({ code: "KeyN", key: "n", ...none })).toBeNull();
  });

  it("refuses a modifier pressed on its own", () => {
    expect(
      acceleratorFromKeys({ code: "MetaLeft", key: "Meta", ...none, metaKey: true }),
    ).toBeNull();
  });

  it("refuses keys the app cannot register", () => {
    expect(acceleratorFromKeys({ code: "Enter", key: "Enter", ...none, metaKey: true })).toBeNull();
    expect(acceleratorFromKeys({ code: "Slash", key: "/", ...none, metaKey: true })).toBeNull();
  });
});
