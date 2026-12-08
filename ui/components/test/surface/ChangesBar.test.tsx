import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { ChangesBar } from "../../src";
import { renderThemed } from "../support/render";

describe("ChangesBar", () => {
  it("names the pending changes and expands to list them", () => {
    renderThemed(
      <ChangesBar
        summary="2 changes to save"
        changes={["Add posts", "Remove notes"]}
        onSave={vi.fn()}
      />,
    );
    const toggle = screen.getByRole("button", { name: "2 changes to save" });
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("Add posts")).toBeNull();
    fireEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("Add posts")).toBeTruthy();
    expect(screen.getByText("Remove notes")).toBeTruthy();
  });

  it("saves, and discards only when it can", () => {
    const onSave = vi.fn();
    const onDiscard = vi.fn();
    renderThemed(<ChangesBar summary="Unsaved changes" onSave={onSave} onDiscard={onDiscard} />);
    fireEvent.click(screen.getByRole("button", { name: "Discard changes" }));
    fireEvent.click(screen.getByRole("button", { name: "Save changes" }));
    expect(onDiscard).toHaveBeenCalledTimes(1);
    expect(onSave).toHaveBeenCalledTimes(1);
  });

  it("leaves Discard out when there is nothing to throw away", () => {
    renderThemed(<ChangesBar summary="Unsaved changes" onSave={vi.fn()} />);
    expect(screen.queryByRole("button", { name: "Discard changes" })).toBeNull();
    expect(screen.getByRole("button", { name: "Save changes" })).toBeTruthy();
  });

  it("shows that it is saving and holds both buttons while busy", () => {
    renderThemed(
      <ChangesBar summary="Unsaved changes" busy onSave={vi.fn()} onDiscard={vi.fn()} />,
    );
    const save = screen.getByRole("button", { name: "Saving…" });
    expect((save as HTMLButtonElement).disabled).toBe(true);
    expect(
      (screen.getByRole("button", { name: "Discard changes" }) as HTMLButtonElement).disabled,
    ).toBe(true);
  });
});
