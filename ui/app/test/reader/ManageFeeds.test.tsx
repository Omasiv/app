import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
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
