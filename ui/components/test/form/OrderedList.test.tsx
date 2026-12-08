import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { OrderedList } from "../../src/form";
import { renderThemed as render } from "../support/render";

const items = [
  { id: "a", label: "Alpha" },
  { id: "b", label: "Beta" },
  { id: "c", label: "Gamma" },
];

describe("OrderedList", () => {
  it("shows the rows in order, each with a grip and a remove button", () => {
    render(<OrderedList label="Columns" items={items} onReorder={() => {}} onRemove={() => {}} />);
    const rows = screen.getAllByRole("listitem");
    expect(rows.map((r) => r.textContent)).toEqual([
      expect.stringContaining("Alpha"),
      expect.stringContaining("Beta"),
      expect.stringContaining("Gamma"),
    ]);
    expect(screen.getByRole("button", { name: "Reorder Beta" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Remove Beta" })).toBeTruthy();
  });

  it("removes the row whose button is pressed", async () => {
    const user = userEvent.setup();
    const onRemove = vi.fn();
    render(<OrderedList label="Columns" items={items} onReorder={() => {}} onRemove={onRemove} />);
    await user.click(screen.getByRole("button", { name: "Remove Beta" }));
    expect(onRemove).toHaveBeenCalledWith("b");
  });

  it("offers no removal at the minimum count", () => {
    render(
      <OrderedList
        label="Columns"
        items={[{ id: "a", label: "Alpha" }]}
        minItems={1}
        onReorder={() => {}}
        onRemove={() => {}}
      />,
    );
    expect(
      (screen.getByRole("button", { name: "Remove Alpha" }) as HTMLButtonElement).disabled,
    ).toBe(true);
  });

  it("is named for screen readers", () => {
    render(
      <OrderedList
        label="Entry list columns"
        items={items}
        onReorder={() => {}}
        onRemove={() => {}}
      />,
    );
    expect(screen.getByRole("list", { name: "Entry list columns" })).toBeTruthy();
  });
});
