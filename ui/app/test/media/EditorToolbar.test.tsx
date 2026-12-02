import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { EditorToolbar } from "../../src/media/editor";

const base = {
  flipH: false,
  flipV: false,
  onRotate: () => {},
  onFlipH: () => {},
  onFlipV: () => {},
};

test("the tool bar lists rotate and flip, then the four tools in order", () => {
  render(<EditorToolbar {...base} value="crop" changed={new Set()} onChange={() => {}} />);
  const bar = within(screen.getByRole("toolbar", { name: "Image tools" }));
  expect(bar.getAllByRole("button").map((b) => b.getAttribute("aria-label"))).toEqual([
    "Rotate left",
    "Rotate right",
    "Flip horizontally",
    "Flip vertically",
    "Crop",
    "Size",
    "Frame",
    "Output",
  ]);
});

test("choosing a tool opens it; choosing the open tool closes it", async () => {
  const onChange = vi.fn();
  render(<EditorToolbar {...base} value="crop" changed={new Set()} onChange={onChange} />);
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Crop" }));
  expect(onChange).toHaveBeenLastCalledWith(null);
  await user.click(screen.getByRole("button", { name: "Frame" }));
  expect(onChange).toHaveBeenLastCalledWith("frame");
});

test("a tool with changes is marked, and the open tool is pressed", () => {
  render(
    <EditorToolbar
      {...base}
      value="size"
      changed={new Set(["crop", "size"])}
      onChange={() => {}}
    />,
  );
  expect(screen.getByRole("button", { name: "Crop, changed" })).toBeTruthy();
  expect(screen.getByRole("button", { name: "Size, changed" }).getAttribute("aria-pressed")).toBe(
    "true",
  );
  expect(screen.getByRole("button", { name: "Frame" }).getAttribute("aria-pressed")).toBe("false");
});

test("rotate and flip are actions, and flip shows its state", async () => {
  const onRotate = vi.fn();
  const onFlipH = vi.fn();
  render(
    <EditorToolbar
      {...base}
      flipH
      value={null}
      changed={new Set()}
      onChange={() => {}}
      onRotate={onRotate}
      onFlipH={onFlipH}
    />,
  );
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Rotate right" }));
  expect(onRotate).toHaveBeenLastCalledWith(90);
  await user.click(screen.getByRole("button", { name: "Flip horizontally" }));
  expect(onFlipH).toHaveBeenCalledTimes(1);
  expect(
    screen.getByRole("button", { name: "Flip horizontally" }).getAttribute("aria-pressed"),
  ).toBe("true");
});
