import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Entry } from "@pressroom/bridge";
import { EntryBanners, type EntryBannersProps } from "../../src/content/EntryBanners";
import { renderScreen } from "../support/render";

const entry: Entry = {
  ref: { collection: "posts", path: "content/posts/hello.md" },
  slug: "hello",
  fields: {},
  keys: [],
  body: "",
  format: "yaml-frontmatter",
  source: "draft",
  base: "rev1",
  readOnly: false,
};

function show(over: Partial<EntryBannersProps> = {}) {
  const fns = {
    onCompare: vi.fn(),
    onKeepMine: vi.fn(),
    onStartAgain: vi.fn(),
    onKeepEditing: vi.fn(),
    onLoadNewer: vi.fn(),
    onViewSource: vi.fn(),
  };
  const props: EntryBannersProps = {
    entry,
    behind: false,
    offline: false,
    changedElsewhere: false,
    busy: false,
    ...fns,
    ...over,
  };
  renderScreen(<EntryBanners {...props} />);
  return { ...fns, user: userEvent.setup() };
}

describe("EntryBanners", () => {
  it("shows nothing when all is clear", () => {
    show();
    expect(screen.queryByRole("status")).toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("conflict: says the entry changed on the published site and offers three ways out", async () => {
    const f = show({ behind: true });
    expect(
      screen.getByText(/This entry changed on the published site since your draft began\./),
    ).toBeTruthy();
    expect(screen.getByText(/Choose which version to keep before publishing\./)).toBeTruthy();
    await f.user.click(screen.getByRole("button", { name: "Compare" }));
    await f.user.click(screen.getByRole("button", { name: "Start again from published" }));
    await f.user.click(screen.getByRole("button", { name: "Keep mine" }));
    expect([f.onCompare, f.onStartAgain, f.onKeepMine].map((fn) => fn.mock.calls.length)).toEqual([
      1, 1, 1,
    ]);
  });

  it("conflict: the two actions that replace the draft are off while busy", () => {
    show({ behind: true, busy: true });
    expect(screen.getByRole("button", { name: "Start again from published" })).toHaveProperty(
      "disabled",
      true,
    );
    expect(screen.getByRole("button", { name: "Keep mine" })).toHaveProperty("disabled", true);
    expect(screen.getByRole("button", { name: "Compare" })).toHaveProperty("disabled", false);
  });

  it("offline: says saves are kept on this device and publishing waits for a connection", () => {
    show({ offline: true });
    expect(screen.getByText("You're offline.")).toBeTruthy();
    expect(
      screen.getByText(
        /Your saves are kept on this device and sent when you're back online\. Publishing waits for a connection\./,
      ),
    ).toBeTruthy();
  });

  it("updated elsewhere: keep editing or load the newer draft", async () => {
    const f = show({ changedElsewhere: true });
    expect(screen.getByText("Updated from another device.")).toBeTruthy();
    await f.user.click(screen.getByRole("button", { name: "Keep editing this one" }));
    await f.user.click(screen.getByRole("button", { name: "Load newer draft" }));
    expect(f.onKeepEditing).toHaveBeenCalledTimes(1);
    expect(f.onLoadNewer).toHaveBeenCalledTimes(1);
  });

  it("updated elsewhere on a published entry talks about the published version", () => {
    show({ entry: { ...entry, source: "main" }, changedElsewhere: true });
    expect(
      screen.getByText(
        /This entry changed on the published site\. Your unsaved text is still here\./,
      ),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Load newer version" })).toBeTruthy();
  });

  it("read-only: names the reason", async () => {
    const f = show({ entry: { ...entry, readOnly: true, readOnlyReason: "MDX file" } });
    expect(
      screen.getByText(/This file can be read here but not edited \(MDX file\)\./),
    ).toBeTruthy();
    await f.user.click(screen.getByRole("button", { name: "View source" }));
    expect(f.onViewSource).toHaveBeenCalledTimes(1);
  });

  it("read-only without a reason still says so", () => {
    show({ entry: { ...entry, readOnly: true } });
    expect(screen.getByText(/This file can be read here but not edited\./)).toBeTruthy();
  });

  it("an entry waiting on a delete or move is not called read-only", () => {
    show({ entry: { ...entry, readOnly: true, pending: "delete" } });
    expect(screen.queryByText(/read here but not edited/)).toBeNull();
  });

  it("conflict and offline together show both, conflict first", () => {
    show({ behind: true, offline: true });
    const text = screen.getAllByRole("status").map((n) => n.textContent ?? "");
    expect(text).toHaveLength(2);
    expect(text[0]).toMatch(/changed on the published site/);
    expect(text[1]).toMatch(/offline/);
  });
});
