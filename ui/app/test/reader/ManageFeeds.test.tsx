import { describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { ManageFeeds } from "../../src/reader/ManageFeeds";

const seed = (withPlan: boolean): FakeSeed => ({
  ...sampleSeed(),
  feeds: { "https://a.example/feed": { title: "A", items: [] } },
  subscriptions: [{ url: "https://a.example/feed" }],
  cleanupPlans: withPlan ? [{ id: "p1", createdAt: "2026-11-29T10:00:00Z", entries: [] }] : [],
});

describe("ManageFeeds cleanup notice", () => {
  it("shows a notice when a plan is waiting", async () => {
    const b = createFakeBridge(seed(true));
    renderScreen(
      <ManageFeeds
        bridge={b}
        sources={await b.listFeedSources()}
        onChanged={() => {}}
        onClose={() => {}}
      />,
    );
    expect(await screen.findByText("A cleanup plan from your assistant is ready")).toBeTruthy();
    await userEvent.setup().click(screen.getByRole("button", { name: "Review" }));
    expect(await screen.findByRole("dialog")).toBeTruthy();
  });

  it("shows no notice without a plan", async () => {
    const b = createFakeBridge(seed(false));
    renderScreen(
      <ManageFeeds
        bridge={b}
        sources={await b.listFeedSources()}
        onChanged={() => {}}
        onClose={() => {}}
      />,
    );
    await screen.findByRole("tab", { name: /Feeds/ });
    expect(screen.queryByText("A cleanup plan from your assistant is ready")).toBeNull();
  });
});

describe("ManageFeeds cleanup result", () => {
  it("keeps the result visible after a full apply, then drops the notice on close", async () => {
    const failing = {
      kind: "failing" as const,
      failingSince: "2026-10-01T00:00:00Z",
      failures: 3,
      status: 500,
      error: "",
      movedTo: "",
      newestPost: "",
      duplicateOf: [],
    };
    const base = {
      url: "",
      action: "remove" as const,
      reason: "",
      newAddress: "",
      keep: "",
      evidence: [failing],
      review: false,
      problem: "",
    };
    const s = seed(false);
    s.cleanupPlans = [
      {
        id: "p1",
        createdAt: "2026-11-29T10:00:00Z",
        entries: [
          { ...base, sourceId: "src-1", title: "A" },
          { ...base, sourceId: "src-9", title: "Ghost" },
        ],
      },
    ];
    const b = createFakeBridge(s);
    renderScreen(
      <ManageFeeds
        bridge={b}
        sources={await b.listFeedSources()}
        onChanged={() => {}}
        onClose={() => {}}
      />,
    );
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Review" }));
    await user.click(await screen.findByRole("button", { name: "Apply 2" }));
    expect(await screen.findByText(/1 removed, 0 replaced/)).toBeTruthy();
    expect(await b.listCleanupPlans()).toEqual([]);
    expect(screen.getByText(/Ghost: source is no longer subscribed/)).toBeTruthy();
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Done" }));
    await waitFor(() =>
      expect(screen.queryByText("A cleanup plan from your assistant is ready")).toBeNull(),
    );
  });
});
