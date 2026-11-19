import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { MediaItem } from "@pressroom/bridge";
import { AltTextEditor, FocalPointPicker, MediaDetail, MediaGrid, PickFromMedia } from "../../src/media";

const asset: MediaItem = {
  id: "git:static/img/a.jpg", path: "static/img/a.jpg", source: "repo",
  targets: ["default"], kind: "image", size: null, exists: true,
  versions: [{ rev: "tip", draft: "posts/draft" }], usage: [],
  metadata: { alt: null, focal: null }, metadataBase: "tip",
};

test("selects an asset by keyboard", async () => {
  const onSelect = vi.fn();
  render(<MediaGrid items={[asset]} onSelect={onSelect} />);
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard("{Enter}");
  expect(onSelect).toHaveBeenCalledWith(asset);
});

test("blocks assets from another draft", async () => {
  const onPick = vi.fn();
  render(<PickFromMedia items={[asset]} entryPath="posts/other.md" draft="posts/other" onPick={onPick} />);
  expect((screen.getByRole("button", { name: "a.jpg" }) as HTMLButtonElement).disabled).toBe(true);
  await userEvent.setup().tab();
  await userEvent.setup().keyboard("{Enter}");
  expect(onPick).not.toHaveBeenCalled();
});

test("shows unknown byte size and incomplete inventory", () => {
  render(<MediaDetail item={asset} targetStatuses={[{ target: "default", complete: false, reason: "storage unavailable" }]} />);
  expect(screen.getByText("Size unknown")).toBeTruthy();
  expect(screen.getByText(/storage unavailable/)).toBeTruthy();
});

test("sets an explicitly empty alt default", async () => {
  const onChange = vi.fn();
  render(<AltTextEditor value={null} onChange={onChange} />);
  await userEvent.setup().click(screen.getByRole("checkbox", { name: "Use default alt text" }));
  expect(onChange).toHaveBeenCalledWith("");
});

test("exposes a keyboard-focusable focal point range", async () => {
  const onChange = vi.fn();
  render(<FocalPointPicker value={{ x: 0.99, y: 0.4 }} onChange={onChange} />);
  const user = userEvent.setup();
  await user.tab();
  expect(document.activeElement).toBe(screen.getByRole("slider", { name: "Horizontal position" }));
  expect(screen.getByRole("slider", { name: "Horizontal position" }).getAttribute("max")).toBe("1");
  expect(screen.getByRole("slider", { name: "Horizontal position" }).getAttribute("step")).toBe("0.01");
  expect(onChange).not.toHaveBeenCalled();
});

test("cannot pick a published asset deleted in the destination draft", () => {
  const deleted: MediaItem = {
    ...asset,
    versions: [{ rev: "main" }, { rev: "tip", draft: "posts/draft", deleted: true }],
  };
  render(<PickFromMedia items={[deleted]} entryPath="posts/draft.md" draft="posts/draft" onPick={vi.fn()} />);
  expect((screen.getByRole("button", { name: "a.jpg" }) as HTMLButtonElement).disabled).toBe(true);
});

test("uses metadata from the destination draft's copy", async () => {
  const onPick = vi.fn();
  const item: MediaItem = {
    ...asset,
    url: "/media/a.jpg",
    versions: [
      { rev: "first", draft: "posts/first", metadata: { alt: "First", focal: null } },
      { rev: "second", draft: "posts/second", metadata: { alt: "Second", focal: null } },
    ],
  };
  render(<PickFromMedia items={[item]} entryPath="posts/second.md" draft="posts/second" onPick={onPick} />);
  await userEvent.setup().click(screen.getByRole("button", { name: "a.jpg" }));
  expect(onPick).toHaveBeenCalledWith(expect.objectContaining({ alt: "Second", url: "/media/a.jpg" }));
});
