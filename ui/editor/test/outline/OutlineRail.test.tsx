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
