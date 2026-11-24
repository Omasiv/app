import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HeldChange } from "@pressroom/bridge";
import { App } from "../../src/App";
import { CloseNudge } from "../../src/held";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderApp } from "../support/renderApp";
import { setOnline } from "../support/online";

const change = (over: Partial<HeldChange> = {}): HeldChange => ({
  rev: "r1",
  message: "Update content/posts/hello.md",
  paths: ["content/posts/hello.md"],
  labels: ["Hello"],
  at: "2026-11-22T10:00:00Z",
  quiet: false,
  ...over,
});

async function app(held: HeldChange[] = []) {
  const b = createFakeBridge(sampleSeed());
  b.setHeld("site1", held);
  const user = userEvent.setup();
  await renderApp(<App bridge={b} />);
  await screen.findByRole("banner");
  return { b, user };
}

async function directSave(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  await user.type(await screen.findByLabelText(/^Title/), "!");
  await user.click(screen.getByRole("button", { name: "More actions" }));
  await user.click(screen.getByRole("menuitem", { name: /save (&|and) publish/i }));
  const ask = screen.queryByRole("alertdialog");
  if (ask) await user.click(within(ask).getByRole("button", { name: /save/i }));
}

describe("changes waiting to push", () => {
  it("a direct save waits, shows the pill, and Push sends it", async () => {
    const { b, user } = await app();
    expect(screen.queryByRole("button", { name: /push changes/i })).toBeNull();
    await directSave(user);
    expect(
      await screen.findByText("Saved. Not on your site yet — push changes when you're ready."),
    ).toBeTruthy();
    await user.click(await screen.findByRole("button", { name: "Push changes (1)" }));
    const dialog = await screen.findByRole("dialog", { name: "Waiting to push" });
    expect(within(dialog).getByText("Starts one build")).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "Push" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: /push changes/i })).toBeNull());
    expect(b.calls.filter((c) => c.method === "pushHeld")).toHaveLength(1);
  });

  it("quiet links alone show no pill", async () => {
    await app([change({ quiet: true, labels: ["Hello"], message: "Post to Bluesky" })]);
    await screen.findByRole("button", { name: /Hello/ });
    expect(screen.queryByRole("button", { name: /push changes/i })).toBeNull();
  });

  it("Discard all asks first, then clears", async () => {
    const { user } = await app([change(), change({ rev: "r2", labels: ["SEO settings"] })]);
    await user.click(await screen.findByRole("button", { name: "Push changes (2)" }));
    const dialog = await screen.findByRole("dialog", { name: "Waiting to push" });
    await user.click(within(dialog).getByRole("button", { name: "Discard all" }));
    const ask = within(dialog).getByRole("alertdialog", { name: "Discard all" });
    expect(ask.textContent).toContain("Throw away 2 changes?");
    expect(ask.textContent).toContain("They haven't reached your site.");
    await user.click(within(ask).getByRole("button", { name: "Discard all" }));
    await waitFor(() => expect(within(dialog).queryByRole("list")).toBeNull());
  });

  it("a clashing change offers Keep mine and Use theirs", async () => {
    const { b, user } = await app([change({ blocked: ["content/posts/hello.md"] })]);
    await user.click(await screen.findByRole("button", { name: "Push changes (1)" }));
    const dialog = await screen.findByRole("dialog", { name: "Waiting to push" });
    expect(within(dialog).getByText("Changed elsewhere")).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "Keep mine" }));
    await waitFor(() => expect(within(dialog).queryByText("Changed elsewhere")).toBeNull());
    await user.click(within(dialog).getByRole("button", { name: "Push" }));
    await waitFor(() => expect(b.calls.some((c) => c.method === "pushHeld")).toBe(true));
    expect(screen.queryByRole("button", { name: /push changes/i })).toBeNull();
  });

  it("offline: Push is off, with the reason", async () => {
    const { user } = await app([change()]);
    setOnline(false);
    try {
      await user.click(await screen.findByRole("button", { name: "Push changes (1)" }));
      const dialog = await screen.findByRole("dialog", { name: "Waiting to push" });
      expect(within(dialog).getByRole("button", { name: "Push" })).toHaveProperty("disabled", true);
      expect(within(dialog).getByText(/Pushing changes needs a connection/)).toBeTruthy();
    } finally {
      setOnline(true);
    }
  });

  it("opens from the palette", async () => {
    const { user } = await app([change()]);
    await screen.findByRole("button", { name: /Hello/ });
    fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
    const input = await screen.findByRole("combobox", { name: "Search or run a command" });
    await waitFor(() => expect(document.activeElement).toBe(input));
    await user.type(input, "push changes");
    await screen.findByRole("option", { name: /Push changes/ });
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("dialog", { name: "Waiting to push" })).toBeTruthy();
  });

  it("the publish review says what else goes out", async () => {
    const { user } = await app([change({ rev: "a" }), change({ rev: "b", quiet: true })]);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText("Draft");
    await user.click(screen.getByRole("button", { name: /^publish/i }));
    expect(await screen.findByText("Also pushes 2 waiting changes")).toBeTruthy();
  });

  it("removing the site warns about changes not pushed", async () => {
    const { user } = await app([change()]);
    await user.click(await screen.findByRole("button", { name: "Settings" }));
    await user.click(await screen.findByRole("button", { name: "Remove this site…" }));
    expect(
      await screen.findByText("1 change hasn't been pushed to your site and will be lost."),
    ).toBeTruthy();
  });
});

describe("CloseNudge", () => {
  it("says how many changes are not pushed", () => {
    render(<CloseNudge count={3} busy={false} onPush={() => {}} onKeep={() => {}} />);
    expect(screen.getByText("3 changes haven't been pushed to your site")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Push" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Keep for later" })).toBeTruthy();
  });
});
