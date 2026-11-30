import { describe, expect, it } from "vitest";
import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";
import { AboutUpdates } from "../../src/updates";
import { fakeUpdates } from "./fakeUpdates";

describe("automatic checks", () => {
  it("turns them off through the bridge, and says so", async () => {
    const user = userEvent.setup();
    const fake = fakeUpdates({ automatic: true, phase: "idle" });
    const bridge = createFakeBridge(sampleSeed());
    bridge.updates = fake.updates;
    render(<AboutUpdates bridge={bridge} />);

    const toggle = await screen.findByRole("switch", { name: "Check for updates automatically" });
    expect(toggle.getAttribute("aria-checked")).toBe("true");
    await user.click(toggle);

    expect(fake.updates.setAutomatic).toHaveBeenCalledWith(false);
    expect(
      await screen.findByText("Automatic checks are off. Check for updates to look now."),
    ).toBeTruthy();
  });

  it("leaves a check by hand working while they are off", async () => {
    const user = userEvent.setup();
    const fake = fakeUpdates({ automatic: false, phase: "idle" });
    const bridge = createFakeBridge(sampleSeed());
    bridge.updates = fake.updates;
    render(<AboutUpdates bridge={bridge} />);

    await user.click(await screen.findByRole("button", { name: "Check for updates" }));
    expect(fake.updates.checkNow).toHaveBeenCalledTimes(1);
  });

  it("reflects a change the shell reports", async () => {
    const fake = fakeUpdates({ automatic: true });
    const bridge = createFakeBridge(sampleSeed());
    bridge.updates = fake.updates;
    render(<AboutUpdates bridge={bridge} />);
    await screen.findByRole("switch", { name: "Check for updates automatically" });
    act(() => fake.set({ automatic: false }));
    expect(
      (await screen.findByRole("switch", { name: "Check for updates automatically" })).getAttribute(
        "aria-checked",
      ),
    ).toBe("false");
  });
});
