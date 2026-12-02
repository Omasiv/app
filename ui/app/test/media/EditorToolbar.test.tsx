import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { EditorToolbar } from "../../src/media/editor";

test("the tool bar lists the five tools in order", () => {
  render(<EditorToolbar value="crop" onChange={() => {}} />);
  expect(screen.getByRole("radiogroup", { name: "Tools" })).toBeTruthy();
  expect(screen.getAllByRole("radio").map((r) => r.getAttribute("aria-label"))).toEqual([
    "Crop",
    "Size",
    "Frame",
    "Background",
    "Output",
  ]);
});

test("choosing a tool opens it; choosing the open tool closes it", async () => {
  const onChange = vi.fn();
  render(<EditorToolbar value="crop" onChange={onChange} />);
  const user = userEvent.setup();
  await user.click(screen.getByRole("radio", { name: "Crop" }));
  expect(onChange).toHaveBeenLastCalledWith(null);
  await user.click(screen.getByRole("radio", { name: "Frame" }));
  expect(onChange).toHaveBeenLastCalledWith("frame");
});
