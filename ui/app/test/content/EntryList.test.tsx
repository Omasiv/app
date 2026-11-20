import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Collection, EntrySummary } from "@pressroom/bridge";
import { EntryList } from "../../src/content/EntryList";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { resetListMemory } from "../../src/content/list";

const base: Collection = sampleSeed().schemas!.site1.collections[0];
const posts: Collection = { ...base, fields: [...base.fields, { name: "tags", type: "list", of: "string" }] };
beforeEach(() => resetListMemory());
const row = (i: number, extra: Partial<EntrySummary> = {}): EntrySummary => ({
  ref: { collection: "posts", path: `content/posts/p${i}.md` }, slug: `p${i}`, title: `Post ${i}`, date: "", hasDraft: false, draftOnly: false, fields: {}, words: 0, ...extra,
});

function withRows(rows: EntrySummary[], truncated = false) {
  const b = createFakeBridge(sampleSeed());
  b.listEntries = async () => ({ entries: rows, truncated, rev: "rev1" });
  return b;
}

describe("EntryList", () => {
  it("shows title, date and badges, newest first with undated last", async () => {
    const b = withRows([row(1, { date: "2026-02-01", hasDraft: true }), row(2, { draftOnly: true, hasDraft: true }), row(3, { date: "2025-01-01" })]);
    renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    const items = within(await screen.findByRole("list", { name: /entries/i })).getAllByRole("listitem");
    expect(items.map((i) => i.textContent)).toEqual([
      expect.stringMatching(/Post 1.*Draft.*2026-02-01/),
      expect.stringMatching(/Post 3.*2025-01-01/),
      expect.stringMatching(/Post 2.*New/),
    ]);
    expect(items[1].textContent).not.toMatch(/Draft|New/);
  });

  it("truncated + filter", async () => {
    const rows = Array.from({ length: 5000 }, (_, i) => row(i));
    rows[1234] = row(1234, { title: "Needle in a haystack", slug: "needle" });
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={withRows(rows, true)} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByText(/showing the newest 5,000 entries/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "+ Text" }));
    await user.type(screen.getByRole("searchbox", { name: /filter/i }), "NEEDLE");
    expect(within(screen.getByRole("list", { name: /entries/i })).getAllByRole("listitem")).toHaveLength(1);
    await user.clear(screen.getByRole("searchbox", { name: /filter/i }));
    await user.type(screen.getByRole("searchbox", { name: /filter/i }), "p4999");
    expect(within(screen.getByRole("list", { name: /entries/i })).getAllByRole("listitem")).toHaveLength(1); // by slug
  });

  it("title is text", async () => {
    const { container } = renderScreen(<EntryList bridge={withRows([row(1, { title: "<img src=x onerror=alert(1)>" })])} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByText("<img src=x onerror=alert(1)>")).toBeTruthy();
    expect(container.querySelector("img")).toBeNull();
  });

  it("empty collection offers a new entry", async () => {
    const onNew = vi.fn();
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={withRows([])} siteId="site1" collection={posts} onOpen={() => {}} onNew={onNew} />);
    expect(await screen.findByText(/no entries yet/i)).toBeTruthy();
    await user.click(screen.getAllByRole("button", { name: /new entry/i })[0]);
    expect(onNew).toHaveBeenCalled();
  });

  it("opens by click and keyboard", async () => {
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={createFakeBridge(sampleSeed())} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: /^Hello/ }));
    expect(onOpen).toHaveBeenLastCalledWith({ collection: "posts", path: "content/posts/hello.md" });
    screen.getByRole("button", { name: /^Older/ }).focus();
    await user.keyboard("{Enter}");
    expect(onOpen).toHaveBeenLastCalledWith({ collection: "posts", path: "content/posts/older.md" });
  });

  it("shows a load error", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("listEntries", new Error("publish branch has not been fetched; sync the site first"));
    renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect((await screen.findByRole("alert")).textContent).toMatch(/sync the site first/);
  });

  const tagged = () =>
    withRows([
      row(1, { title: "Plain text", date: "2026-03-01", fields: { tags: ["writing", "tools"] }, words: 420 }),
      row(2, { title: "Why git", date: "2026-01-10", hasDraft: true, editedAt: new Date(Date.now() - 4 * 60_000).toISOString(), fields: { tags: ["git"] } }),
      row(3, { title: "Archive", date: "2025-12-24", fields: {} }),
    ]);
  const titles = () => within(screen.getByRole("list", { name: /entries/i })).getAllByRole("listitem").map((li) => li.querySelector("[data-title]")?.textContent);

  async function addFilter(user: ReturnType<typeof userEvent.setup>, field: string, value: string) {
    await user.click(await screen.findByRole("button", { name: "+ Field" }));
    await user.selectOptions(await screen.findByLabelText("Filter field"), field);
    await user.selectOptions(screen.getByLabelText("Filter value"), value);
    await user.click(screen.getByRole("button", { name: "Add filter" }));
  }

  it("filters by a field chip and removes it again", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await addFilter(user, "tags", "git");
    expect(titles()).toEqual(["Why git"]);
    expect(screen.getByText("tags: git")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Remove filter tags: git" }));
    expect(titles()).toEqual(["Plain text", "Why git", "Archive"]);
  });

  it("state chips toggle", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "+ State" }));
    await user.click(await screen.findByRole("button", { name: "Draft" }));
    expect(titles()).toEqual(["Why git"]);
    expect(screen.getByRole("button", { name: "Draft" }).getAttribute("aria-pressed")).toBe("true");
    await user.click(screen.getByRole("button", { name: "Draft" }));
    expect(titles()).toHaveLength(3);
  });

  it("sorts by title", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.selectOptions(await screen.findByLabelText("Sort by"), "title");
    expect(titles()).toEqual(["Archive", "Plain text", "Why git"]);
  });

  it("date range keeps only dated entries inside it", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "+ Date" }));
    await user.type(await screen.findByLabelText("From"), "2026-01-01");
    expect(titles()).toEqual(["Plain text", "Why git"]);
  });

  it("remembers its filters when you come back to the collection", async () => {
    const user = userEvent.setup();
    const first = renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await addFilter(user, "tags", "git");
    first.unmount();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    expect(titles()).toEqual(["Why git"]);
  });

  it("shows 200 rows and loads more", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={withRows(Array.from({ length: 450 }, (_, i) => row(i)))} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    expect(titles()).toHaveLength(200);
    await user.click(screen.getByRole("button", { name: "Show 200 more" }));
    expect(titles()).toHaveLength(400);
    await user.click(screen.getByRole("button", { name: "Show 50 more" }));
    expect(titles()).toHaveLength(450);
    expect(screen.queryByRole("button", { name: /show \d+ more/i })).toBeNull();
  }, 20000); // 450 rows in jsdom are slow while the whole suite runs

  it("a row shows tags, and saved time for a draft", async () => {
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    const items = within(await screen.findByRole("list", { name: /entries/i })).getAllByRole("listitem");
    expect(items[0].textContent).toMatch(/writing/);
    expect(items[0].textContent).toMatch(/tools/);
    expect(items[1].textContent).toMatch(/saved 4 minutes ago/);
    expect(items[0].textContent).not.toMatch(/saved/);
  });

  it("the details panel shows values, words, reading time and path, and Open opens the entry", async () => {
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    await user.click(within((await screen.findByText("Plain text")).closest("li") as HTMLElement).getByRole("button", { name: "Details" }));
    const panel = screen.getByRole("complementary", { name: "Entry details" });
    expect(panel.textContent).toMatch(/420 words · 3 min read/);
    expect(panel.textContent).toMatch(/content\/posts\/p1\.md/);
    expect(panel.textContent).toMatch(/writing, tools/);
    await user.click(within(panel).getByRole("button", { name: "Open" }));
    expect(onOpen).toHaveBeenCalledWith(expect.objectContaining({ path: "content/posts/p1.md" }));
  });

  it("Review & publish opens the review for a draft, and only drafts have it", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" });
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "Hello again" } });
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.click(within((await screen.findByText("Hello again")).closest("li") as HTMLElement).getByRole("button", { name: "Details" }));
    await user.click(within(screen.getByRole("complementary", { name: "Entry details" })).getByRole("button", { name: "Review & publish" }));
    expect(await screen.findByRole("dialog", { name: /Publish 1 change/ })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    await user.click(within((await screen.findByText("Older")).closest("li") as HTMLElement).getByRole("button", { name: "Details" }));
    expect(within(screen.getByRole("complementary", { name: "Entry details" })).queryByRole("button", { name: "Review & publish" })).toBeNull();
  });

  it("an issue in the review's fix-first list opens that entry", async () => {
    const b = createFakeBridge(sampleSeed());
    const ref = { collection: "posts", path: "content/posts/hello.md" };
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "Hello again" } });
    b.setDraftCheck(ref, { entries: 1, issues: [{ check: "description", ref, title: "Hello again", detail: "No description" }] });
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    await user.click(within((await screen.findByText("Hello again")).closest("li") as HTMLElement).getByRole("button", { name: "Details" }));
    await user.click(within(screen.getByRole("complementary", { name: "Entry details" })).getByRole("button", { name: "Review & publish" }));
    await user.click(await screen.findByRole("button", { name: "Open Hello again to fix the description" }));
    expect(onOpen).toHaveBeenCalledWith(ref);
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("says when nothing matches the filters", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "+ Text" }));
    await user.type(await screen.findByRole("searchbox", { name: /filter/i }), "zzzz");
    expect(screen.getByText(/no entries match/i)).toBeTruthy();
  });

  const check = (title: string) => within((screen.getByText(title)).closest("li") as HTMLElement).getByRole("checkbox", { name: `Select ${title}` });

  it("a checkbox selects a row and the bar shows the count", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    await user.click(check("Plain text"));
    await user.click(check("Why git"));
    const bar = screen.getByRole("toolbar", { name: "Selection" });
    expect(bar.textContent).toMatch(/2 selected/);
    for (const name of ["Tag", "Move", "Set field", "Delete", "Publish 2", "Clear selection"]) expect(within(bar).getByRole("button", { name })).toBeTruthy();
  });

  it("shift-click selects a range", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(check("Plain text"));
    await user.keyboard("{Shift>}");
    await user.click(check("Archive"));
    await user.keyboard("{/Shift}");
    expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/3 selected/);
  });

  it("Escape clears the selection and Cmd/Ctrl+A selects every filtered row", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(check("Archive"));
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "+ State" }));
    await user.click(screen.getByRole("button", { name: "Draft" }));
    await user.click(document.body);
    await user.keyboard("{Control>}a{/Control}");
    expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/1 selected/);
  });

  it("changing a filter clears the selection", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={tagged()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(check("Archive"));
    await user.click(screen.getByRole("button", { name: "+ State" }));
    await user.click(screen.getByRole("button", { name: "Published" }));
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
  });

  describe("bulk actions", () => {
    const real = () => createFakeBridge(sampleSeed());
    const pick = async (user: ReturnType<typeof userEvent.setup>, ...titles: string[]) => {
      await screen.findByRole("list", { name: /entries/i });
      for (const t of titles) await user.click(check(t));
    };

    it("Tag from the bar tags every selected entry and reports each", async () => {
      const b = real();
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello", "Older");
      await user.click(screen.getByRole("button", { name: "Tag" }));
      const dialog = await screen.findByRole("dialog", { name: "Tag 2 entries" });
      await user.selectOptions(within(dialog).getByLabelText("Field"), "tags");
      await user.type(within(dialog).getByLabelText("Value"), "writing");
      await user.click(within(dialog).getByRole("button", { name: "Apply" }));
      expect(await within(dialog).findByText("2 done")).toBeTruthy();
      expect((await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" })).fields.tags).toEqual(["writing"]);
      await user.click(within(dialog).getByRole("button", { name: "Close" }));
      expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    });

    it("entries that failed stay selected after the dialog closes", async () => {
      const b = real();
      b.fail("saveDraft", new Error("the host said no"));
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello", "Older");
      await user.click(screen.getByRole("button", { name: "Tag" }));
      const dialog = await screen.findByRole("dialog");
      await user.selectOptions(within(dialog).getByLabelText("Field"), "tags");
      await user.type(within(dialog).getByLabelText("Value"), "x");
      await user.click(within(dialog).getByRole("button", { name: "Apply" }));
      expect(await within(dialog).findByText(/1 done, 1 failed/)).toBeTruthy();
      expect(within(dialog).getByText(/the host said no/)).toBeTruthy();
      await user.click(within(dialog).getByRole("button", { name: "Close" }));
      expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/1 selected/);
    });

    it("Delete asks first and does nothing until confirmed", async () => {
      const b = real();
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello", "Older");
      await user.click(screen.getByRole("button", { name: "Delete" }));
      const dialog = await screen.findByRole("dialog", { name: "Delete 2 entries?" });
      expect(b.calls.some((c) => c.method === "deleteEntry")).toBe(false);
      await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
      expect(b.calls.some((c) => c.method === "deleteEntry")).toBe(false);
      await user.click(screen.getByRole("button", { name: "Delete" }));
      await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Delete 2 entries" }));
      expect(await screen.findByText("2 done")).toBeTruthy();
      expect(b.calls.filter((c) => c.method === "deleteEntry")).toHaveLength(2);
    });

    it("Move picks the other collection and Set field writes the value", async () => {
      const b = real();
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} collections={[posts, { name: "pages", fields: [] } as unknown as Collection]} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello");
      await user.click(screen.getByRole("button", { name: "Set field" }));
      let dialog = await screen.findByRole("dialog");
      await user.selectOptions(within(dialog).getByLabelText("Field"), "title");
      await user.type(within(dialog).getByLabelText("Value"), "Renamed");
      await user.click(within(dialog).getByRole("button", { name: "Apply" }));
      await within(dialog).findByText("1 done");
      expect((await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" })).fields.title).toBe("Renamed");
      await user.click(within(dialog).getByRole("button", { name: "Close" }));
      await user.click(await screen.findByLabelText("Select Older"));
      await user.click(screen.getByRole("button", { name: "Move" }));
      dialog = await screen.findByRole("dialog");
      await user.selectOptions(within(dialog).getByLabelText("To collection"), "pages");
      await user.click(within(dialog).getByRole("button", { name: "Apply" }));
      await within(dialog).findByText("1 done");
      expect((await b.listDrafts("site1")).some((d) => d.action === "move" && d.collection === "pages")).toBe(true);
    });

    it("Publish N reviews the selected drafts, skips entries without one, and refreshes the list", async () => {
      const b = real();
      const e = await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" });
      await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "Hello again" } });
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello again", "Older");
      await user.click(screen.getByRole("button", { name: "Publish 2" }));
      const dialog = await screen.findByRole("dialog", { name: /Publish 1 change/ });
      expect(within(dialog).getByText(/Skipped Older: no draft to publish/)).toBeTruthy();
      await vi.waitFor(() => expect(within(dialog).getByRole("button", { name: /^Publish/ })).toHaveProperty("disabled", false));
      await user.click(within(dialog).getByRole("button", { name: /^Publish/ }));
      await within(dialog).findByText("Published");
      await user.click(within(dialog).getByRole("button", { name: "Close" }));
      expect(b.calls.filter((c) => c.method === "publish")).toHaveLength(1);
      await vi.waitFor(() => expect(within(screen.getByRole("list", { name: /entries/i })).queryByText("Draft")).toBeNull());
    });

    it("Escape in a bulk dialog keeps the selection", async () => {
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={real()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello", "Older");
      await user.click(screen.getByRole("button", { name: "Tag" }));
      await screen.findByRole("dialog");
      await user.keyboard("{Escape}");
      await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
      expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/2 selected/);
    });

    it("select-all behind an open dialog does not change what it applies to", async () => {
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={real()} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello");
      await user.click(screen.getByRole("button", { name: "Tag" }));
      await screen.findByRole("dialog", { name: "Tag 1 entry" });
      await user.keyboard("{Control>}a{/Control}");
      expect(screen.getByRole("dialog", { name: "Tag 1 entry" })).toBeTruthy();
    });

    it("select-all covers every filtered row, not just the page shown", async () => {
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={withRows(Array.from({ length: 450 }, (_, i) => row(i)))} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await screen.findByRole("list", { name: /entries/i });
      await user.click(document.body);
      await user.keyboard("{Control>}a{/Control}");
      expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/450 selected/);
    });

    it("entries that did not publish stay selected after Publish N closes", async () => {
      const b = real();
      for (const path of ["content/posts/hello.md", "content/posts/older.md"]) {
        const e = await b.getEntry("site1", { collection: "posts", path });
        await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: `${e.fields.title} v2` } });
      }
      b.editMainElsewhere("site1", "content/posts/hello.md", { title: "Theirs" });
      const user = userEvent.setup();
      renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await pick(user, "Hello v2", "Older v2");
      await user.click(screen.getByRole("button", { name: "Publish 2" }));
      const dialog = await screen.findByRole("dialog", { name: /Publish 2 changes/ });
      await vi.waitFor(() => expect(within(dialog).getByRole("button", { name: /^Publish/ })).toHaveProperty("disabled", false));
      await user.click(within(dialog).getByRole("button", { name: /^Publish/ }));
      await within(dialog).findByText(/Not published/);
      await user.click(within(dialog).getByRole("button", { name: "Close" }));
      expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/1 selected/);
    });
  });

  it("the date boxes follow the collection when it changes", async () => {
    const user = userEvent.setup();
    const b = tagged();
    const view = renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "+ Date" }));
    await user.type(await screen.findByLabelText("From"), "2026-01-01");
    view.rerender(<EntryList bridge={b} siteId="site1" collection={{ ...posts, name: "pages", label: "Pages" }} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(await screen.findByRole("button", { name: "+ Date" }));
    expect((screen.getByLabelText("From") as HTMLInputElement).value).toBe("");
  });

  it("repeated tag values do not break the row", async () => {
    const spy = vi.spyOn(console, "error").mockImplementation(() => {});
    try {
      renderScreen(<EntryList bridge={withRows([row(1, { fields: { tags: ["a", "a"] } })])} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await screen.findByRole("list", { name: /entries/i });
      expect(spy.mock.calls.filter((c) => String(c[0]).includes("same key"))).toHaveLength(0);
    } finally {
      spy.mockRestore();
    }
  });
});

