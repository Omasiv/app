import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { OutlineRail } from "../../src/outline/OutlineRail";
import { outline } from "../../src/outline/outline";

test("selects the heading at its Markdown source line", async () => {
  const items = outline("# Intro\n\ntext\n\n## Details\n");
  const onSelect = vi.fn();
  render(<OutlineRail items={items} onSelect={onSelect} />);

  const rail = screen.getByRole("navigation", { name: "Outline" });
  await userEvent.setup().click(within(rail).getByRole("button", { name: "Details" }));
  expect(onSelect).toHaveBeenCalledWith(expect.objectContaining({ text: "Details", line: 5 }));
});

test.each([
  [1, null],
  [3, "Intro"],
  [6, "Intro"],
  [7, "Details"],
  [20, "Details"],
  [undefined, null],
])("marks the heading containing source line %s", (currentLine, name) => {
  const items = outline("preamble\n\n# Intro\n\ntext\n\n## Details\n");
  const { container } = render(
    <OutlineRail items={items} currentLine={currentLine} onSelect={() => {}} />,
  );
  const current = container.querySelectorAll('[aria-current="location"]');
  if (name === null) expect(current).toHaveLength(0);
  else {
    expect(current).toHaveLength(1);
    expect(current[0]).toBe(screen.getByRole("button", { name }));
  }
});

test("moves the current heading when the cursor changes and hides an empty outline", () => {
  const items = outline("# Intro\n\n## Details\n");
  const { rerender } = render(<OutlineRail items={items} currentLine={1} onSelect={() => {}} />);
  expect(screen.getByRole("button", { name: "Intro" }).getAttribute("aria-current")).toBe(
    "location",
  );
  rerender(<OutlineRail items={items} currentLine={3} onSelect={() => {}} />);
  expect(screen.getByRole("button", { name: "Intro" }).hasAttribute("aria-current")).toBe(false);
  expect(screen.getByRole("button", { name: "Details" }).getAttribute("aria-current")).toBe(
    "location",
  );
  rerender(<OutlineRail items={[]} currentLine={3} onSelect={() => {}} />);
  expect(screen.queryByRole("navigation", { name: "Outline" })).toBeNull();
});
