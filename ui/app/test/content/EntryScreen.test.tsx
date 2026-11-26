import { describe, expect, it, vi } from "vitest";
import { pick } from "../support/menu";
import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { EntryEdit } from "@pressroom/bridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { NewEntry, newEntryMediaPath } from "../../src/content/NewEntry";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const posts = sampleSeed().schemas!.site1.collections[0];
const ref = { collection: "posts", path: "content/posts/hello.md" };
const saves = (b: ReturnType<typeof createFakeBridge>) =>
  b.calls.filter((c) => c.method === "saveDraft").map((c) => c.args[1] as EntryEdit);

function open(seed = sampleSeed()) {
  const b = createFakeBridge(seed);
  const onDirty = vi.fn();
  const onSaved = vi.fn();
  const user = userEvent.setup();
  renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={posts}
      entryRef={ref}
      onDirty={onDirty}
      onSaved={onSaved}
    />,
  );
  return { b, onDirty, onSaved, user };
}

describe("EntryScreen", () => {
  it("shows where the entry is read from", async () => {
    const { b, user } = open();
    expect(await screen.findByText("Published")).toBeTruthy();
    await user.type(screen.getByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    expect(await screen.findByText("Draft")).toBeTruthy();
    expect(saves(b)).toHaveLength(1);
  });

  it("field-only save omits body", async () => {
    const { b, onDirty, onSaved, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), "!");
    expect(onDirty).toHaveBeenLastCalledWith(true);
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    expect(await screen.findByText(/saved to draft/i)).toHaveProperty(
      "textContent",
      expect.stringMatching(/saved to draft/i),
    );
    const [edit] = saves(b);
    expect(edit.body).toBeUndefined();
    expect(edit.fields).toEqual({ title: "Hello!" });
    expect(edit.delete ?? []).toEqual([]);
    expect(edit.base).toBe("rev1");
    expect(onDirty).toHaveBeenLastCalledWith(false);
    expect(onSaved).toHaveBeenCalledWith(expect.objectContaining({ changed: true }));
    expect(screen.getByRole("button", { name: /save draft/i })).toHaveProperty("disabled", true);
  });

  it("an edited body is sent; saving again continues the draft", async () => {
    const { b, user } = open();
    await user.click(await screen.findByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}More.");
    await user.keyboard("{Control>}s{/Control}");
    await screen.findByText(/saved to draft/i);
    expect(saves(b)[0].body).toMatch(/More\.$/);
    await user.type(screen.getByLabelText(/^Title/), "?");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await vi.waitFor(() => expect(saves(b)).toHaveLength(2));
    expect(saves(b)[1].base).not.toBe("rev1"); // the draft's new tip
    expect(saves(b)[1].body).toBeUndefined();
  });

  it("conflict keeps edits", async () => {
    const { b, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), " mine");
    b.fail(
      "saveDraft",
      new Error(
        "changed elsewhere since it was opened; reload it [conflict:stale:content/posts/hello.md]",
      ),
    );
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/changed elsewhere/);
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello mine");
    await user.click(screen.getByRole("button", { name: /reload/i }));
    expect(await screen.findByText(/your unsaved text/i)).toBeTruthy();
    expect(screen.getByText(/Hello mine/)).toBeTruthy(); // kept to copy
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello"); // reloaded
  });

  it("read-only", async () => {
    const seed = sampleSeed();
    seed.entries!.site1[ref.path].readOnly = true;
    open(seed);
    expect(await screen.findByText(/can be read here but not edited/i)).toBeTruthy();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).readOnly).toBe(true);
    expect(screen.queryByRole("button", { name: /save draft/i })).toBeNull();
  });

  it("no changes reported", async () => {
    const { b, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.type(screen.getByLabelText(/^Title/), "{Backspace}");
    // Back to the original: nothing to save.
    expect(screen.getByRole("button", { name: /save draft/i })).toHaveProperty("disabled", true);
    expect(saves(b)).toHaveLength(0);
  });
});

const setOnline = (v: boolean) =>
  Object.defineProperty(navigator, "onLine", { value: v, configurable: true });