describe("EntryList views", () => {
  const three = [row(1, { title: "First", date: "2026-03-01", fields: { description: "About the first" }, words: 400 }), row(2, { title: "Second" }), row(3, { title: "Third" })];
  it("switches to cards, remembers the choice for the collection, and back", async () => {
    const user = userEvent.setup();
    const b = withRows(three);
    const { unmount } = renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(screen.getByRole("button", { name: "Cards" }));
    expect(screen.getByText("About the first")).toBeTruthy();
    unmount();
    renderScreen(<EntryList bridge={b} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByText("About the first")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "List" }));
    expect(screen.queryByText("About the first")).toBeNull();
  });

  it("opens an entry from a card and selects cards for bulk actions", async () => {
    const user = userEvent.setup();
    const onOpen = vi.fn();
    renderScreen(<EntryList bridge={withRows(three)} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    await screen.findByRole("list", { name: /entries/i });
    await user.click(screen.getByRole("button", { name: "Cards" }));
    await user.click(screen.getByRole("checkbox", { name: "Select First" }));
    await user.click(screen.getByRole("checkbox", { name: "Select Second" }));
    expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toContain("2 selected");
    await user.click(screen.getByRole("button", { name: /^Third/ }));
    expect(onOpen).toHaveBeenCalledWith({ collection: "posts", path: "content/posts/p3.md" });
  });
});

