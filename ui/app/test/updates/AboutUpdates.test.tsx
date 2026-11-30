import { describe, expect, it, vi } from "vitest";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";
import { AboutApp, AboutUpdates } from "../../src/updates";
import { fakeUpdates } from "./fakeUpdates";

/** A bridge whose updates are the fake, so the view can be driven from the test. */
function bridgeWith(initial: Parameters<typeof fakeUpdates>[0] = {}) {
  const fake = fakeUpdates(initial);
  const bridge = createFakeBridge(sampleSeed());
  bridge.updates = fake.updates;
  return { bridge, fake };
}

describe("About & updates", () => {
  it("says so when the shell has no updater", async () => {
    const bridge = createFakeBridge(sampleSeed());
    delete bridge.updates;
    render(<AboutUpdates bridge={bridge} />);
    expect(await screen.findByText("Updates are not available in this app.")).toBeTruthy();
  });

  it("shows the running version and that it is up to date", async () => {
    const { bridge } = bridgeWith({ currentVersion: "0.0.2", phase: "up-to-date" });
    render(<AboutUpdates bridge={bridge} />);
    expect(await screen.findByText("omasiv 0.0.2 is up to date.")).toBeTruthy();
  });

  it("names the channel that is followed", async () => {
    const { bridge } = bridgeWith({ channel: "beta" });
    render(<AboutUpdates bridge={bridge} />);
    const beta = await screen.findByRole("radio", { name: /Beta/ });
    expect((beta as HTMLInputElement).checked || beta.getAttribute("aria-checked") === "true").toBe(
      true,
    );
  });

  it("checks for updates when asked, and the button waits while a check runs", async () => {
    const user = userEvent.setup();
    const { bridge, fake } = bridgeWith({ phase: "up-to-date" });
    render(<AboutUpdates bridge={bridge} />);
    await user.click(await screen.findByRole("button", { name: "Check for updates" }));
    expect(fake.updates.checkNow).toHaveBeenCalledTimes(1);

    act(() => fake.set({ phase: "checking" }));
    const busy = await screen.findByRole("button", { name: "Checking…" });
    expect((busy as HTMLButtonElement).disabled).toBe(true);
  });

  it("offers a restart only once an update is ready, and restarts on request", async () => {
    const user = userEvent.setup();
    const { bridge, fake } = bridgeWith({ phase: "up-to-date" });
    render(<AboutUpdates bridge={bridge} />);
    await screen.findByText("omasiv 0.0.2 is up to date.");
    expect(screen.queryByRole("button", { name: "Restart to update" })).toBeNull();

    act(() => fake.set({ phase: "ready", availableVersion: "0.0.3" }));
    expect(
      await screen.findByText("omasiv 0.0.3 is ready. Restart to finish updating."),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Restart to update" }));
    expect(fake.updates.restart).toHaveBeenCalledTimes(1);
  });

  it("switches the channel through the bridge", async () => {
    const user = userEvent.setup();
    const { bridge, fake } = bridgeWith({ channel: "stable" });
    render(<AboutUpdates bridge={bridge} />);
    await user.click(await screen.findByRole("radio", { name: /Beta/ }));
    expect(fake.updates.setChannel).toHaveBeenCalledWith("beta");
    await waitFor(() => expect(fake.updates.setChannel).toHaveBeenCalledTimes(1));
  });

  it("shows the last check's error beside a short summary", async () => {
    const { bridge } = bridgeWith({
      phase: "error",
      error: "github: release has no asset for darwin/arm64",
    });
    render(<AboutUpdates bridge={bridge} />);
    expect(await screen.findByText("The last check failed.")).toBeTruthy();
    expect(screen.getByText(/no asset for darwin\/arm64/)).toBeTruthy();
  });

  it("says whether the build checks signatures", async () => {
    const { bridge, fake } = bridgeWith({ signed: false });
    const { unmount } = render(<AboutUpdates bridge={bridge} />);
    expect(await screen.findByText("Not checked")).toBeTruthy();
    unmount();

    fake.set({ signed: true });
    render(<AboutUpdates bridge={bridge} />);
    expect(await screen.findByText("Checked")).toBeTruthy();
  });

  it("shows a failed restart in place instead of failing silently", async () => {
    const user = userEvent.setup();
    const { bridge, fake } = bridgeWith({ phase: "ready", availableVersion: "0.0.3" });
    fake.updates.restart.mockRejectedValueOnce(new Error("no update is ready to install"));
    render(<AboutUpdates bridge={bridge} />);
    await user.click(await screen.findByRole("button", { name: "Restart to update" }));
    expect(await screen.findByText("no update is ready to install")).toBeTruthy();
  });

  it("follows status changes pushed by the shell", async () => {
    const { bridge, fake } = bridgeWith({ phase: "checking" });
    render(<AboutUpdates bridge={bridge} />);
    await screen.findByText("Checking for updates…");
    act(() => fake.set({ phase: "up-to-date" }));
    expect(await screen.findByText("omasiv 0.0.2 is up to date.")).toBeTruthy();
  });

  it("stops listening when the view goes away", async () => {
    const { bridge, fake } = bridgeWith();
    const { unmount } = render(<AboutUpdates bridge={bridge} />);
    await screen.findByText("omasiv 0.0.2 is up to date.");
    expect(fake.listeners()).toBe(1);
    unmount();
    expect(fake.listeners()).toBe(0);
  });
});

describe("About omasiv", () => {
  it("shows the version, the licence and the links out", async () => {
    const user = userEvent.setup();
    const { bridge } = bridgeWith({ currentVersion: "0.0.2" });
    bridge.openUrl = vi.fn(async () => {});
    render(<AboutApp bridge={bridge} />);
    expect(await screen.findByText("0.0.2")).toBeTruthy();
    expect(screen.getByText("AGPL-3.0-or-later")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "github.com/omasiv/app" }));
    expect(bridge.openUrl).toHaveBeenCalledWith("https://github.com/omasiv/app");
  });
});