/** An entry with a saved draft, opened in the screen; `behind` puts the published file ahead of the draft. */
async function openDraft(opts: { behind?: boolean } = {}) {
  const b = createFakeBridge(sampleSeed());
  const e = await b.getEntry("site1", ref);
  await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Mine" } });
  if (opts.behind) b.editMainElsewhere("site1", ref.path, { title: "Theirs" });
  const user = userEvent.setup();
  const view = renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={posts}
      entryRef={ref}
      onDirty={vi.fn()}
      onSaved={vi.fn()}
    />,
  );
  return { b, user, view };
}

describe("EntryScreen banners", () => {
  it("a draft behind the published file shows the conflict banner; Compare opens the versions", async () => {
    const { user } = await openDraft({ behind: true });
    expect(
      await screen.findByText(/changed on the published site since your draft began/),
    ).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Compare" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByLabelText("Published version").textContent).toMatch(/Theirs/);
    expect(within(dialog).getByLabelText("Your draft").textContent).toMatch(/Mine/);
  });

  it("no banner for a draft that is not behind", async () => {
    await openDraft();
    await screen.findByDisplayValue("Mine");
    expect(screen.queryByText(/changed on the published site/)).toBeNull();
  });

  it("a failing change report leaves the editor working without a banner", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("getDraftChanges", new Error("boom"), 5);
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Mine" } });
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    expect(await screen.findByDisplayValue("Mine")).toBeTruthy();
    expect(screen.queryByText(/changed on the published site/)).toBeNull();
  });

  it("Keep mine restarts the draft on the published version and clears the banner", async () => {
    const { b, user } = await openDraft({ behind: true });
    await user.click(await screen.findByRole("button", { name: "Keep mine" }));
    await vi.waitFor(() => expect(screen.queryByText(/changed on the published site/)).toBeNull());
    expect(b.calls.some((c) => c.method === "restartDraft")).toBe(true);
    expect(screen.getByDisplayValue("Mine")).toBeTruthy();
  });

  it("Start again from published discards the draft", async () => {
    const { b, user } = await openDraft({ behind: true });
    await user.click(await screen.findByRole("button", { name: "Start again from published" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", {
        name: /discard draft/i,
      }),
    );
    await vi.waitFor(() => expect(screen.queryByText(/changed on the published site/)).toBeNull());
    expect(b.calls.some((c) => c.method === "discardDraft")).toBe(true);
    expect(await screen.findByDisplayValue("Theirs")).toBeTruthy();
  });

  it("offline: says so, and the form keeps what was typed", async () => {
    setOnline(false);
    try {
      const { user } = open();
      expect(await screen.findByText("You're offline.")).toBeTruthy();
      await user.type(screen.getByLabelText(/^Title/), "!");
      expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello!");
    } finally {
      setOnline(true);
    }
  });

  it("read-only names the reason", async () => {
    const seed = sampleSeed();
    seed.entries!.site1[ref.path].readOnly = true;
    seed.entries!.site1[ref.path].readOnlyReason = "MDX file";
    open(seed);
    expect(await screen.findByText(/can be read here but not edited \(MDX file\)/)).toBeTruthy();
  });

  /** Opens the draft, types a title, and lets another device save a newer draft; the next sync shows the banner. */
  async function updatedElsewhere() {
    const { b, user, view } = await openDraft();
    const title = await screen.findByLabelText(/^Title/);
    await user.clear(title);
    await user.type(title, "Mine typed");
    b.editDraftElsewhere("site1", ref.path, { title: "Theirs" });
    view.rerender(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={vi.fn()}
        onSaved={vi.fn()}
        generation={1}
      />,
    );
    await screen.findByText("Updated from another device.");
    return { b, user, view };
  }

  it("Load newer draft shows the other device's version and keeps your text to copy", async () => {
    const { user } = await updatedElsewhere();
    await user.click(screen.getByRole("button", { name: "Load newer draft" }));
    expect(await screen.findByText(/your unsaved text/i)).toBeTruthy();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Theirs");
    expect(screen.queryByText("Updated from another device.")).toBeNull();
  });

  it("Keep editing this one asks first; Cancel changes nothing", async () => {
    const { b, user } = await updatedElsewhere();
    await user.click(screen.getByRole("button", { name: "Keep editing this one" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(dialog.textContent).toMatch(/replace the newer version saved on another device/i);
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(screen.getByText("Updated from another device.")).toBeTruthy();
    expect(saves(b)).toHaveLength(1); // only the setup save
  });

  it("Start again from published asks before it discards the draft", async () => {
    const { b, user } = await openDraft({ behind: true });
    await user.click(await screen.findByRole("button", { name: "Start again from published" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(b.calls.some((c) => c.method === "discardDraft")).toBe(false);
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(b.calls.some((c) => c.method === "discardDraft")).toBe(false);
    await user.click(screen.getByRole("button", { name: "Start again from published" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", {
        name: /discard draft/i,
      }),
    );
    await vi.waitFor(() => expect(b.calls.some((c) => c.method === "discardDraft")).toBe(true));
  });

  it("Keep editing this one asks even when the entry was open as published", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    const view = renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    const title = await screen.findByLabelText(/^Title/);
    await user.type(title, " mine");
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Theirs" } }); // another device starts a draft
    view.rerender(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={vi.fn()}
        onSaved={vi.fn()}
        generation={1}
      />,
    );
    await user.click(await screen.findByRole("button", { name: "Keep editing this one" }));
    expect(await screen.findByRole("alertdialog")).toBeTruthy();
    expect(saves(b)).toHaveLength(1);
  });

  it("offline: saving still works, because a save is kept on this device", async () => {
    setOnline(false);
    try {
      const { b, user } = open();
      await user.type(await screen.findByLabelText(/^Title/), "!");
      const save = screen.getByRole("button", { name: /save draft/i });
      expect(save).toHaveProperty("disabled", false);
      expect(save.getAttribute("title")).toMatch(/kept on this device/i);
      await user.click(save);
      await vi.waitFor(() => expect(saves(b)).toHaveLength(1));
    } finally {
      setOnline(true);
    }
  });

  it("offline: Save & publish still works; the change waits to be pushed", async () => {
    setOnline(false);
    try {
      const { user } = open();
      await user.type(await screen.findByLabelText(/^Title/), "!");
      await user.click(screen.getByRole("button", { name: "More actions" }));
      const btn = screen.getByRole("menuitem", { name: /save (&|and) publish/i });
      expect(btn).toHaveProperty("disabled", false);
      expect(btn.getAttribute("title")).toMatch(/push changes/i);
    } finally {
      setOnline(true);
    }
  });

  it("discarding a draft that is on the host says it needs a connection", async () => {
    const { b, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText("Draft");
    b.discardDraft = async () => {
      throw new Error("api: discard draft: dial tcp: connection refused [offline]");
    };
    await pick(user, "More actions", /discard draft/i);
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: /discard/i }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /Discard failed: You're offline\. Discarding a draft that is on your host needs a connection\./,
    );
  });

  it("a link in the publish review's fix-first list opens the editor at that line", async () => {
    const { b, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText("Draft");
    b.setDraftCheck(ref, {
      entries: 1,
      issues: [
        {
          check: "link",
          ref,
          title: "Hello!",
          detail: "Entry not found",
          line: 2,
          url: "/posts/gone/",
        },
      ],
    });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await user.click(await screen.findByRole("button", { name: "Open Hello! at line 2" }));
    expect(screen.queryByRole("dialog")).toBeNull(); // the review closed
    await user.keyboard("X");
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("XHello body.");
  });

  it("shows the rules the entry breaks, under their fields and in a summary, and goes to a field", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setValidation(ref.path, [
      { field: "title", rule: "max", message: "Title is 5 characters; at most 3" },
      { field: "date", rule: "required", message: "date is required" },
    ]);
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={() => {}}
        onSaved={() => {}}
      />,
    );
    await screen.findByRole("textbox", { name: /^Title$/ });
    await user.click(screen.getByRole("button", { name: "Fields" }));
    expect(await screen.findByText("2 things to fix in this entry")).toBeTruthy();
    const title = screen.getByLabelText(/^Title/);
    expect(title.getAttribute("aria-invalid")).toBe("true");
    expect(screen.getAllByText("Title is 5 characters; at most 3").length).toBeGreaterThan(0);
    await user.click(screen.getByRole("button", { name: "Go to title" }));
    expect(document.activeElement).toBe(title);
  });

  it("asks again after a pause in typing, with what was typed, and updates the messages", async () => {
    const b = createFakeBridge(sampleSeed());
    b.setValidation(ref.path, [{ field: "title", rule: "max", message: "Title is too long" }]);
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={() => {}}
        onSaved={() => {}}
      />,
    );
    await screen.findByRole("textbox", { name: /^Title$/ });
    await user.click(screen.getByRole("button", { name: "Fields" }));
    await screen.findAllByText("Title is too long");
    const asked = () => b.calls.filter((c) => c.method === "validateEntry").length;
    const before = asked();
    b.setValidation(ref.path, []);
    await user.type(screen.getByLabelText(/^Title/), "!");
    expect(asked()).toBe(before); // not on every keystroke
    await vi.waitFor(() => expect(screen.queryByText("Title is too long")).toBeNull(), {
      timeout: 2000,
    });
    const last = b.calls.filter((c) => c.method === "validateEntry").at(-1)!.args[1] as {
      fields: Record<string, unknown>;
    };
    expect(last.fields).toEqual({ title: "Hello!" });
  });

  it("a validation call that fails leaves the screen as it was", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("validateEntry", new Error("repository is busy"), 5);
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={ref}
        onDirty={() => {}}
        onSaved={() => {}}
      />,
    );
    expect(await screen.findByLabelText(/^Title/)).toBeTruthy();
    expect(screen.queryByRole("alert")).toBeNull();
  });

  it("Keep editing this one, confirmed: the next save makes the draft equal to what you see", async () => {
    const { b, user } = await updatedElsewhere();
    await user.click(screen.getByRole("button", { name: "Keep editing this one" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", {
        name: "Replace newer version",
      }),
    );
    await vi.waitFor(() => expect(screen.queryByText("Updated from another device.")).toBeNull());
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText(/saved to draft/i);
    const theirs = await b.getEntry("site1", ref);
    expect(theirs.fields.title).toBe("Mine typed");
    const last = saves(b).at(-1)!;
    expect(last.fields).toEqual({ title: "Mine typed" });
    expect(last.base).not.toBe("rev1");
  });
});

