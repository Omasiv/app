import { describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type {
  Bridge,
  NotificationKind,
  NotificationStatus,
  NotificationsBridge,
} from "@omasiv/bridge";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";
import { NotificationSettings } from "../../src/notifications";

function fakeNotifications(initial: Partial<NotificationStatus> = {}) {
  const state: NotificationStatus = {
    update: true,
    crosspost: true,
    sync: true,
    allowed: true,
    ...initial,
  };
  const bridge: NotificationsBridge = {
    status: vi.fn(async () => ({ ...state })),
    setPref: vi.fn(async (kind: NotificationKind, on: boolean) => {
      state[kind] = on;
    }),
    allow: vi.fn(async () => {
      state.allowed = true;
      return true;
    }),
    takeOpened: vi.fn(async () => ""),
    test: vi.fn(async () => "sent" as const),
    onOpened: vi.fn(() => () => {}),
  };
  return { bridge, state };
}

function withNotifications(n: NotificationsBridge | undefined): Bridge {
  const bridge = createFakeBridge(sampleSeed());
  return { ...bridge, notifications: n };
}

describe("the Notifications settings", () => {
  it("shows every kind on by default, with its switch", async () => {
    const { bridge } = fakeNotifications();
    render(<NotificationSettings bridge={withNotifications(bridge)} />);
    expect(await screen.findByText("Update ready")).toBeTruthy();
    expect(screen.getByText("Cross-post finished")).toBeTruthy();
    expect(screen.getByText("Sync failed")).toBeTruthy();
    expect(screen.getAllByText("On")).toHaveLength(3);
  });

  it("saves a switched-off kind and shows it off", async () => {
    const user = userEvent.setup();
    const { bridge, state } = fakeNotifications();
    render(<NotificationSettings bridge={withNotifications(bridge)} />);
    await user.click(await screen.findByRole("switch", { name: "Sync failed" }));
    await waitFor(() => expect(state.sync).toBe(false));
    expect(bridge.setPref).toHaveBeenCalledWith("sync", false);
    expect(screen.getAllByText("Off")).toHaveLength(1);
  });

  it("offers to allow notifications when the OS does not allow them", async () => {
    const user = userEvent.setup();
    const { bridge, state } = fakeNotifications({ allowed: false });
    render(<NotificationSettings bridge={withNotifications(bridge)} />);
    await user.click(await screen.findByRole("button", { name: "Allow notifications" }));
    await waitFor(() => expect(state.allowed).toBe(true));
    expect(bridge.allow).toHaveBeenCalledTimes(1);
  });

  it("says so where there is no notification service", () => {
    render(<NotificationSettings bridge={withNotifications(undefined)} />);
    expect(screen.getByText("Notifications are not available in this app.")).toBeTruthy();
  });
});
