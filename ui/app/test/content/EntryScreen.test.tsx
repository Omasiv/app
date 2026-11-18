import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { EntryEdit } from "@pressroom/bridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { NewEntry } from "../../src/content/NewEntry";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const posts = sampleSeed().schemas!.site1.collections[0];
const ref = { collection: "posts", path: "content/posts/hello.md" };
const saves = (b: ReturnType<typeof createFakeBridge>) => b.calls.filter((c) => c.method === "saveDraft").map((c) => c.args[1] as EntryEdit);

function open(seed = sampleSeed()) {
  const b = createFakeBridge(seed);
  const onDirty = vi.fn();
  const onSaved = vi.fn();
  const user = userEvent.setup();
  renderScreen(<EntryScreen bridge={b} siteId="site1" collection={posts} entryRef={ref} onDirty={onDirty} onSaved={onSaved} />);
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
    expect(await screen.findByRole("status")).toHaveProperty("textContent", expect.stringMatching(/saved to draft/i));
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
    b.fail("saveDraft", new Error("changed elsewhere since it was opened; reload it [conflict:stale:content/posts/hello.md]"));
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
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).disabled).toBe(true);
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

describe("NewEntry", () => {
  it("creates from a title and slug", async () => {
    const b = createFakeBridge(sampleSeed());
    const onCreated = vi.fn();
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={onCreated} />);
    await user.type(screen.getByLabelText(/^Title/), "My First Post");
    expect((screen.getByLabelText(/slug/i) as HTMLInputElement).value).toBe("my-first-post");
    await user.click(screen.getByRole("button", { name: /create/i }));
    await vi.waitFor(() => expect(onCreated).toHaveBeenCalledWith({ collection: "posts", path: "content/posts/my-first-post.md" }));
    expect(saves(b)[0]).toMatchObject({ new: true, base: "", slug: "my-first-post", ref: { collection: "posts", path: "" }, fields: { title: "My First Post" } });
  });

  it("shows an existing name inline", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    render(<NewEntry bridge={b} siteId="site1" collection={posts} onCreated={() => {}} />);
    await user.type(screen.getByLabelText(/^Title/), "Hello");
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
    const link = await screen.findByRole("link", { name: "site" });
    await user.click(link);
    await user.click(screen.getByRole("link", { name: "local" }));
    expect(b.calls.filter((c) => c.method === "openUrl").map((c) => c.args[0])).toEqual(["https://example.com/"]);
  });
});

describe("NewEntry (review fixes)", () => {
  it("reports dirty and lets the slug take hyphens and spaces", async () => {
    const onDirty = vi.fn();
    const user = userEvent.setup();
    render(<NewEntry bridge={createFakeBridge(sampleSeed())} siteId="site1" collection={posts} onCreated={() => {}} onDirty={onDirty} />);
    await user.type(screen.getByLabelText(/^Title/), "x");
    expect(onDirty).toHaveBeenLastCalledWith(true);
    const slug = screen.getByLabelText(/slug/i) as HTMLInputElement;
    await user.clear(slug);
    await user.type(slug, "my-new post");
    expect(slug.value).toBe("my-new-post");
    await user.clear(slug);
    await user.type(slug, "Résumé");
    expect(slug.value).toBe("resume");
  });
});
