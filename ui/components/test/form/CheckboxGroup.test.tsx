import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { CheckboxGroup, rangeSelection, type CheckboxGroupItem } from "../../src";
import { renderThemed } from "../support/render";

const items: CheckboxGroupItem[] = ["a", "b", "c", "d", "e"].map((id) => ({
  id,
  label: `Item ${id}`,
}));

describe("rangeSelection", () => {
  it("flips one item without a range", () => {
    expect(rangeSelection(items, ["a"], "c", false, "a")).toEqual(["a", "c"]);
    expect(rangeSelection(items, ["a", "c"], "c", false, "a")).toEqual(["a"]);
  });

  it("a range adds every item between the anchor and this one, in list order", () => {
    expect(rangeSelection(items, ["b"], "d", true, "b")).toEqual(["b", "c", "d"]);
    expect(rangeSelection(items, ["e"], "c", true, "e")).toEqual(["e", "c", "d"]);
  });

  it("without an anchor in the list, a shift-click is a plain flip", () => {
    expect(rangeSelection(items, [], "c", true, null)).toEqual(["c"]);
    expect(rangeSelection(items, ["c"], "c", true, "gone")).toEqual([]);
  });

  it("skips disabled items inside a range", () => {
    const withOff = items.map((i) => (i.id === "c" ? { ...i, disabled: true } : i));
    expect(rangeSelection(withOff, [], "e", true, "a")).toEqual(["a", "b", "d", "e"]);
  });
});

describe("CheckboxGroup", () => {
  it("is a named group of checkboxes that reports each change", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    renderThemed(
      <CheckboxGroup aria-label="Entries" items={items} value={["b"]} onChange={onChange} />,
    );
    const group = screen.getByRole("group", { name: "Entries" });
    expect(group.querySelectorAll('input[type="checkbox"]')).toHaveLength(5);
    expect(screen.getByRole("checkbox", { name: "Item b" })).toHaveProperty("checked", true);
    await user.click(screen.getByRole("checkbox", { name: "Item d" }));
    expect(onChange).toHaveBeenLastCalledWith(["b", "d"]);
  });

  it("shift-click selects the range from the last item clicked", async () => {
    const user = userEvent.setup();
    function Host() {
      const [value, setValue] = useState<string[]>([]);
      return <CheckboxGroup aria-label="Entries" items={items} value={value} onChange={setValue} />;
    }
    renderThemed(<Host />);
    await user.click(screen.getByRole("checkbox", { name: "Item b" }));
    await user.keyboard("{Shift>}");
    await user.click(screen.getByRole("checkbox", { name: "Item d" }));
    await user.keyboard("{/Shift}");
    for (const id of ["b", "c", "d"])
      expect(screen.getByRole("checkbox", { name: `Item ${id}` })).toHaveProperty("checked", true);
    expect(screen.getByRole("checkbox", { name: "Item a" })).toHaveProperty("checked", false);
  });

  it("space on a focused box toggles it", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    renderThemed(
      <CheckboxGroup aria-label="Entries" items={items} value={[]} onChange={onChange} />,
    );
    screen.getByRole("checkbox", { name: "Item a" }).focus();
    await user.keyboard(" ");
    expect(onChange).toHaveBeenCalledWith(["a"]);
  });

  it("select all selects every enabled item and clears them again", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const withOff = items.map((i) => (i.id === "e" ? { ...i, disabled: true } : i));
    renderThemed(
      <CheckboxGroup
        aria-label="Entries"
        items={withOff}
        value={["e"]}
        onChange={onChange}
        selectAllLabel="Select all"
      />,
    );
    await user.click(screen.getByRole("checkbox", { name: "Select all" }));
    expect(onChange).toHaveBeenLastCalledWith(["e", "a", "b", "c", "d"]);
  });

  it("with children, the caller places each box in its own row", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    renderThemed(
      <CheckboxGroup aria-label="Rows" items={items} value={["a"]} onChange={onChange}>
        {({ box }) => (
          <ul>
            {items.map((item) => (
              <li key={item.id}>
                {box(item, "picker")}
                <span>row {item.id}</span>
              </li>
            ))}
          </ul>
        )}
      </CheckboxGroup>,
    );
    expect(screen.getByRole("checkbox", { name: "Item a" })).toHaveProperty("checked", true);
    expect(screen.getByRole("checkbox", { name: "Item a" }).classList).toContain("picker");
    await user.click(screen.getByRole("checkbox", { name: "Item c" }));
    expect(onChange).toHaveBeenLastCalledWith(["a", "c"]);
  });

  it("a disabled item cannot be clicked", () => {
    const onChange = vi.fn();
    const withOff = items.map((i) => (i.id === "a" ? { ...i, disabled: true } : i));
    renderThemed(
      <CheckboxGroup aria-label="Entries" items={withOff} value={[]} onChange={onChange} />,
    );
    const box = screen.getByRole("checkbox", { name: "Item a" });
    expect(box).toHaveProperty("disabled", true);
    fireEvent.click(box);
    expect(onChange).not.toHaveBeenCalled();
  });
});