import { entryWarning, selectionRuns } from "../../src/content/list";

describe("row details", () => {
  it("warns about a long or missing description", () => {
    expect(entryWarning(row(1, { fields: { description: "x".repeat(161) } }), true)).toMatch(/longer than 160/);
    expect(entryWarning(row(1), true)).toBe("Missing description");
    expect(entryWarning(row(1), false)).toBe("");
    expect(entryWarning(row(1, { fields: { description: "fine" } }), true)).toBe("");
  });

  it("joins neighbouring selected rows into one block", () => {
    const picked = new Set(["a", "b", "c", "e"]);
    expect(selectionRuns(["a", "b", "c", "d", "e"], (p) => picked.has(p))).toEqual(["top", "mid", "bot", "", "only"]);
  });

  it("shows the slug, the warning icon and how many of the entries are listed", async () => {
    const b = withRows([row(1, { title: "Long one", fields: { description: "x".repeat(200) } }), row(2)]);
    renderScreen(<EntryList bridge={b} siteId="site1" collection={{ ...posts, fields: [...posts.fields, { name: "description", type: "text" }] }} onOpen={() => {}} onNew={() => {}} />);
    expect(await screen.findByRole("img", { name: /longer than 160/ })).toBeTruthy();
    expect(screen.getByText("p1")).toBeTruthy();
    expect(screen.getByText(/2 of 2/)).toBeTruthy();
  });
});

