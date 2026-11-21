import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

// jsdom isn't a Mac: $mod is Ctrl. Browsers always send `code`.
const press = (el: Element, key: string, code: string) =>
  fireEvent.keyDown(el, { key, code, ctrlKey: true });

async function openHello() {
  const b = createFakeBridge(sampleSeed());
  const user = userEvent.setup();
  await renderApp(<App bridge={b} />);
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  await screen.findByLabelText(/^Title/);
  return { b, user };
}

describe("app shortcuts", () => {
  it("Back and Forward work from the page but not while typing in a field", async () => {
    await openHello();
    press(screen.getByLabelText(/^Title/), "[", "BracketLeft");
    expect(screen.getByLabelText(/^Title/)).toBeTruthy();
    press(document.body, "[", "BracketLeft");
    expect(
      await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: "Posts" }),
    ).toBeTruthy();
    press(document.body, "]", "BracketRight");
    expect(await screen.findByLabelText(/^Title/)).toBeTruthy();
  });

  it("the sidebar toggles even from a field", async () => {
    await openHello();
    // The editor opens with the sidebar on the rail; the shortcut widens it, and again narrows it.
    expect(screen.getByRole("button", { name: "Show sidebar" })).toBeTruthy();
    press(screen.getByLabelText(/^Title/), "\\", "Backslash");
    expect(await screen.findByRole("button", { name: "Hide sidebar" })).toBeTruthy();
    press(screen.getByLabelText(/^Title/), "\\", "Backslash");
    expect(await screen.findByRole("button", { name: "Show sidebar" })).toBeTruthy();
  });

  it("save works from inside the body editor", async () => {
    const { b, user } = await openHello();
    await user.type(screen.getByLabelText(/^Title/), "!");
    press(screen.getByRole("textbox", { name: /body/i }), "s", "KeyS");
    await waitFor(() => expect(b.calls.some((c) => c.method === "saveDraft")).toBe(true));
  });
});
