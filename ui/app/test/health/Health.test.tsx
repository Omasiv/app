import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HealthReport } from "@pressroom/bridge";
import { Health } from "../../src/health";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const NOW = Date.parse("2026-11-18T12:00:00Z");
const ref = (p: string) => ({ collection: "posts", path: p });
const report = (over: Partial<HealthReport> = {}): HealthReport => ({
  issues: [
    { check: "seo", title: "Alpha", detail: "No description", ref: ref("content/posts/alpha.md") },
    { check: "seo", title: "Beta", detail: "No description", ref: ref("content/posts/beta.md") },
    {
      check: "largeImage",
      title: "desk.jpg",
      detail: "700 KB",
      file: "static/images/desk.jpg",
      size: 716800,
      usedBy: [ref("content/posts/alpha.md"), ref("content/posts/beta.md")],
      usedByCount: 5,
    },
    {
      check: "largeImage",
      title: "huge.jpg",
      detail: "over 1 MB",
      file: "static/images/huge.jpg",
      overLimit: true,
    },
    {
      check: "missingImage",
      title: "Beta",
      detail: "/images/gone.png",
      ref: ref("content/posts/beta.md"),
    },
    {
      check: "draft",
      title: "Old one",
      detail: "Last saved 40 days ago",
      draft: { name: "posts/old", rev: "r", entry: ref("content/posts/old.md") },
      ref: ref("content/posts/old.md"),
    },
  ],
  entries: 12,
  checkedAt: "2026-11-18T11:59:50Z",
  rev: "r1",
  truncated: false,
  skipped: 0,
  ...over,
});

function setup(r: HealthReport = report()) {
  const b = createFakeBridge(sampleSeed());
  b.setHealth(r);
  const onOpen = vi.fn();
  renderScreen(<Health bridge={b} siteId="site1" onOpen={onOpen} now={() => NOW} />);
  return { b, onOpen, user: userEvent.setup() };
}
const checks = (b: ReturnType<typeof createFakeBridge>) =>
  b.calls.filter((c) => c.method === "checkHealth").length;

