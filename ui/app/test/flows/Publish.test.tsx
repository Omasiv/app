import { describe, expect, it, vi } from "vitest";
import { pick } from "../support/menu";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DraftRef, EntryEdit } from "@pressroom/bridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { Drafts } from "../../src/drafts/Drafts";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { closeReview, publishThroughReview } from "../support/review";

const posts = sampleSeed().schemas!.site1.collections[0];
const ref = { collection: "posts", path: "content/posts/hello.md" };
const callsOf = (b: ReturnType<typeof createFakeBridge>, m: string) =>
  b.calls.filter((c) => c.method === m).map((c) => c.args[1]);

/** Opens hello with a saved draft (title "Hello draft"). */
async function withDraft(props: Partial<Parameters<typeof EntryScreen>[0]> = {}) {
  const b = createFakeBridge(sampleSeed());
  const e = await b.getEntry("site1", ref);
  const saved = await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Hello draft" } });
  b.calls.length = 0;
  const onChanged = vi.fn();
  const onGone = vi.fn();
  const user = userEvent.setup();
  renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={posts}
      entryRef={ref}
      onDirty={() => {}}
      onSaved={() => {}}
      onChanged={onChanged}
      onGone={onGone}
      {...props}
    />,
  );
  await screen.findByText("Draft");
  return { b, user, onChanged, onGone, draft: saved.draft };
}

describe("Publish from the entry screen", () => {
  it("publishes the draft the screen holds", async () => {
    const { b, user, onChanged, draft } = await withDraft();
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    expect(await screen.findByText("Draft published")).toBeTruthy();
    expect(screen.getByText("Published")).toBeTruthy();
    expect(callsOf(b, "publish")).toEqual([{ name: draft.name, rev: draft.rev, entry: ref }]);
    expect(await b.listDrafts("site1")).toEqual([]);
    expect(onChanged).toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "Publish" })).toBeNull();
  });

  it("Publish opens the review and publishes nothing until it is confirmed", async () => {
    const { b, user } = await withDraft();
    await user.click(screen.getByRole("button", { name: "Publish" }));
    const dialog = await screen.findByRole("dialog", { name: /Publish 1 change/ });
    expect(within(dialog).getAllByText("Hello draft").length).toBeGreaterThan(0);
    expect(callsOf(b, "publish")).toHaveLength(0);
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(callsOf(b, "publish")).toHaveLength(0);
    expect(await b.listDrafts("site1")).toHaveLength(1);
  });

  it("is disabled while there are unsaved changes", async () => {
    const { user } = await withDraft();
    await user.type(screen.getByLabelText(/^Title/), "!");
    const btn = screen.getByRole("button", { name: "Publish" });
    expect(btn).toHaveProperty("disabled", true);
    expect(btn.getAttribute("title")).toBe("Save first");
  });

  it("discard asks, then shows the published version", async () => {
    const { b, user } = await withDraft();
    await pick(user, "More actions", /discard draft/i);
    const dialog = screen.getByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: /discard draft/i }));
    expect(await screen.findByText("Published")).toBeTruthy();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello");
    expect(callsOf(b, "discardDraft")).toHaveLength(1);
  });

  it("discarding a new entry's draft leaves the screen", async () => {
    const b = createFakeBridge(sampleSeed());
    const r = await b.saveDraft("site1", {
      ref: { collection: "posts", path: "" },
      base: "",
      new: true,
      slug: "fresh",
      fields: { title: "Fresh" },
    });
    const onGone = vi.fn();
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={r.draft.entry}
        onDirty={() => {}}
        onSaved={() => {}}
        onGone={onGone}
      />,
    );
    await pick(user, "More actions", /discard draft/i);
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: /discard draft/i }),
    );
    await vi.waitFor(() => expect(onGone).toHaveBeenCalled());
  });

  it("a path conflict opens the dialog; Keep my draft restarts it and Publish is offered again", async () => {
    const { b, user } = await withDraft();
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    const dialog = await screen.findByRole("alertdialog");
    expect(await within(dialog).findByText(/"Theirs"/)).toBeTruthy();
    expect(within(dialog).getByLabelText("Your draft").textContent).toMatch(/"Hello draft"/);
    await user.click(within(dialog).getByRole("button", { name: /keep my draft/i }));
    expect(await screen.findByText(/publish it now/i)).toBeTruthy();
    expect(callsOf(b, "restartDraft")).toHaveLength(1);
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    expect(await screen.findByText("Published")).toBeTruthy();
    expect((await b.getEntry("site1", ref)).fields.title).toBe("Hello draft");
  });

  it("Use the published version discards the draft", async () => {
    const { b, user } = await withDraft();
    b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: /use the published version/i }));
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Theirs"),
    );
    expect(callsOf(b, "discardDraft")).toHaveLength(1);
  });

  it("a stale draft shows Reload, not the dialog", async () => {
    const { b, user } = await withDraft();
    b.editDraftElsewhere("site1", ref.path, { title: "From the phone" });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toMatch(/changed since it was opened/);
    expect(alert.textContent).not.toMatch(/\[conflict:/);
    expect(screen.queryByRole("alertdialog")).toBeNull();
    await user.click(within(alert).getByRole("button", { name: /reload/i }));
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("From the phone"),
    );
  });
});