describe("row interaction", () => {
  const some = [row(1, { title: "First", date: "2026-03-01" }), row(2, { title: "Second" })];
  it("clicking a row shows its details, clicking the title opens the entry", async () => {
    const user = userEvent.setup();
    const onOpen = vi.fn();
    renderScreen(<EntryList bridge={withRows(some)} siteId="site1" collection={posts} onOpen={onOpen} onNew={() => {}} />);
    const li = (await screen.findByText("First")).closest("li") as HTMLElement;
    await user.click(within(li).getByText("2026-03-01"));
    expect(screen.getByRole("complementary", { name: "Entry details" })).toBeTruthy();
    expect(onOpen).not.toHaveBeenCalled();
    await user.click(within(li).getByText("First"));
    expect(onOpen).toHaveBeenCalledWith({ collection: "posts", path: "content/posts/p1.md" });
  });

  it("the details icon shows and hides the pane; the view switch is two icon buttons", async () => {
    const user = userEvent.setup();
    renderScreen(<EntryList bridge={withRows(some)} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
    await screen.findByText("First");
    expect(screen.getByRole("button", { name: "List" }).textContent).toBe("");
    expect(screen.getByRole("button", { name: "Cards" }).textContent).toBe("");
    expect(screen.queryByRole("complementary", { name: "Entry details" })).toBeNull(); // narrow window: off by itself
    await user.click(screen.getByRole("button", { name: "Detail panel" }));
    expect(screen.getByRole("complementary", { name: "Entry details" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Detail panel" }));
    expect(screen.queryByRole("complementary", { name: "Entry details" })).toBeNull();
  });

  it("opens the details pane by itself in a wide window", async () => {
    const was = window.innerWidth;
    Object.defineProperty(window, "innerWidth", { value: 1500, configurable: true });
    try {
      renderScreen(<EntryList bridge={withRows(some)} siteId="site1" collection={posts} onOpen={() => {}} onNew={() => {}} />);
      await screen.findByRole("list", { name: /entries/i });
      expect(await screen.findByRole("complementary", { name: "Entry details" })).toBeTruthy();
    } finally {
      Object.defineProperty(window, "innerWidth", { value: was, configurable: true });
    }
  });
});