describe("NewEntry", () => {
  it("creates a filename-pattern entry without requiring a title or slug", async () => {
    const seed = sampleSeed();
    const collection = { ...posts, filename: "daily/index.md" };
    seed.schemas!.site1.collections[0] = collection;
    const b = createFakeBridge(seed);
    const onCreated = vi.fn();
    const user = userEvent.setup();
    renderScreen(
      <NewEntry bridge={b} siteId="site1" collection={collection} onCreated={onCreated} />,
    );
    expect(screen.getByRole("button", { name: /create draft/i })).toHaveProperty("disabled", false);
    await user.click(screen.getByRole("button", { name: "Fields" }));
    expect(screen.queryByLabelText(/slug/i)).toBeNull();
    expect(screen.getAllByText("daily/index.md").length).toBeGreaterThan(0);
    await user.click(screen.getByRole("button", { name: /create draft/i }));
    await vi.waitFor(() =>
      expect(onCreated).toHaveBeenCalledWith({
        collection: "posts",
        path: "content/posts/daily/index.md",
      }),
    );
  });

  it("resolves nested filename patterns for relative media links", () => {
    expect(
      newEntryMediaPath(
        { ...posts, filename: "{slug}/index.md" },
        { title: "A Field Note" },
        "a-field-note",
      ),
    ).toBe("content/posts/a-field-note/index.md");
  });

  it("creates from a title and slug", async () => {
    const b = createFakeBridge(sampleSeed());
    const onCreated = vi.fn();
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={onCreated} />);
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "My First Post");
    await user.click(screen.getByRole("button", { name: "Fields" }));
    expect((screen.getByLabelText(/slug/i) as HTMLInputElement).value).toBe("my-first-post");
    await user.click(screen.getByRole("button", { name: /create/i }));
    await vi.waitFor(() =>
      expect(onCreated).toHaveBeenCalledWith({
        collection: "posts",
        path: "content/posts/my-first-post.md",
      }),
    );
    expect(saves(b)[0]).toMatchObject({
      new: true,
      base: "",
      slug: "my-first-post",
      ref: { collection: "posts", path: "" },
      fields: { title: "My First Post" },
    });
  });

  it("puts the cursor in the body editor at once and previews what is typed", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    const { container } = render(
      <NewEntry bridge={b} siteId="site1" collection={posts} onCreated={() => {}} />,
    );
    await vi.waitFor(() =>
      expect(container.querySelector(".cm-content")?.contains(document.activeElement)).toBe(true),
    );
    await user.keyboard("# Hello world");
    await user.click(screen.getByRole("button", { name: "Preview" }));
    expect(await screen.findByRole("heading", { name: "Hello world" })).toBeTruthy();
    expect(screen.getByRole("complementary", { name: "Preview" })).toBeTruthy();
  });

  it("the first pasted image makes the draft, then opens it with the image in the body", async () => {
    const seed = sampleSeed();
    seed.schemas!.site1.media = [
      { name: "default", input: "static/images", output: "/images", storage: "repo" },
    ];
    const b = createFakeBridge(seed);
    const onCreated = vi.fn();
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={onCreated} />);
    const file = new File([new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3])], "Shot 1.jpg", {
      type: "image/jpeg",
    });
    const paste = () => {
      const ev = new Event("paste", { bubbles: true, cancelable: true });
      Object.defineProperty(ev, "clipboardData", {
        value: { files: [file], types: ["Files"], getData: () => "" },
      });
      fireEvent(screen.getByRole("textbox", { name: /body/i }), ev);
    };
    // No title or slug yet: there is no file name to give the draft.
    paste();
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /Image not added: Give the entry a title or a slug/,
    );
    expect(saves(b)).toHaveLength(0);
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "Pictures");
    paste();
    await vi.waitFor(() =>
      expect(onCreated).toHaveBeenCalledWith({
        collection: "posts",
        path: "content/posts/pictures.md",
      }),
    );
    expect(saves(b).filter((e) => e.new)).toHaveLength(1);
    const entry = await b.getEntry("site1", {
      collection: "posts",
      path: "content/posts/pictures.md",
    });
    expect(entry.body).toContain("![Shot 1](/images/shot-1.jpg)");
    expect(entry.fields.title).toBe("Pictures");
  });

  it("asks which storage to use when the body's images go to a bucket nobody has picked", async () => {
    const seed = sampleSeed();
    seed.schemas!.site1.media = [
      {
        name: "default",
        input: "",
        output: "",
        storage: "s3",
        s3: { bucket: "b", publicUrl: "https://img.example.com" },
      },
    ];
    seed.storage = [
      {
        id: "st1",
        label: "First",
        kind: "s3",
        endpoint: "https://a.example.com",
        accessKeyHint: "1111",
        createdAt: "2026-11-17T00:00:00Z",
      },
      {
        id: "st2",
        label: "Second",
        kind: "s3",
        endpoint: "https://b.example.com",
        accessKeyHint: "2222",
        createdAt: "2026-11-17T00:00:00Z",
      },
    ];
    const b = createFakeBridge(seed);
    const onCreated = vi.fn();
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={onCreated} />);
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "Bucket");
    const file = new File([new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3])], "a.jpg", {
      type: "image/jpeg",
    });
    const ev = new Event("paste", { bubbles: true, cancelable: true });
    Object.defineProperty(ev, "clipboardData", {
      value: { files: [file], types: ["Files"], getData: () => "" },
    });
    fireEvent(screen.getByRole("textbox", { name: /body/i }), ev);
    const dialog = await screen.findByRole("dialog");
    await user.selectOptions(await within(dialog).findByLabelText(/^storage/i), "st2");
    await user.click(within(dialog).getByRole("button", { name: /use this storage/i }));
    await vi.waitFor(() =>
      expect(onCreated).toHaveBeenCalledWith({
        collection: "posts",
        path: "content/posts/bucket.md",
      }),
    );
    expect(
      (await b.getEntry("site1", { collection: "posts", path: "content/posts/bucket.md" })).body,
    ).toContain("![a](https://img.example.com/a.jpg)");
  });

  it("shows an existing name inline", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={() => {}} />);
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "Hello");
    await user.click(screen.getByRole("button", { name: /create/i }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/already exists/);
  });
});

