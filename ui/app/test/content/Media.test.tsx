import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, within } from "@testing-library/react";
import userEvent, { type UserEvent } from "@testing-library/user-event";
import { EntryScreen } from "../../src/content/EntryScreen";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

/** Opens the editor pill's Add menu and picks Media from it. */
async function pickMediaFromAdd(user: UserEvent) {
  await user.click(screen.getByRole("button", { name: "Add" }));
  await user.click(screen.getByRole("menuitem", { name: "Media" }));
}

const ref = { collection: "posts", path: "content/posts/hello.md" };
const jpeg = (name = "Cover.jpg") =>
  new File([new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 1, 2, 3])], name, { type: "image/jpeg" });

function seedWithCover(storage: "repo" | "s3" = "repo"): FakeSeed {
  const seed = sampleSeed();
  const s = seed.schemas!.site1;
  s.collections[0].fields.splice(1, 0, { name: "cover", label: "Cover", type: "image" });
  s.media = [{ name: "default", input: "static/images", output: "/images", storage }];
  return seed;
}

async function openEntry(seed = seedWithCover()) {
  const b = createFakeBridge(seed);
  const user = userEvent.setup();
  const posts = seed.schemas!.site1.collections[0];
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
  await screen.findByLabelText(/^Title/);
  await screen.findByRole("textbox", { name: /body/i });
  await user.click(screen.getByRole("button", { name: "Fields" }));
  return { b, user };
}

const body = () => screen.getByRole("textbox", { name: /body/i }).textContent ?? "";

function paste(file: File) {
  const ev = new Event("paste", { bubbles: true, cancelable: true });
  Object.defineProperty(ev, "clipboardData", {
    value: { files: [file], types: ["Files"], getData: () => "" },
  });
  fireEvent(screen.getByRole("textbox", { name: /body/i }), ev);
}

