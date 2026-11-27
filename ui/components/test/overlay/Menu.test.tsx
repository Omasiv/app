import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Menu } from "../../src";
import { renderThemed } from "../support/render";

const items = (rename = vi.fn(), del = vi.fn()) => [
  { label: "Rename", onSelect: rename },
  { label: "Duplicate", onSelect: vi.fn(), disabled: true, title: "Save first" },
  { label: "Delete", onSelect: del, danger: true },
];

describe("Menu", () => {
  it("opens from a named kebab, focuses the first item, and a pick runs it and closes", async () => {
    const user = userEvent.setup();
    const rename = vi.fn();
    renderThemed(<Menu label="More actions" items={items(rename)} />);
    const trigger = screen.getByRole("button", { name: "More actions" });
    expect(trigger.getAttribute("aria-haspopup")).toBe("menu");
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    await user.click(trigger);
    const menu = await screen.findByRole("menu", { name: "More actions" });
    expect(menu).toBeTruthy();
    expect(parseFloat(getComputedStyle(menu).maxHeight)).toBeGreaterThan(0);
    expect(getComputedStyle(menu).overflowY).toBe("auto");
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Rename" })),
    );
    await user.keyboard("{Enter}");
    expect(rename).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
  });
  it("arrows skip disabled items and wrap; Escape closes", async () => {
    const user = userEvent.setup();
    const del = vi.fn();
    renderThemed(<Menu label="More actions" items={items(vi.fn(), del)} />);
    await user.click(screen.getByRole("button", { name: "More actions" }));
    await screen.findByRole("menu");
    const dup = screen.getByRole("menuitem", { name: "Duplicate" }) as HTMLButtonElement;
    expect(dup.disabled).toBe(true);
    expect(dup.title).toBe("Save first");
    await waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Rename" })),
    );
    await user.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Delete" }));
    await user.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Rename" }));
    await user.keyboard("{ArrowUp}");
    expect(document.activeElement).toBe(screen.getByRole("menuitem", { name: "Delete" }));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    expect(del).not.toHaveBeenCalled();
  });
  it("can use its own trigger content", async () => {
    renderThemed(<Menu label="Mark read" trigger="Mark read" items={items()} />);
    expect(screen.getByRole("button", { name: "Mark read" }).textContent).toContain("Mark read");
  });
  it("does not open while disabled", async () => {
    const user = userEvent.setup();
    renderThemed(<Menu label="Mark read" trigger="Mark read" disabled items={items()} />);
    const t = screen.getByRole("button", { name: "Mark read" }) as HTMLButtonElement;
    expect(t.disabled).toBe(true);
    await user.click(t);
    expect(screen.queryByRole("menu")).toBeNull();
  });
});
