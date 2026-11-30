import { describe, expect, it } from "vitest";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderScreen as render } from "../support/render";
import { UpdateNotice } from "../../src/updates";
import { fakeUpdates } from "./fakeUpdates";

const readyMessage = "omasiv 0.0.3 is ready";

describe("the update notice", () => {
  it("says nothing while nothing is newer", async () => {
    const fake = fakeUpdates({ phase: "up-to-date" });
    render(<UpdateNotice updates={fake.updates} />);
    await waitFor(() => expect(fake.listeners()).toBe(1));
    act(() => fake.set({ phase: "checking" }));
    act(() => fake.set({ phase: "downloading", availableVersion: "0.0.3" }));
    act(() => fake.set({ phase: "up-to-date" }));
    expect(screen.queryByText(readyMessage)).toBeNull();
  });

  it("announces a ready update once, with a restart action", async () => {
    const user = userEvent.setup();
    const fake = fakeUpdates({ phase: "downloading", availableVersion: "0.0.3" });
    render(<UpdateNotice updates={fake.updates} />);
    await waitFor(() => expect(fake.listeners()).toBe(1));

    act(() => fake.set({ phase: "ready" }));
    expect(await screen.findByText(readyMessage)).toBeTruthy();

    // A later check that finds the same ready version does not announce it again.
    act(() => fake.set({ phase: "checking" }));
    act(() => fake.set({ phase: "ready" }));
    expect(screen.getAllByText(readyMessage)).toHaveLength(1);

    await user.click(screen.getByRole("button", { name: "Restart" }));
    expect(fake.updates.restart).toHaveBeenCalledTimes(1);
  });

  it("announces a newer version that becomes ready after an older one", async () => {
    const fake = fakeUpdates({ phase: "ready", availableVersion: "0.0.3" });
    render(<UpdateNotice updates={fake.updates} />);
    expect(await screen.findByText(readyMessage)).toBeTruthy();
    act(() => fake.set({ phase: "ready", availableVersion: "0.0.4" }));
    expect(await screen.findByText("omasiv 0.0.4 is ready")).toBeTruthy();
  });

  it("renders nothing where there is no updater", () => {
    render(<UpdateNotice updates={undefined} />);
    expect(screen.queryByText(/is ready/)).toBeNull();
  });
});
