import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const openKeys = () => fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
const input = () => screen.getByRole("combobox", { name: "Search or run a command" });
const groups = () => screen.getAllByRole("group").map((g) => g.getAttribute("aria-label"));

async function start() {
  const user = userEvent.setup();
  render(<App bridge={createFakeBridge(sampleSeed())} />);
  await screen.findByRole("button", { name: /Hello/ });
  return user;
}
async function openPalette() {
  openKeys();
  const d = await screen.findByRole("dialog", { name: "Command palette" });
  await waitFor(() => expect(document.activeElement).toBe(input()));
  return d;
}

describe("command palette in the app", () => {
  it("finds an entry by title and opens it", async () => {
    const user = await start();
    await openPalette();
    expect(input().parentElement?.textContent).toContain("octocat/site"); // scope chip
    await user.type(input(), "hel");
    const entries = await screen.findByRole("group", { name: "Entries" });
    const row = within(entries).getByRole("option", { name: /Hello/ });
    expect(within(row).getByText("Published")).toBeTruthy();
    await user.keyboard("{Enter}");
    expect(await screen.findByLabelText(/^Title/)).toBeTruthy();
  });

  it("goes to Drafts, lists sites with @ and actions with >", async () => {
    const user = await start();
    await openPalette();
    await user.type(input(), "drafts");
    await screen.findByRole("option", { name: /Drafts/ });
    await user.keyboard("{Enter}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: /Drafts/ })).toBeTruthy();
    await openPalette();
    await user.type(input(), "@");
    await waitFor(() => expect(groups()).toEqual(["Sites"]));
    expect(screen.getByRole("option", { name: /octocat\/site/ })).toBeTruthy();
    await user.clear(input());
    await user.type(input(), ">");
    await waitFor(() => expect(groups()).toEqual(["Actions"]));
    expect(screen.getByRole("option", { name: /Back/ })).toBeTruthy();
  });
});
