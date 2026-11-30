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
    await user.click(screen.getByRole("button", { name: "Record shortcut" }));
    fireEvent.keyDown(await screen.findByRole("textbox", { name: "Shortcut recorder" }), {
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
    await user.click(screen.getByRole("button", { name: "Record shortcut" }));
    fireEvent.keyDown(await screen.findByRole("textbox", { name: "Shortcut recorder" }), {
      code: "KeyN",
      key: "n",
    });
    expect(onRecord).not.toHaveBeenCalled();
    expect(screen.getByRole("textbox", { name: "Shortcut recorder" })).toBeTruthy();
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
    expect(screen.getByText("Cmd+Alt+J")).toBeTruthy();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Clear" }));
    expect(onClear).toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Record shortcut" }));
    fireEvent.keyDown(await screen.findByRole("textbox", { name: "Shortcut recorder" }), {
      code: "Escape",
      key: "Escape",
    });
    await waitFor(() =>
      expect(screen.queryByRole("textbox", { name: "Shortcut recorder" })).toBeNull(),
    );
  });
});
