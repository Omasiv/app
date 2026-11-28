import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RowButton } from "../../src";
import { renderThemed } from "../support/render";

describe("RowButton", () => {
  it("keeps pressed actions as buttons and forwards modifier clicks", async () => {
    const onClick = vi.fn();
    renderThemed(
      <RowButton pressed onClick={onClick}>
        Entry
      </RowButton>,
    );
    const button = screen.getByRole("button", { name: "Entry", pressed: true });
    expect(button.getAttribute("role")).toBeNull();
    fireEvent.click(button, { ctrlKey: true });
    expect(onClick.mock.calls[0]?.[0].ctrlKey).toBe(true);
  });

  it("forwards focus refs and listbox option semantics", () => {
    const ref = vi.fn();
    renderThemed(
      <div role="listbox" aria-label="Items">
        <RowButton role="option" aria-selected buttonRef={ref} tabIndex={-1}>
          Saved item
        </RowButton>
      </div>,
    );
    const option = screen.getByRole("option", { name: "Saved item", selected: true });
    expect(option.tabIndex).toBe(-1);
    expect(ref).toHaveBeenLastCalledWith(option);
  });

  it("runs mouse down before the subsequent press", async () => {
    const order: string[] = [];
    renderThemed(
      <RowButton
        onMouseDown={(event) => {
          order.push("down");
          event.preventDefault();
        }}
        onPress={() => order.push("press")}
      >
        Suggestion
      </RowButton>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Suggestion" }));
    expect(order).toEqual(["down", "press"]);
  });
});
