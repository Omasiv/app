import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { QuickSave } from "../../src/library/QuickSave";

const saved = (): FakeSeed => ({
  ...sampleSeed(),
  library: { repoUrl: "", branch: "main" },
  saved: [
    {
      id: "s1",
      url: "https://a.example/post",
      title: "A post",
      site: "a.example",
      discussion: "",
      note: "keep",
      saved: "2026-11-19T00:00:00Z",
      copy: "none",
      highlights: 0,
      copyError: "",
      copyText: "",
      highlightList: [],
    },
  ],
});

const start = async (seed: FakeSeed, clipboard = "") => {
  const b = createFakeBridge(seed);
  const user = userEvent.setup();
  const readText = vi.fn(() => Promise.resolve(clipboard));
  Object.defineProperty(navigator, "clipboard", { value: { readText }, configurable: true });
  renderScreen(<QuickSave bridge={b} />);
  await user.keyboard("{Control>}{Shift>}L{/Shift}{/Control}");
  await screen.findByLabelText("Link");
  expect(readText).not.toHaveBeenCalled(); // reading on open would pop the webview's own Paste menu
  expect(document.activeElement).toBe(screen.getByLabelText("Link")); // ready for ⌘V
  if (clipboard) await user.paste(clipboard);
  return { b, user };
};

describe("QuickSave", () => {
  it("opens on ⌘⇧L with the clipboard's link and saves it", async () => {
    const { b, user } = await start(saved(), "https://b.example/new");
    const link = (await screen.findByLabelText("Link")) as HTMLInputElement;
    await waitFor(() => expect(link.value).toBe("https://b.example/new"));
    const save = vi.spyOn(b, "saveItem");
    await user.type(screen.getByLabelText("Note"), "for the post");
    await user.click(screen.getByRole("button", { name: /^Save/ }));
    expect(save).toHaveBeenCalledWith({ url: "https://b.example/new", note: "for the post" });
    expect(await screen.findByRole("status")).toBeTruthy();
  });

  it("says a saved link will be updated, and fills in its note", async () => {
    await start(saved(), "https://a.example/post");
    expect(await screen.findByText(/Already saved.*This updates it\./)).toBeTruthy();
    expect((screen.getByLabelText("Note") as HTMLInputElement).value).toBe("keep");
    expect(screen.getByRole("button", { name: /^Update/ })).toBeTruthy();
  });

  it("refuses what is not a link", async () => {
    const { user } = await start(saved());
    await user.type(await screen.findByLabelText("Link"), "not a link");
    await user.click(screen.getByRole("button", { name: /^Save/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/isn't a link/);
  });

  it("starts the library on this device when there is none", async () => {
    const { b, user } = await start({ ...sampleSeed() }, "https://c.example/x");
    await waitFor(() =>
      expect((screen.getByLabelText("Link") as HTMLInputElement).value).toBe("https://c.example/x"),
    );
    await user.click(screen.getByRole("button", { name: /^Save/ }));
    await screen.findByRole("status");
    expect((await b.getLibrary()).set).toBe(true);
  });

  it("closes on Escape", async () => {
    const { user } = await start(saved());
    await screen.findByRole("dialog");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
