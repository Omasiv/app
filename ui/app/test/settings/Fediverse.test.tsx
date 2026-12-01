import { describe, expect, it } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { FediverseIdentities } from "../../src/settings/FediverseIdentities";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";

function seed(extra: Partial<FakeSeed> = {}): FakeSeed {
  return { ...sampleSeed(), ...extra };
}

describe("FediverseIdentities", () => {
  it("cancels a sign-in that finishes starting after the screen was closed", async () => {
    const b = createFakeBridge(seed());
    const release = b.hold("startFediverseSignIn");
    const user = userEvent.setup();
    const { unmount } = render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText(/^server/i), "mastodon.social");
    await user.click(screen.getByRole("button", { name: "Continue in browser" }));
    unmount();
    release();
    await waitFor(() =>
      expect(b.calls.some((c) => c.method === "cancelFediverseSignIn")).toBe(true),
    );
  });

  it("shows why signing in failed", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    render(<FediverseIdentities bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Add account" }));
    await user.type(await screen.findByLabelText(/^server/i), "nodots");
    await user.click(screen.getByRole("button", { name: "Continue in browser" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/address of your server/);
  });
});
