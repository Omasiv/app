import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { renderScreen } from "../support/render";
import userEvent from "@testing-library/user-event";
import type { Bridge, NotificationStatus, NotificationsBridge, Repository } from "@omasiv/bridge";
import { AddSiteFlow } from "../../src/onboarding/AddSiteFlow";
import { NotifyStep } from "../../src/onboarding/NotifyStep";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const repo = (fullName: string): Repository => ({
  fullName,
  cloneUrl: `https://github.com/${fullName}.git`,
  htmlUrl: `https://github.com/${fullName}`,
  defaultBranch: "main",
  private: false,
  archived: false,
  canPush: true,
  added: false,
});

function notifications(allowed: boolean) {
  const state: NotificationStatus = { allowed, update: true, crosspost: true, sync: true };
  const n: NotificationsBridge & Record<string, ReturnType<typeof vi.fn>> = {
    status: vi.fn(async () => ({ ...state })),
    setPref: vi.fn(async () => {}),
    allow: vi.fn(async () => {
      state.allowed = true;
      return true;
    }),
    takeOpened: vi.fn(async () => ""),
    onOpened: vi.fn(() => () => {}),
    test: vi.fn(async () => "sent" as const),
  } as never;
  return n;
}

function bridgeWith(n?: NotificationsBridge): Bridge {
  const seed = sampleSeed();
  seed.sites = [];
  seed.repositories = {
    repositories: [repo("octocat/blog")],
    installUrl: "",
    truncated: false,
  };
  return { ...createFakeBridge(seed), notifications: n } as Bridge;
}

function renderFlow(bridge: Bridge, onOpen = vi.fn()) {
  renderScreen(
    <AddSiteFlow
      bridge={bridge}
      accounts={sampleSeed().accounts ?? []}
      sites={[]}
      entry="first-run"
      onSignedIn={vi.fn()}
      onAdded={vi.fn()}
      onRemoved={vi.fn()}
      onOpen={onOpen}
    />,
  );
  return onOpen;
}

async function addFirstSite(user: ReturnType<typeof userEvent.setup>) {
  await user.click(await screen.findByRole("button", { name: /octocat\/blog/ }));
  await user.click(await screen.findByRole("button", { name: /^add site/i }));
  await user.click(await screen.findByRole("button", { name: /^open blog/i }));
}

describe("Onboarding: notifications on the first site", () => {
  it("asks for notification access before opening the first site", async () => {
    const n = notifications(false);
    const onOpen = renderFlow(bridgeWith(n));
    const user = userEvent.setup();
    await addFirstSite(user);
    expect(await screen.findByRole("heading", { name: "Stay in the loop" })).toBeTruthy();
    expect(onOpen).not.toHaveBeenCalled();
    await user.click(await screen.findByRole("button", { name: "Allow notifications" }));
    expect(n.allow).toHaveBeenCalledTimes(1);
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: "Allow notifications" })).toBeNull(),
    );
    await user.click(screen.getByRole("button", { name: /^continue/i }));
    await waitFor(() =>
      expect(onOpen).toHaveBeenCalledWith(expect.objectContaining({ name: "blog" })),
    );
  });

  it("is skipped when the shell has no notifications", async () => {
    const onOpen = renderFlow(bridgeWith(undefined));
    const user = userEvent.setup();
    await addFirstSite(user);
    await waitFor(() => expect(onOpen).toHaveBeenCalledTimes(1));
    expect(screen.queryByRole("heading", { name: "Stay in the loop" })).toBeNull();
  });
});

describe("NotifyStep", () => {
  it("lists every kind, including the update that is ready, and saves a switch", async () => {
    const n = notifications(true);
    renderScreen(<NotifyStep bridge={bridgeWith(n)} onContinue={vi.fn()} />);
    expect(await screen.findByText("Update ready")).toBeTruthy();
    expect(screen.getByText("Cross-post finished")).toBeTruthy();
    expect(screen.getByText("Sync failed")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Allow notifications" })).toBeNull();
    const user = userEvent.setup();
    await user.click(screen.getAllByRole("switch")[0]!);
    await waitFor(() => expect(n.setPref).toHaveBeenCalledWith("update", false));
  });
});

describe("Onboarding: Back from the repository list", () => {
  it("goes to the welcome on a first run, even with a signed-in account", async () => {
    renderFlow(bridgeWith(undefined));
    const user = userEvent.setup();
    expect(
      await screen.findByRole("heading", { name: /which repository is your site in/i }),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Back" }));
    expect(
      await screen.findByRole("heading", {
        name: /write for your site, straight into its repository/i,
      }),
    ).toBeTruthy();
  });

  it("Enter goes on, as the key hint says", async () => {
    const onContinue = vi.fn();
    renderScreen(<NotifyStep bridge={bridgeWith(notifications(false))} onContinue={onContinue} />);
    await screen.findByRole("button", { name: "Allow notifications" });
    fireEvent.keyDown(document.activeElement ?? document.body, { key: "Enter", code: "Enter" });
    await waitFor(() => expect(onContinue).toHaveBeenCalled());
  });
});
