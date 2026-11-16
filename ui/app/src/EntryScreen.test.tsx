import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { EntryEdit } from "@pressroom/bridge";
import { EntryScreen } from "./EntryScreen";
import { NewEntry } from "./NewEntry";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

const posts = sampleSeed().schemas!.site1.collections[0];
const ref = { collection: "posts", path: "content/posts/hello.md" };
const saves = (b: ReturnType<typeof createFakeBridge>) => b.calls.filter((c) => c.method === "saveDraft").map((c) => c.args[1] as EntryEdit);

function open(seed = sampleSeed()) {
  const b = createFakeBridge(seed);
  const onDirty = vi.fn();
  const onSaved = vi.fn();
  const user = userEvent.setup();
  render(<EntryScreen bridge={b} siteId="site1" collection={posts} entryRef={ref} onDirty={onDirty} onSaved={onSaved} />);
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
    await user.keyboard("{Meta>}s{/Meta}");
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
    b.fail("saveDraft", new Error("changed elsewhere since it was opened; reload it"));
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