describe("EntryScreen (review fixes)", () => {
  it("text typed while a save is in flight is kept", async () => {
    const { b, user } = open();
    await user.type(await screen.findByLabelText(/^Title/), "1");
    const release = b.hold("saveDraft");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await user.type(screen.getByLabelText(/^Title/), "2");
    release();
    await screen.findByText(/saved to draft/i);
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello12");
    expect(screen.getByRole("button", { name: /save draft/i })).toHaveProperty("disabled", false); // "2" is unsaved
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await vi.waitFor(() => expect(saves(b)).toHaveLength(2));
    expect(saves(b)[1]).toMatchObject({ fields: { title: "Hello12" } });
    expect(saves(b)[1].base).not.toBe("rev1");
  });

  it("a CRLF body keeps its line endings when edited", async () => {
    const seed = sampleSeed();
    seed.entries!.site1[ref.path].body = "line1\r\nline2\r\n";
    const { b, user } = open(seed);
    const box = await screen.findByRole("textbox", { name: /body/i });
    await user.click(box);
    await user.keyboard("{Control>}{Home}{/Control}x");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await vi.waitFor(() => expect(saves(b)).toHaveLength(1));
    expect(saves(b)[0].body).toBe("xline1\r\nline2\r\n");
  });

  it("typing a character and deleting it is not dirty (CRLF)", async () => {
    const seed = sampleSeed();
    seed.entries!.site1[ref.path].body = "a\r\nb\r\n";
    const { user } = open(seed);
    await user.click(await screen.findByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{Home}{/Control}x{Backspace}");
    expect(screen.getByRole("button", { name: /save draft/i })).toHaveProperty("disabled", true);
  });

  it("preview links open in the browser, not the app", async () => {
    const seed = sampleSeed();
    seed.entries!.site1[ref.path].body = "[site](https://example.com) and [local](/about)";
    const { b, user } = open(seed);
    await user.click(await screen.findByRole("button", { name: "Preview" }));
    const link = await screen.findByRole("link", { name: "site" });
    await user.click(link);
    await user.click(screen.getByRole("link", { name: "local" }));
    expect(b.calls.filter((c) => c.method === "openUrl").map((c) => c.args[0])).toEqual([
      "https://example.com/",
    ]);
  });
});

describe("NewEntry (review fixes)", () => {
  it("reports dirty and lets the slug take hyphens and spaces", async () => {
    const onDirty = vi.fn();
    const user = userEvent.setup();
    render(
      <NewEntry
        bridge={createFakeBridge(sampleSeed())}
        siteId="site1"
        collection={posts}
        onCreated={() => {}}
        onDirty={onDirty}
      />,
    );
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "x");
    await user.click(screen.getByRole("button", { name: "Fields" }));
    expect(onDirty).toHaveBeenLastCalledWith(true);
    const slug = screen.getByLabelText(/slug/i) as HTMLInputElement;
    await user.clear(slug);
    await user.type(slug, "my-new post");
    expect(slug.value).toBe("my-new-post");
    await user.clear(slug);
    await user.type(slug, "Résumé");
    expect(slug.value).toBe("resume");
  });

  it("shows the fediverse panel for a published entry of a posting collection, and where a publish goes", async () => {
    const s = sampleSeed();
    s.fediverse = [
      {
        id: "fed1",
        instance: "https://masto.example.com",
        acct: "alice@masto.example.com",
        accountId: "1001",
        displayName: "Alice",
        avatar: "",
        createdAt: "2026-11-21T10:00:00Z",
      },
    ];
    s.fediverseSites = {
      site1: {
        acct: "alice@masto.example.com",
        instance: "https://masto.example.com",
        url: "https://blog.example.com",
        key: "fediverse",
        collections: {
          posts: {
            post: "auto",
            url: "/posts/{slug}/",
            template: "{title}\n\n{url}",
            visibility: "public",
          },
        },
      },
    };
    const { user } = open(s);
    await screen.findByRole("textbox", { name: /^Title$/ });
    await pick(user, "More actions", /^Cross-post/);
    expect(await screen.findByRole("dialog", { name: "Cross-posts" })).toBeTruthy();
    await user.keyboard("{Escape}");
    await user.type(screen.getByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText("Draft");
    // A draft is not published yet: the panel is for the published entry; the Publish dialog says where it goes.
    await user.click(screen.getByRole("button", { name: /^publish/i }));
    expect(await screen.findByRole("switch", { name: "Post to Fediverse" })).toBeTruthy();
  });

  it("shows nothing about the fediverse when the site does not post", async () => {
    open();
    await screen.findByText("Published");
    expect(screen.queryByRole("region", { name: "Fediverse" })).toBeNull();
  });
});
