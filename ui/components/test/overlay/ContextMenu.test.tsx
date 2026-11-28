import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { ContextMenu } from "../../src";
import { renderThemed } from "../support/render";

describe("ContextMenu", () => {
  it("opens at a right-click and runs the chosen action, then closes", () => {
    const onSelect = vi.fn();
    renderThemed(
      <ContextMenu label="Row actions" items={[{ label: "Mark as read", onSelect }]}>
        <button>Row</button>
      </ContextMenu>,
    );
    expect(screen.queryByRole("menu")).toBeNull();
    fireEvent.contextMenu(screen.getByText("Row"), { clientX: 20, clientY: 30 });
    expect(screen.getByRole("menu", { name: "Row actions" })).toBeTruthy();
    fireEvent.click(screen.getByRole("menuitem", { name: "Mark as read" }));
    expect(onSelect).toHaveBeenCalledOnce();
    expect(screen.queryByRole("menu")).toBeNull();
  });

  it("claims Escape, so a screen's own Escape listener sees it handled", () => {
    // A screen's Escape command listens on the window from the start, before any menu opens.
    const seen: boolean[] = [];
    const later = (ev: KeyboardEvent) => {
      if (ev.key === "Escape") seen.push(ev.defaultPrevented);
    };
    window.addEventListener("keydown", later);
    try {
      renderThemed(
        <ContextMenu label="A" items={[{ label: "One", onSelect: () => {} }]}>
          <button>A</button>
        </ContextMenu>,
      );
      fireEvent.contextMenu(screen.getByText("A"));
      fireEvent.keyDown(window, { key: "Escape" });
      expect(screen.queryByRole("menu")).toBeNull();
      expect(seen).toEqual([true]);
      // With no menu open, Escape is left alone for the screen.
      fireEvent.keyDown(window, { key: "Escape" });
      expect(seen).toEqual([true, false]);
    } finally {
      window.removeEventListener("keydown", later);
    }
  });

  it("closes on Escape and leaves the system menu alone with no items", () => {
    renderThemed(
      <>
        <ContextMenu label="A" items={[{ label: "One", onSelect: () => {} }]}>
          <button>A</button>
        </ContextMenu>
        <ContextMenu label="B" items={[]}>
          <button>B</button>
        </ContextMenu>
      </>,
    );
    fireEvent.contextMenu(screen.getByText("A"));
    fireEvent.keyDown(window, { key: "Escape" });
    expect(screen.queryByRole("menu")).toBeNull();
    expect(fireEvent.contextMenu(screen.getByText("B"))).toBe(true);
    expect(screen.queryByRole("menu")).toBeNull();
  });
});