describe("Health", () => {
  it("shows the four tiles and the footer", async () => {
    setup();
    const tiles = await screen.findByRole("group", { name: "Summary" });
    const text = (n: RegExp) => within(tiles).getByRole("button", { name: n }).textContent;
    expect(text(/Missing a description/)).toMatch(/2/);
    expect(text(/Images over 500 KB/)).toMatch(/2/);
    expect(text(/Missing images/)).toMatch(/1/);
    expect(text(/Drafts older than 30 days/)).toMatch(/1/);
    expect(screen.getByText("Checked just now · 12 entries")).toBeTruthy();
  });

  it("switches tabs from the tiles and lists each check's rows", async () => {
    const { user, onOpen } = setup();
    const seo = await screen.findByRole("tab", { name: "SEO" });
    expect(seo.getAttribute("aria-selected")).toBe("true");
    const rows = within(screen.getByRole("tabpanel")).getAllByRole("listitem");
    expect(rows[0].textContent).toMatch(/Alpha.*No description/);
    await user.click(screen.getByRole("button", { name: /Images over 500 KB/ }));
    expect(screen.getByRole("tab", { name: "Media" }).getAttribute("aria-selected")).toBe("true");
    const panel = within(screen.getByRole("tabpanel"));
    expect(panel.getByText("over 1 MB")).toBeTruthy();
    expect(panel.getByText("700 KB")).toBeTruthy();
    expect(panel.getByText("Used in 5 entries")).toBeTruthy();
    await user.click(panel.getByRole("button", { name: "Open alpha.md" }));
    expect(onOpen).toHaveBeenCalledWith(ref("content/posts/alpha.md"));
    expect(panel.getByText("/images/gone.png")).toBeTruthy();
    await user.click(screen.getByRole("tab", { name: "Old drafts" }));
    expect(within(screen.getByRole("tabpanel")).getByText(/Last saved 40 days ago/)).toBeTruthy();
  });

  it("opens the entry of a row; image rows with no entry have no Open", async () => {
    const { user, onOpen } = setup();
    const panel0 = await screen.findByRole("tabpanel");
    await user.click(within(panel0).getAllByRole("button", { name: "Open" })[0]);
    expect(onOpen).toHaveBeenCalledWith(ref("content/posts/alpha.md"));
    await user.click(screen.getByRole("tab", { name: "Media" }));
    const items = within(screen.getByRole("tabpanel")).getAllByRole("listitem");
    const huge = items.find((i) => /huge\.jpg/.test(i.textContent ?? ""))!;
    expect(within(huge).queryByRole("button", { name: "Open" })).toBeNull();
  });

  it("lists relations to missing entries on their own tab, with a tile", async () => {
    const issues = [
      {
        check: "relation" as const,
        title: "Beta",
        detail: "Series: content/series/gone.md not found",
        ref: ref("content/posts/beta.md"),
      },
    ];
    const { user, onOpen } = setup(report({ issues }));
    const tile = await screen.findByRole("button", { name: /Broken relations/ });
    expect(tile.textContent).toMatch(/1/);
    expect(screen.getByRole("tab", { name: "Relations" }).getAttribute("aria-selected")).toBe(
      "true",
    ); // the first tab with something to fix
    const panel = within(screen.getByRole("tabpanel"));
    expect(panel.getByText("Series: content/series/gone.md not found")).toBeTruthy();
    await user.click(panel.getByRole("button", { name: "Open" }));
    expect(onOpen).toHaveBeenCalledWith(ref("content/posts/beta.md"));
  });

  it("lists values that break their field's rules on the Validation tab", async () => {
    const issues = [
      {
        check: "validation" as const,
        title: "Beta",
        detail: "Title is 29 characters; at most 20",
        ref: ref("content/posts/beta.md"),
      },
      {
        check: "validation" as const,
        title: "Beta",
        detail: "Slug is already used by content/posts/a.md",
        ref: ref("content/posts/beta.md"),
      },
    ];
    const { user, onOpen } = setup(report({ issues }));
    const tile = await screen.findByRole("button", { name: /Validation issues/ });
    expect(tile.textContent).toMatch(/2/);
    expect(screen.getByRole("tab", { name: "Validation" }).getAttribute("aria-selected")).toBe(
      "true",
    );
    const panel = within(screen.getByRole("tabpanel"));
    expect(panel.getByText("Title is 29 characters; at most 20")).toBeTruthy();
    expect(panel.getByText(/already used by content\/posts\/a\.md/)).toBeTruthy();
    await user.click(panel.getAllByRole("button", { name: "Open" })[0]);
    expect(onOpen).toHaveBeenCalledWith(ref("content/posts/beta.md"));
  });

  it("says when a tab has nothing to fix", async () => {
    setup(report({ issues: [] }));
    expect(await screen.findByText("Nothing to fix")).toBeTruthy();
  });

  it("runs the check again on Run check", async () => {
    const { b, user } = setup();
    await screen.findByRole("tab", { name: "SEO" });
    expect(checks(b)).toBe(1);
    const release = b.hold("checkHealth");
    await user.click(screen.getByRole("button", { name: "Run check" }));
    expect(await screen.findByRole("status")).toBeTruthy();
    release();
    await screen.findByText(/Checked just now/);
    expect(checks(b)).toBe(2);
  });

  it("discards an old draft after confirming, then checks again", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("tab", { name: "Old drafts" }));
    await user.click(screen.getByRole("button", { name: "Discard" }));
    expect(screen.getByText(/Discard the draft Old one\?/)).toBeTruthy();
    b.discardDraft = vi.fn(async () => {});
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard" }),
    );
    expect(b.discardDraft).toHaveBeenCalledWith("site1", {
      name: "posts/old",
      rev: "r",
      entry: ref("content/posts/old.md"),
    });
    await vi.waitFor(() => expect(checks(b)).toBe(2));
  });

  it("keeps a failed discard on screen with its own title, and tells the app after a good one", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setHealth(report());
    const onChanged = vi.fn();
    const user = userEvent.setup();
    renderScreen(
      <Health bridge={b} siteId="site1" onOpen={() => {}} onChanged={onChanged} now={() => NOW} />,
    );
    await user.click(await screen.findByRole("tab", { name: "Old drafts" }));
    b.discardDraft = vi.fn(async () => {
      throw new Error("changed elsewhere");
    });
    await user.click(screen.getByRole("button", { name: "Discard" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard" }),
    );
    await vi.waitFor(() => expect(checks(b)).toBe(2));
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toMatch(/Could not discard the draft/);
    expect(alert.textContent).toMatch(/changed elsewhere/);
    expect(onChanged).not.toHaveBeenCalled();
    b.discardDraft = vi.fn(async () => {});
    await user.click(screen.getByRole("button", { name: "Discard" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Discard" }),
    );
    await vi.waitFor(() => expect(onChanged).toHaveBeenCalledTimes(1));
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("cancelling the discard does nothing", async () => {
    const { b, user } = setup();
    await user.click(await screen.findByRole("tab", { name: "Old drafts" }));
    await user.click(screen.getByRole("button", { name: "Discard" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Cancel" }),
    );
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(checks(b)).toBe(1);
  });

  it("shows a failed check and lets you run it again", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("checkHealth", new Error("repository is busy"));
    const user = userEvent.setup();
    renderScreen(<Health bridge={b} siteId="site1" onOpen={() => {}} now={() => NOW} />);
    expect((await screen.findByRole("alert")).textContent).toMatch(/repository is busy/);
    await user.click(screen.getByRole("button", { name: "Run check" }));
    await screen.findByText(/Checked/);
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("says when a check hit its limit", async () => {
    setup(report({ truncated: true }));
    expect(
      await screen.findByText(/at most 500 issues per check and 5,000 entries per collection/),
    ).toBeTruthy();
  });

  it("says when entries could not be read", async () => {
    setup(report({ skipped: 2 }));
    expect(await screen.findByText(/2 entries could not be read/)).toBeTruthy();
  });

  it("marks the selected tile and tab, links the panel, and moves between tabs with arrow keys", async () => {
    const { user } = setup();
    const seoTab = await screen.findByRole("tab", { name: "SEO" });
    expect(
      screen.getByRole("button", { name: /Missing a description/ }).getAttribute("aria-pressed"),
    ).toBe("true");
    expect(screen.getByRole("button", { name: /Drafts older/ }).getAttribute("aria-pressed")).toBe(
      "false",
    );
    expect(screen.getByRole("tabpanel").getAttribute("aria-labelledby")).toBe(seoTab.id);
    expect(seoTab.getAttribute("aria-controls")).toBe(screen.getByRole("tabpanel").id);
    seoTab.focus();
    await user.keyboard("{ArrowRight}");
    expect(screen.getByRole("tab", { name: "Media" }).getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(screen.getByRole("tab", { name: "Media" }));
    await user.keyboard("{ArrowLeft}{ArrowLeft}{ArrowLeft}"); // SEO, Links, then around to the last tab
    expect(screen.getByRole("tab", { name: "Old drafts" }).getAttribute("aria-selected")).toBe(
      "true",
    );
  });

  it("puts focus on Cancel in the discard dialog and closes it with Escape", async () => {
    const { user } = setup();
    await user.click(await screen.findByRole("tab", { name: "Old drafts" }));
    await user.click(screen.getByRole("button", { name: "Discard" }));
    const d = await screen.findByRole("alertdialog");
    await waitFor(() =>
      expect(document.activeElement).toBe(within(d).getByRole("button", { name: "Cancel" })),
    );
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
  });
});
