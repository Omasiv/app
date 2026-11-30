import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ShortcutField } from "../../src";
import { renderThemed } from "../support/render";

describe("ShortcutField", () => {
  it("records a key with a modifier and passes it as an accelerator", async () => {
    const onRecord = vi.fn();
    renderThemed(<ShortcutField label="Capture shortcut" value="" onRecord={onRecord} />);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
    fireEvent.keyDown(await screen.findByRole("group", { name: "Shortcut recorder" }), {
      code: "KeyN",
      key: "n",
      metaKey: true,
      shiftKey: true,
    });
    expect(onRecord).toHaveBeenCalledWith("Cmd+Shift+N");
  });

  it("ignores a key without a modifier and keeps recording", async () => {
    const onRecord = vi.fn();
    renderThemed(<ShortcutField label="Capture shortcut" value="" onRecord={onRecord} />);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
    fireEvent.keyDown(await screen.findByRole("group", { name: "Shortcut recorder" }), {
      code: "KeyN",
      key: "n",
    });
    expect(onRecord).not.toHaveBeenCalled();
    expect(screen.getByRole("group", { name: "Shortcut recorder" })).toBeTruthy();
  });

  it("cancels on Escape and shows the value with a Clear button", async () => {
    const onClear = vi.fn();
    renderThemed(
      <ShortcutField
        label="Capture shortcut"
        value="Cmd+Alt+J"
        onRecord={() => {}}
        onClear={onClear}
      />,
    );
    expect(screen.getByRole("group", { name: "Cmd+Alt+J" })).toBeTruthy();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Clear shortcut" }));
    expect(onClear).toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
    fireEvent.keyDown(await screen.findByRole("group", { name: "Shortcut recorder" }), {
      code: "Escape",
      key: "Escape",
    });
    await waitFor(() =>
      expect(screen.queryByRole("group", { name: "Shortcut recorder" })).toBeNull(),
    );
  });

  it("shows the modifiers held as the keys go down, before a full shortcut", async () => {
    renderThemed(<ShortcutField label="Capture shortcut" value="" mac onRecord={() => {}} />);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
    fireEvent.keyDown(await screen.findByRole("group", { name: "Shortcut recorder" }), {
      code: "AltLeft",
      key: "Alt",
      altKey: true,
    });
    expect(screen.getByRole("group", { name: "Keys held" }).textContent).toBe("⌥…");
  });

  it("shows Alt as Option and the modifiers in Mac order for a saved value", () => {
    renderThemed(
      <ShortcutField label="Capture shortcut" value="Cmd+Shift+Alt+N" mac onRecord={() => {}} />,
    );
    expect(screen.getByRole("group", { name: "Cmd+Shift+Alt+N" }).textContent).toBe("⌥⇧⌘N");
  });
});
