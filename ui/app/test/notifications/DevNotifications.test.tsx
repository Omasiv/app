import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, NotificationOutcome, NotificationsBridge } from "@omasiv/bridge";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderApp } from "../support/renderApp";
import { App } from "../../src/App";
import { outcomeText } from "../../src/routes/DevRoute";

function withTest(outcome: NotificationOutcome): {
  bridge: Bridge;
  test: ReturnType<typeof vi.fn>;
} {
  const test = vi.fn(async () => outcome);
  const notifications: NotificationsBridge = {
    status: vi.fn(async () => ({ update: true, crosspost: true, sync: true, allowed: true })),
    setPref: vi.fn(async () => {}),
    allow: vi.fn(async () => true),
    takeOpened: vi.fn(async () => ""),
    onOpened: vi.fn(() => () => {}),
    test,
  };
  return { bridge: { ...createFakeBridge(sampleSeed()), notifications }, test };
}

async function openDevTools() {
  const user = userEvent.setup();
  await user.keyboard("{Control>}{Shift>}d{/Shift}{/Control}");
  await screen.findByRole("heading", { name: "Developer tools" });
  return user;
}

describe("the developer tools' notification triggers", () => {
  it("sends each kind through the bridge", async () => {
    const { bridge, test } = withTest("sent");
    await renderApp(<App bridge={bridge} dev />);
    const user = await openDevTools();
    const sends = screen.getAllByRole("button", { name: "Send" });
    expect(sends).toHaveLength(3);
    await user.click(sends[0]!);
    await user.click(sends[1]!);
    await user.click(sends[2]!);
    await waitFor(() => expect(test).toHaveBeenCalledTimes(3));
    expect(test.mock.calls).toEqual([["update"], ["crosspost"], ["sync"]]);
  });

  it("says why a switched-off kind was not sent", async () => {
    const { bridge } = withTest("off");
    await renderApp(<App bridge={bridge} dev />);
    const user = await openDevTools();
    await user.click(screen.getAllByRole("button", { name: "Send" })[2]!);
    expect(await screen.findByText(/sync is switched off in Settings/)).toBeTruthy();
  });
});

describe("outcomeText", () => {
  it.each<[NotificationOutcome, RegExp]>([
    ["sent", /^Sent/],
    ["off", /switched off/],
    ["not-allowed", /does not allow omasiv/],
    ["window-in-front", /window was in front/],
  ])("words %s", (outcome, text) => {
    expect(outcomeText("update", outcome)).toMatch(text);
  });
});

describe("the developer tools' first run", () => {
  it("can be cancelled back to the developer tools", async () => {
    const { bridge } = withTest("sent");
    await renderApp(<App bridge={bridge} dev />);
    const user = await openDevTools();
    await user.click(screen.getAllByRole("button", { name: /^Open$/ })[0]!);
    expect(await screen.findByRole("heading", { name: "omasiv" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(await screen.findByRole("heading", { name: "Developer tools" })).toBeTruthy();
  });
});
