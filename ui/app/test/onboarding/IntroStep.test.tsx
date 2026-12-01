import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { renderScreen } from "../support/render";
import userEvent from "@testing-library/user-event";
import { AddSiteFlow } from "../../src/onboarding/AddSiteFlow";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

function firstRun() {
  const seed = sampleSeed();
  seed.sites = [];
  seed.accounts = [];
  renderScreen(
    <AddSiteFlow
      bridge={createFakeBridge(seed)}
      accounts={[]}
      sites={[]}
      entry="first-run"
      onSignedIn={vi.fn()}
      onAdded={vi.fn()}
      onRemoved={vi.fn()}
      onOpen={vi.fn()}
    />,
  );
  return userEvent.setup();
}

describe("Onboarding: the intro", () => {
  it("opens a first run on the name and what it means", () => {
    firstRun();
    expect(screen.getByRole("heading", { level: 1, name: "omasiv" })).toBeTruthy();
    expect(screen.getByText("oma", { selector: "em" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /^back$/i })).toBeNull();
  });

  it("Enter gets started too, as the key hint says", async () => {
    firstRun();
    fireEvent.keyDown(document.body, { key: "Enter", code: "Enter" });
    expect(
      await screen.findByRole("heading", {
        name: /write for your site, straight into its repository/i,
      }),
    ).toBeTruthy();
  });

  it("Get started goes on to the sign-in choices", async () => {
    const user = firstRun();
    await user.click(screen.getByRole("button", { name: /get started/i }));
    expect(
      await screen.findByRole("heading", {
        name: /write for your site, straight into its repository/i,
      }),
    ).toBeTruthy();
  });
});