describe("images", () => {
  it("choosing an image fills the field, shows it and moves the entry to its draft", async () => {
    const { b, user } = await openEntry();
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Cover/) as HTMLInputElement).value).toBe("/images/cover.jpg"),
    );
    const thumb = await screen.findByAltText("Cover preview");
    await vi.waitFor(() => expect(thumb.getAttribute("src")).toMatch(/^data:image\/jpeg;base64,/));
    expect(screen.getByText("Draft")).toBeTruthy();
    // The next save continues the image's draft.
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await vi.waitFor(() => expect(b.calls.filter((c) => c.method === "saveDraft")).toHaveLength(1));
    expect(await b.listDrafts("site1")).toHaveLength(1);
    expect((await b.getEntry("site1", ref)).fields.cover).toBe("/images/cover.jpg");
  });

  it("pasting an image inserts its Markdown, and the preview shows it", async () => {
    const { user } = await openEntry();
    paste(jpeg("Shot 1.jpg"));
    await vi.waitFor(() => expect(body()).toContain("![Shot 1](/images/shot-1.jpg)"));
    expect(body()).not.toMatch(/Uploading/);
    await user.click(screen.getByRole("button", { name: "Preview" }));
    const img = await screen.findByAltText("Shot 1");
    await vi.waitFor(() => expect(img.getAttribute("src")).toMatch(/^data:image\/jpeg/));
  });

  it("a failed upload removes its placeholder and says why", async () => {
    const { b } = await openEntry();
    b.fail("addMedia", new Error("media: the image is larger than 20 MB"));
    paste(jpeg());
    expect((await screen.findByRole("alert")).textContent).toMatch(/Image not added: .*20 MB/);
    expect(body()).not.toMatch(/Uploading|!\[/);
  });

  it("an upload to object storage with no connection says so and removes its placeholder", async () => {
    const { b } = await openEntry();
    b.fail(
      "addMedia",
      new Error(
        "api: add image: media: upload failed: could not reach cdn.example.com: dial tcp: no such host [offline]",
      ),
    );
    paste(jpeg());
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /Image not added: You're offline\. Uploading to object storage needs a connection\./,
    );
    expect(body()).not.toMatch(/Uploading|!\[/);
  });

  it("an upload to an entry changed elsewhere offers Reload", async () => {
    const { b, user } = await openEntry();
    const e = await b.getEntry("site1", ref);
    await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Elsewhere" } }); // another device
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    expect(await screen.findByRole("button", { name: /reload/i })).toBeTruthy();
    expect(await b.listDrafts("site1")).toHaveLength(1); // nothing added to the moved draft
    expect(b.images("site1")).toEqual({});
  });

  it("asks for a storage identity once, adding one", async () => {
    const { b, user } = await openEntry(seedWithCover("s3"));
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    const dialog = await screen.findByRole("dialog");
    await user.type(await within(dialog).findByLabelText(/label/i), "My R2");
    await user.type(within(dialog).getByLabelText(/endpoint/i), "https://acc.r2.example.com");
    await user.type(within(dialog).getByLabelText(/access key/i), "AKIA1234");
    await user.type(within(dialog).getByLabelText(/secret/i), "SECRET");
    await user.click(within(dialog).getByRole("button", { name: /add storage/i }));
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Cover/) as HTMLInputElement).value).toBe(
        "https://img.example.com/cover.jpg",
      ),
    );
    expect(b.calls.filter((c) => c.method === "bindStorage")).toHaveLength(1);
    expect((await b.listStorage())[0]).toMatchObject({ label: "My R2", accessKeyHint: "1234" });
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg("b.jpg"));
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Cover/) as HTMLInputElement).value).toBe(
        "https://img.example.com/b.jpg",
      ),
    );
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("an image field uploads to its own media target", async () => {
    const seed = seedWithCover();
    const s = seed.schemas!.site1;
    s.media!.push({
      name: "covers",
      input: "",
      output: "",
      storage: "s3",
      s3: {
        bucket: "covers",
        publicUrl: "https://cdn.example.com",
        endpoint: "https://e.example.com",
      },
    });
    s.collections[0].fields.find((f) => f.name === "cover")!.media = "covers";
    seed.storage = [
      {
        id: "st1",
        label: "E",
        kind: "s3",
        endpoint: "https://e.example.com",
        accessKeyHint: "1234",
        createdAt: "2026-11-17T00:00:00Z",
      },
    ];
    const { b, user } = await openEntry(seed);
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Cover/) as HTMLInputElement).value).toBe(
        "https://cdn.example.com/cover.jpg",
      ),
    );
    expect(b.calls.find((c) => c.method === "addMedia")!.args[1]).toMatchObject({
      media: "covers",
    });
    // The body still goes to the default (repo) target.
    paste(jpeg("in-body.jpg"));
    await vi.waitFor(() => expect(body()).toContain("![in-body](/images/in-body.jpg)"));
  });

  const cat = {
    id: "git:static/images/cat.jpg",
    path: "static/images/cat.jpg",
    url: "/images/cat.jpg",
    source: "repo",
    targets: ["default"],
    kind: "image",
    size: 2048,
    exists: true,
    versions: [{ rev: "tip" }],
    usage: [],
    metadata: { alt: "A sleepy cat", focal: null },
    metadataBase: "m1",
  } as const;

  it("/media opens a dialog of the site's images with previews, and the one you pick goes in the text", async () => {
    const seed = seedWithCover();
    seed.mediaItems = {
      site1: [{ ...cat, versions: [...cat.versions], usage: [], targets: [...cat.targets] }],
    };
    const { user } = await openEntry(seed);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}{Enter}/media");
    await screen.findByRole("option", { name: /Media/ });
    await new Promise((r) => setTimeout(r, 100));
    await user.keyboard("{Enter}");
    const dialog = await screen.findByRole("dialog", { name: /add an image/i });
    const tile = await within(dialog).findByRole("button", { name: "cat.jpg" });
    expect(within(tile).getByText("Repository")).toBeTruthy();
    expect(tile.querySelector(".md-thumb-box")).toBeTruthy(); // the preview box; Thumb fills it as the picture loads
    await user.click(tile);
    expect(screen.queryByRole("dialog", { name: /add an image/i })).toBeNull();
    expect(body()).toContain("![A sleepy cat](/images/cat.jpg)");
  });

  it("the dialog shows object storage images with their bucket, and says what is not listed", async () => {
    const seed = seedWithCover();
    seed.schemas!.site1.media!.push({
      name: "covers",
      input: "",
      output: "",
      storage: "s3",
      s3: { bucket: "cover-bucket", publicUrl: "https://cdn.example.com" },
    });
    seed.mediaItems = {
      site1: [
        { ...cat, versions: [...cat.versions], usage: [], targets: [...cat.targets] },
        {
          ...cat,
          id: "s3:covers:a.jpg",
          path: "",
          key: "a.jpg",
          url: "https://cdn.example.com/a.jpg",
          source: "s3",
          targets: ["covers"],
          versions: [],
          usage: [],
        },
      ],
    };
    const { user } = await openEntry(seed);
    await pickMediaFromAdd(user);
    const dialog = await screen.findByRole("dialog", { name: /add an image/i });
    const remote = await within(dialog).findByRole("button", { name: "a.jpg" });
    expect(within(remote).getByText("Object storage")).toBeTruthy();
    expect(remote.textContent).toContain("cover-bucket");
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Source" }), "default");
    expect(within(dialog).queryByRole("button", { name: "a.jpg" })).toBeNull();
    expect(within(dialog).getByRole("button", { name: "cat.jpg" })).toBeTruthy();
  });

  it("the dialog can send you to the file picker, and Cancel leaves the text alone", async () => {
    const { user } = await openEntry();
    const before = body();
    await pickMediaFromAdd(user);
    await user.click(await screen.findByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("dialog", { name: /add an image/i })).toBeNull();
    expect(body()).toBe(before);
    await pickMediaFromAdd(user);
    const click = vi.spyOn(
      screen.getByLabelText("Choose images to add") as HTMLInputElement,
      "click",
    );
    await user.click(await screen.findByRole("button", { name: /upload a new image/i }));
    expect(click).toHaveBeenCalled();
    expect(screen.queryByRole("dialog", { name: /add an image/i })).toBeNull();
  });

  it("several images at once all land in one draft", async () => {
    const { b } = await openEntry();
    paste(jpeg("a.jpg"));
    paste(jpeg("b.jpg"));
    paste(jpeg("c.jpg"));
    await vi.waitFor(() => expect(body()).toContain("![c](/images/c.jpg)"));
    expect(body()).toContain("![a](/images/a.jpg)");
    expect(body()).toContain("![b](/images/b.jpg)");
    expect(Object.keys(b.images("site1"))).toHaveLength(3);
    expect(await b.listDrafts("site1")).toHaveLength(1);
    expect(screen.queryByRole("button", { name: /reload/i })).toBeNull();
  });

  it("a save while an image uploads waits for it and sends the new base", async () => {
    const { b, user } = await openEntry();
    const release = b.hold("addMedia");
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    await user.type(screen.getByLabelText(/^Title/), "!");
    await user.keyboard("{Control>}s{/Control}");
    release();
    await screen.findByText(/saved to draft/i);
    // The title typed during the upload survived the field update.
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello!");
    expect((screen.getByLabelText(/^Cover/) as HTMLInputElement).value).toBe("/images/cover.jpg");
    expect(await b.listDrafts("site1")).toHaveLength(1);
  });

  it("two uploads waiting for storage share one question", async () => {
    const seed = seedWithCover("s3");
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
    const { b, user } = await openEntry(seed);
    paste(jpeg("a.jpg"));
    paste(jpeg("b.jpg"));
    const dialog = await screen.findByRole("dialog");
    await user.selectOptions(await within(dialog).findByLabelText(/^storage/i), "st2");
    await user.click(within(dialog).getByRole("button", { name: /use this storage/i }));
    await vi.waitFor(() => expect(body()).toContain("![b](https://img.example.com/b.jpg)"));
    expect(body()).toContain("![a](https://img.example.com/a.jpg)");
    expect(body()).not.toMatch(/Uploading/);
    expect((await b.listSites())[0].storageBindings).toEqual({ default: "st2" });
  });

  it("keys a bucket refuses point to Settings", async () => {
    const seed = seedWithCover("s3");
    seed.storage = [
      {
        id: "st1",
        label: "R2",
        kind: "s3",
        endpoint: "https://r2.example.com",
        accessKeyHint: "1111",
        createdAt: "2026-11-17T00:00:00Z",
      },
    ];
    const { b, user } = await openEntry(seed);
    b.fail(
      "addMedia",
      new Error("media: upload failed: bucket site answered 403 SignatureDoesNotMatch"),
    );
    await user.upload(screen.getByLabelText(/choose image for cover/i), jpeg());
    expect(await screen.findByText(/settings → object storage/i)).toBeTruthy();
    expect(screen.queryByRole("dialog")).toBeNull();
  });
});
