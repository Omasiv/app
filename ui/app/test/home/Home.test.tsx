import { beforeEach, describe, expect, it } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { SiteStats } from "@pressroom/bridge";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { Home } from "../../src/home";

const many = (n: number): SiteStats[] =>
  Array.from({ length: n }, (_, i) => ({
    site: {
      id: `s${i}`,
      name: `Site ${String(i).padStart(2, "0")}`,
      repoUrl: `https://github.com/me/site-${i}.git`,
    } as SiteStats["site"],
    overview: {
      rev: "r",
      draftCount: i % 3,
      conflictCount: i === 5 ? 1 : 0,
      health: { rev: "r", checkedAt: "", issues: 0, truncated: false, skipped: 0 },
      deploy: null,
    },
  }));

const show = (n: number) => {
  const b = createFakeBridge(sampleSeed());
  b.listSitesWithStats = async () => ({ sites: many(n) });
  b.listActivity = async () => ({
    available: true,
    items: [
      { id: "a1", siteId: "s1", kind: "sync", at: new Date().toISOString() },
      { id: "a2", siteId: "s2", kind: "sync", at: new Date().toISOString() },
      {
        id: "a3",
        siteId: "s3",
        kind: "publish",
        at: new Date().toISOString(),
        entry: { collection: "posts", path: "content/posts/x.md" },
      },
    ],
  });
  renderScreen(
    <Home bridge={b} onOpenSite={() => {}} onOpenActivity={() => {}} onAddSite={() => {}} />,
  );
  return userEvent.setup();
};

beforeEach(() => localStorage.clear());

describe("Home at scale", () => {
  it("shows activity beside the sites, with a failing site under Needs attention", async () => {
    show(8);
    const sites = await screen.findByRole("region", { name: "Site list" });
    expect(within(sites).getByRole("heading", { name: /Needs attention/ })).toBeTruthy();
    expect(
      within(screen.getByRole("complementary", { name: "Activity across sites" })).getByText(
        "Today",
      ),
    ).toBeTruthy();
  });

  it("a few sites show as cards with no filter bar; many show as rows with one", async () => {
    show(4);
    await screen.findByRole("region", { name: "Site list" });
    expect(screen.queryByPlaceholderText(/Filter/)).toBeNull();
    expect(screen.getByRole("button", { name: "Cards" }).getAttribute("aria-pressed")).toBe("true");
  });

  it("over 12 sites default to rows, and a chosen layout is remembered", async () => {
    const user = show(14);
    await screen.findByPlaceholderText("Filter 14 sites");
    expect(screen.getByRole("button", { name: "Rows" }).getAttribute("aria-pressed")).toBe("true");
    await user.click(screen.getByRole("button", { name: "Cards" }));
    expect(localStorage.getItem("pressroom.home.view")).toBe('"grid"');
  });

  it("filters by name and clears", async () => {
    const user = show(14);
    await user.type(await screen.findByPlaceholderText("Filter 14 sites"), "site 07");
    const sites = screen.getByRole("region", { name: "Site list" });
    expect(within(sites).getByRole("heading", { name: /Matching/ })).toBeTruthy();
    expect(within(sites).getAllByRole("button", { name: "Site 07" })).toHaveLength(1);
    expect(within(sites).getByText(/1 of 14 match/)).toBeTruthy();
    await user.click(within(sites).getByRole("button", { name: "Clear filter" }));
    expect(within(sites).queryByRole("heading", { name: /Matching/ })).toBeNull();
  });

  it("pins a site to the top group and remembers it", async () => {
    const user = show(8);
    await user.click(await screen.findByRole("button", { name: "Pin Site 03" }));
    expect(
      within(screen.getByRole("region", { name: "Site list" })).getByRole("heading", {
        name: /Pinned/,
      }),
    ).toBeTruthy();
    expect(localStorage.getItem("pressroom.home.pins")).toBe('["s3"]');
    expect(screen.getByRole("button", { name: "Unpin Site 03" }).getAttribute("aria-pressed")).toBe(
      "true",
    );
  });

  it("collapses a run of syncs and filters activity by type", async () => {
    const user = show(8);
    const act = within(await screen.findByRole("complementary", { name: "Activity across sites" }));
    expect(await act.findByText(/2 sites/)).toBeTruthy();
    await user.click(act.getByRole("radio", { name: "Published" }));
    expect(act.queryByText(/2 sites/)).toBeNull();
    expect(act.getByText("content/posts/x.md")).toBeTruthy();
  });

  it("with no sites says so and offers to add one", async () => {
    show(0);
    expect(await screen.findByRole("heading", { name: "No sites yet" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add a site" })).toBeTruthy();
  });
});
