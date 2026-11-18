import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Collection, EntrySummary } from "@pressroom/bridge";
import { EntryList } from "../../src/content/EntryList";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const posts: Collection = sampleSeed().schemas!.site1.collections[0];
const row = (i: number, extra: Partial<EntrySummary> = {}): EntrySummary => ({
  ref: { collection: "posts", path: `content/posts/p${i}.md` }, slug: `p${i}`, title: `Post ${i}`, date: "", hasDraft: false, draftOnly: false, fields: {}, words: 0, ...extra,
});

function withRows(rows: EntrySummary[], truncated = false) {
  const b = createFakeBridge(sampleSeed());
  b.listEntries = async () => ({ entries: rows, truncated, rev: "rev1" });
  return b;
}

describe("EntryList", () => {
  it("shows title, date and badges in the order given", async () => {
    const b = withRows([row(1, { date: "2026-02-01", hasDraft: true }), row(2, { draftOnly: true, hasDraft: true }), row(3, { date: "2025-01-01" })]);
    render(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    const items = within(await screen.findByRole("list", { name: /entries/i })).getAllByRole("listitem");
    expect(items.map((i) => i.textContent)).toEqual([
      expect.stringMatching(/Post 1.*Draft.*2026-02-01/),
      expect.stringMatching(/Post 2.*New/),
      expect.stringMatching(/Post 3.*2025-01-01/),
    ]);
    expect(items[2].textContent).not.toMatch(/Draft|New/);
  });

  it("truncated + filter", async () => {
    const rows = Array.from({ length: 5000 }, (_, i) => row(i));
    rows[1234] = row(1234, { title: "Needle in a haystack", slug: "needle" });
    const user = userEvent.setup();
    render(<EntryList bridge={withRows(rows, true)} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByText(/showing the newest 5,000 entries/i)).toBeTruthy();
    await user.type(screen.getByRole("searchbox", { name: /filter/i }), "NEEDLE");
    expect(within(screen.getByRole("list", { name: /entries/i })).getAllByRole("listitem")).toHaveLength(1);
    await user.clear(screen.getByRole("searchbox", { name: /filter/i }));
    await user.type(screen.getByRole("searchbox", { name: /filter/i }), "p4999");
    expect(within(screen.getByRole("list", { name: /entries/i })).getAllByRole("listitem")).toHaveLength(1); // by slug
  });

  it("title is text", async () => {
    const { container } = render(<EntryList bridge={withRows([row(1, { title: "<img src=x onerror=alert(1)>" })])} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByText("<img src=x onerror=alert(1)>")).toBeTruthy();
    expect(container.querySelector("img")).toBeNull();
  });

  it("empty collection offers a new entry", async () => {
    const onNew = vi.fn();
    const user = userEvent.setup();
    render(<EntryList bridge={withRows([])} siteId="site1" collection={posts} onOpen={() => {}} onNew={onNew} />);
    expect(await screen.findByText(/no entries yet/i)).toBeTruthy();
    await user.click(screen.getAllByRole("button", { name: /new entry/i })[0]);
    expect(onNew).toHaveBeenCalled();
  });

  it("opens by click and keyboard", async () => {
    const onOpen = vi.fn();
    const user = userEvent.setup();
    render(<EntryList bridge={createFakeBridge(sampleSeed())} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    expect(onOpen).toHaveBeenLastCalledWith({ collection: "posts", path: "content/posts/hello.md" });
    screen.getByRole("button", { name: /Older/ }).focus();
    await user.keyboard("{Enter}");
    expect(onOpen).toHaveBeenLastCalledWith({ collection: "posts", path: "content/posts/older.md" });
  });

  it("shows a load error", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("listEntries", new Error("publish branch has not been fetched; sync the site first"));
    render(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect((await screen.findByRole("alert")).textContent).toMatch(/sync the site first/);
  });
});