describe("Save & publish on a published entry", () => {
  it("confirms once, then calls saveDirect and never saveDraft", async () => {
    const b = createFakeBridge(sampleSeed());
    const onDirectConfirmed = vi.fn();
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={() => {}}
        onSaved={() => {}}
        onDirectConfirmed={onDirectConfirmed}
      />,
    );
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await pick(user, "More actions", /save & publish/i);
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: /save & publish/i }),
    );
    expect(await screen.findByText(/not on your site yet/i)).toBeTruthy();
    expect(callsOf(b, "saveDirect") as EntryEdit[]).toMatchObject([
      { base: "rev1", fields: { title: "Hello!" } },
    ]);
    expect(callsOf(b, "saveDraft")).toEqual([]);
    expect(onDirectConfirmed).toHaveBeenCalled();
    expect(screen.getByText("Published")).toBeTruthy();
  });

  it("skips the question once confirmed this session", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={() => {}}
        onSaved={() => {}}
        directConfirmed
      />,
    );
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await pick(user, "More actions", /save & publish/i);
    await vi.waitFor(() => expect(callsOf(b, "saveDirect")).toHaveLength(1));
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });
});

describe("Drafts rows", () => {
  it("publish and discard from the list, which refreshes", async () => {
    const b = createFakeBridge(sampleSeed());
    for (const [path, title] of [
      ["content/posts/hello.md", "H"],
      ["content/posts/older.md", "O"],
    ]) {
      const e = await b.getEntry("site1", { collection: "posts", path });
      await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title } });
    }
    const onChanged = vi.fn();
    const user = userEvent.setup();
    renderScreen(<Drafts bridge={b} siteId="site1" onOpen={() => {}} onChanged={onChanged} />);
    const list = await screen.findByRole("list", { name: /drafts/i });
    const row = within(list)
      .getAllByRole("listitem")
      .find((li) => li.textContent?.startsWith("H"))!;
    await user.click(within(row).getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    await closeReview(user);
    await vi.waitFor(() =>
      expect(
        within(screen.getByRole("list", { name: /drafts/i })).getAllByRole("listitem"),
      ).toHaveLength(1),
    );
    expect((callsOf(b, "publish")[0] as DraftRef).entry.path).toBe("content/posts/hello.md");
    const left = within(screen.getByRole("list", { name: /drafts/i })).getByRole("listitem");
    await user.click(within(left).getByRole("button", { name: /discard/i }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: /discard/i }),
    );
    expect(await screen.findByText(/no drafts/i)).toBeTruthy();
    expect(onChanged).toHaveBeenCalledTimes(2);
  });

  describe("review fixes", () => {
    it("Keep my draft is refused when the published version moved again, and shows it", async () => {
      const { b, user } = await withDraft();
      b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
      await user.click(screen.getByRole("button", { name: "Publish" }));
      await publishThroughReview(user);
      const dialog = await screen.findByRole("alertdialog");
      await within(dialog).findByText(/"Theirs"/);
      b.editMainElsewhere("site1", ref.path, { title: "Theirs again" });
      await user.click(within(dialog).getByRole("button", { name: /keep my draft/i }));
      expect(await within(dialog).findByText(/changed again/i)).toBeTruthy();
      expect(await within(dialog).findByText(/"Theirs again"/)).toBeTruthy();
      expect(await b.listDrafts("site1")).toHaveLength(1);
    });

    it("leaving mid-publish un-pauses background sync", async () => {
      const b = createFakeBridge(sampleSeed());
      const e = await b.getEntry("site1", ref);
      await b.saveDraft("site1", { ref, base: e.base, fields: { title: "D" } });
      const onBusy = vi.fn();
      const user = userEvent.setup();
      const { unmount } = renderScreen(
        <EntryScreen
          bridge={b}
          siteId="site1"
          collection={posts}
          entryRef={ref}
          onDirty={() => {}}
          onSaved={() => {}}
          onBusy={onBusy}
        />,
      );
      await screen.findByText("Draft");
      const release = b.hold("publish");
      await user.click(screen.getByRole("button", { name: "Publish" }));
      await publishThroughReview(user);
      expect(onBusy).toHaveBeenLastCalledWith(true);
      unmount();
      expect(onBusy).toHaveBeenLastCalledWith(false);
      release();
    });
  });
});
