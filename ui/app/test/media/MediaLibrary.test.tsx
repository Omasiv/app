import { act, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { Bridge, EditorPayload, EditorResult, MediaItem } from "@omasiv/bridge";
import { Menu } from "@omasiv/components";
import {
  AltTextEditor,
  FocalPointPicker,
  MediaDetail,
  MediaGrid,
  PickFromMedia,
} from "../../src/media";

const asset: MediaItem = {
  id: "git:static/img/a.jpg",
  path: "static/img/a.jpg",
  source: "repo",
  targets: ["default"],
  kind: "image",
  size: null,
  exists: true,
  versions: [{ rev: "tip", draft: "posts/draft" }],
  usage: [],
  metadata: { alt: null, focal: null },
  metadataBase: "tip",
};

test("selects an asset by keyboard", async () => {
  const onSelect = vi.fn();
  render(<MediaGrid items={[asset]} onSelect={onSelect} />);
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard("{Enter}");
  expect(onSelect).toHaveBeenCalledWith(asset);
});

test("blocks assets from another draft", async () => {
  const onPick = vi.fn();
  render(
    <PickFromMedia
      items={[asset]}
      entryPath="posts/other.md"
      draft="posts/other"
      onPick={onPick}
    />,
  );
  expect((screen.getByRole("button", { name: "a.jpg" }) as HTMLButtonElement).disabled).toBe(true);
  await userEvent.setup().tab();
  await userEvent.setup().keyboard("{Enter}");
  expect(onPick).not.toHaveBeenCalled();
});

test("shows unknown byte size and incomplete inventory", () => {
  render(
    <MediaDetail
      item={asset}
      targetStatuses={[{ target: "default", complete: false, reason: "storage unavailable" }]}
    />,
  );
  expect(screen.getByText("Size unknown")).toBeTruthy();
  expect(screen.getByText(/storage unavailable/)).toBeTruthy();
});

test("sets an explicitly empty alt default", async () => {
  const onChange = vi.fn();
  render(<AltTextEditor value={null} onChange={onChange} />);
  await userEvent.setup().click(screen.getByRole("checkbox", { name: "Use default alt text" }));
  expect(onChange).toHaveBeenCalledWith("");
});

test("exposes a keyboard-focusable focal point range", async () => {
  const onChange = vi.fn();
  render(<FocalPointPicker value={{ x: 0.99, y: 0.4 }} onChange={onChange} />);
  const user = userEvent.setup();
  await user.tab();
  expect(document.activeElement).toBe(screen.getByRole("slider", { name: "Horizontal position" }));
  expect(screen.getByRole("slider", { name: "Horizontal position" }).getAttribute("max")).toBe("1");
  expect(screen.getByRole("slider", { name: "Horizontal position" }).getAttribute("step")).toBe(
    "0.01",
  );
  expect(onChange).not.toHaveBeenCalled();
});

test("cannot pick a published asset deleted in the destination draft", () => {
  const deleted: MediaItem = {
    ...asset,
    versions: [{ rev: "main" }, { rev: "tip", draft: "posts/draft", deleted: true }],
  };
  render(
    <PickFromMedia
      items={[deleted]}
      entryPath="posts/draft.md"
      draft="posts/draft"
      onPick={vi.fn()}
    />,
  );
  expect((screen.getByRole("button", { name: "a.jpg" }) as HTMLButtonElement).disabled).toBe(true);
});

test("uses metadata from the destination draft's copy", async () => {
  const onPick = vi.fn();
  const item: MediaItem = {
    ...asset,
    url: "/media/a.jpg",
    versions: [
      { rev: "first", draft: "posts/first", metadata: { alt: "First", focal: null } },
      { rev: "second", draft: "posts/second", metadata: { alt: "Second", focal: null } },
    ],
  };
  render(
    <PickFromMedia
      items={[item]}
      entryPath="posts/second.md"
      draft="posts/second"
      onPick={onPick}
    />,
  );
  await userEvent.setup().click(screen.getByRole("button", { name: "a.jpg" }));
  expect(onPick).toHaveBeenCalledWith(
    expect.objectContaining({ alt: "Second", url: "/media/a.jpg" }),
  );
});

import { MediaLibrary } from "../../src/media";
import { MediaPicker } from "../../src/media/MediaPicker";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const item = (n: number, extra: Partial<MediaItem> = {}): MediaItem => ({
  id: `git:static/img/${n}.jpg`,
  path: `static/img/${n}.jpg`,
  source: "repo",
  targets: ["default"],
  kind: "image",
  size: 10,
  exists: true,
  versions: [{ rev: "tip" }],
  usage: [],
  metadata: { alt: null, focal: null },
  metadataBase: "m1",
  ...extra,
});

test("with an editor window, an image opens there and a saved edit comes back to the library", async () => {
  const seed = sampleSeed();
  seed.mediaItems = { site1: [item(1)] };
  const opened: EditorPayload[] = [];
  let deliver: ((r: EditorResult) => void) | undefined;
  const b: Bridge = {
    ...createFakeBridge(seed),
    imageEditor: {
      open: vi.fn(async (p: EditorPayload) => {
        opened.push(p);
      }),
      take: vi.fn(),
      finish: vi.fn(async () => {}),
      close: vi.fn(async () => {}),
      setDirty: vi.fn(async () => {}),
      onResult: (cb) => {
        deliver = cb;
        return () => {
          deliver = undefined;
        };
      },
    },
  };
  renderScreen(<MediaLibrary bridge={b} siteId="site1" />);
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  await vi.waitFor(() => expect(opened).toHaveLength(1));
  expect(opened[0]).toMatchObject({ kind: "stored", siteId: "site1", itemId: item(1).id });
  expect(screen.queryByRole("dialog", { name: /edit 1\.jpg/i })).toBeNull();
  act(() => {
    deliver?.({ kind: "saved", ref: { path: "static/1.jpg" } as unknown as EditorResult["ref"] });
  });
  expect(await screen.findByText("Saved as a copy")).toBeTruthy();
});

function library(items: MediaItem[]) {
  const seed = sampleSeed();
  seed.mediaItems = { site1: items };
  const b = createFakeBridge(seed);
  const changed = vi.fn();
  renderScreen(<MediaLibrary bridge={b} siteId="site1" onChanged={changed} />);
  return { b, changed, user: userEvent.setup() };
}

test("the screen lists the site's media and says when there is none", async () => {
  const {} = library([]);
  expect(await screen.findByText(/no media yet/i)).toBeTruthy();
});

test("the screen filters to media nothing refers to", async () => {
  const used = item(1, {
    usage: [
      { entry: { collection: "posts", path: "content/posts/a.md" }, version: { rev: "tip" } },
    ],
  });
  const { user } = library([used, item(2)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.click(screen.getByRole("button", { name: /not used anywhere/i }));
  expect(screen.queryByRole("button", { name: "1.jpg" })).toBeNull();
  expect(screen.getByRole("button", { name: "2.jpg" })).toBeTruthy();
});

test("selecting an asset lets you set its alt text, saved as a draft", async () => {
  const { b, changed, user } = library([item(1)]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("checkbox", { name: "Use default alt text" }));
  await user.type(screen.getByLabelText("Default alt text"), "A desk");
  await user.click(screen.getByRole("button", { name: "Save as draft" }));
  await vi.waitFor(() => expect(changed).toHaveBeenCalled());
  expect(b.calls.find((c) => c.method === "saveMediaMetadata")?.args[1]).toMatchObject({
    id: "git:static/img/1.jpg",
    base: "m1",
    metadata: { alt: "A desk" },
  });
});

test("dotfiles are hidden until asked for, and missing files get a banner that filters to them", async () => {
  const { user } = library([
    item(1),
    item(2, { path: "static/img/.gitkeep", id: "git:static/img/.gitkeep", kind: "other" }),
    item(3, { exists: false }),
  ]);
  await screen.findByRole("button", { name: "1.jpg" });
  expect(screen.queryByRole("button", { name: ".gitkeep" })).toBeNull();
  await user.click(screen.getByRole("button", { name: /hide dotfiles/i }));
  expect(screen.getByRole("button", { name: ".gitkeep" })).toBeTruthy();
  expect(screen.getByRole("status").textContent).toMatch(/1 file is missing/);
  await user.click(screen.getByRole("button", { name: /show it/i }));
  expect(screen.queryByRole("button", { name: "1.jpg" })).toBeNull();
  expect(screen.getByRole("button", { name: "3.jpg" })).toBeTruthy();
});

test("the kind choice filters the grid and the list view shows a row per file", async () => {
  const { user } = library([
    item(1),
    item(2, { kind: "document", path: "static/a.pdf", id: "git:static/a.pdf" }),
  ]);
  await screen.findByRole("button", { name: "Open folder img" });
  screen.getByRole("radiogroup", { name: "Kind" });
  await user.click(screen.getByRole("radio", { name: "Documents" }));
  expect(screen.queryByRole("button", { name: "Open folder img" })).toBeNull();
  await user.click(screen.getByRole("radio", { name: "All" }));
  await user.click(screen.getByRole("radio", { name: "List" }));
  expect(screen.getAllByRole("row")).toHaveLength(3); // header + 2 files
});

test("images over 500 KB are flagged, with a banner and a filter", async () => {
  const { user } = library([item(1, { size: 734 * 1024 }), item(2)]);
  await screen.findByRole("button", { name: "1.jpg" });
  expect(screen.getByRole("status").textContent).toMatch(/1 image is over 500 KB/);
  await user.click(screen.getByRole("button", { name: /show it/i }));
  expect(screen.queryByRole("button", { name: "2.jpg" })).toBeNull();
  expect(screen.getByRole("button", { name: "1.jpg" })).toBeTruthy();
});

const jpeg = (name: string) =>
  new File([new Uint8Array([0xff, 0xd8, 0xff, 0xe0, 0, 16, 74, 70, 73, 70, 0, 1])], name, {
    type: "image/jpeg",
  });

test("adding images: choose files, pick a folder, see them added and listed", async () => {
  const { b, user } = library([item(1)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.upload(screen.getByLabelText("Choose media"), [jpeg("Harbour Dawn.jpg")]);
  const dialog = await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  expect(dialog.textContent).toMatch(/Add 1 file/);
  await user.type(await screen.findByLabelText("Folder"), "2026/travel");
  await user.click(screen.getByRole("button", { name: "Add 1 file" }));
  expect(await screen.findByText(/Added · 10×10/)).toBeTruthy();
  expect(b.calls.find((c) => c.method === "uploadMedia")?.args[1]).toMatchObject({
    name: "Harbour Dawn.jpg",
    folder: "2026/travel",
  });
  expect(await screen.findByRole("button", { name: "harbour-dawn.jpg" })).toBeTruthy();
});

test("a failed upload says why and can be retried", async () => {
  const { user } = library([item(1)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.upload(screen.getByLabelText("Choose media"), [
    new File([new Uint8Array([1, 2, 3, 4, 5, 6, 7, 8])], "broken.png", { type: "image/png" }),
  ]);
  await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  await user.click(screen.getByRole("button", { name: "Add 1 file" }));
  await vi.waitFor(() =>
    expect(screen.getByRole("status", { name: "Adding media" }).textContent).toMatch(
      /not a supported image/,
    ),
  );
  expect(screen.getByRole("button", { name: "Retry" })).toBeTruthy();
});

test("an object-storage source with no storage chosen asks which to use, then uploads", async () => {
  const seed = sampleSeed();
  seed.mediaItems = { site1: [item(1)] };
  seed.storage = [
    {
      id: "storage1",
      label: "CDN storage",
      kind: "s3",
      endpoint: "https://cdn.example.com",
      accessKeyHint: "1234",
      createdAt: "2026-01-01T00:00:00Z",
    },
  ];
  const b = createFakeBridge(seed);
  const cur = await b.getSchema("site1");
  await b.saveMediaConfig("site1", cur.media ?? [], [
    {
      name: "CDN",
      input: "",
      output: "",
      storage: "s3",
      s3: { bucket: "b", publicUrl: "https://cdn.example.com" },
    },
  ]);
  const user = userEvent.setup();
  renderScreen(<MediaLibrary bridge={b} siteId="site1" />);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.upload(screen.getByLabelText("Choose media"), [jpeg("a.jpg")]);
  await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  await user.click(screen.getByRole("button", { name: "Add 1 file" }));
  await vi.waitFor(() =>
    expect(screen.getByRole("status", { name: "Adding media" }).textContent).toMatch(
      /No storage is chosen for “CDN”/,
    ),
  );
  const storage = await b.listStorage();
  expect(storage).toHaveLength(1);
  await user.selectOptions(screen.getByLabelText("Storage for CDN"), storage[0].id);
  await user.click(screen.getByRole("button", { name: /use it and retry/i }));
  expect(await screen.findByText(/Added · 10×10/)).toBeTruthy();
});

test("picking files shows a bar; removing asks first and says what still uses them", async () => {
  const used = item(1, {
    usage: [
      { entry: { collection: "posts", path: "content/posts/a.md" }, version: { rev: "tip" } },
    ],
  });
  const { b, user } = library([used, item(2), item(3)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.click(screen.getByRole("checkbox", { name: "Select 1.jpg" }));
  await user.click(screen.getByRole("button", { name: "2.jpg" })); // with a pick, a plain click adds to it
  expect(screen.getByRole("toolbar", { name: "Selection" }).textContent).toMatch(/2 selected/);
  await user.click(screen.getByRole("button", { name: "Remove" }));
  const dialog = screen.getByRole("alertdialog");
  expect(dialog.textContent).toMatch(/still used in 1 entry/);
  await user.click(screen.getByRole("button", { name: "Remove 2 files" }));
  await vi.waitFor(() =>
    expect(b.calls.find((c) => c.method === "deleteMedia")?.args[1]).toEqual([
      "static/img/1.jpg",
      "static/img/2.jpg",
    ]),
  );
  await vi.waitFor(() => expect(screen.queryByRole("button", { name: "1.jpg" })).toBeNull());
  expect(screen.getByRole("button", { name: "3.jpg" })).toBeTruthy();
});

test("Newest puts dated files first, and files with no date stay last either way", async () => {
  const { user } = library([
    item(1, { modified: "2026-01-01T00:00:00Z" }),
    item(2),
    item(3, { modified: "2026-06-01T00:00:00Z" }),
  ]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.selectOptions(screen.getByRole("combobox", { name: "Sort by" }), "newest");
  const names = () =>
    screen
      .getAllByRole("button", { name: /^\d\.jpg$/ })
      .map((x) => x.getAttribute("aria-label") ?? x.textContent?.match(/\d\.jpg/)?.[0]);
  expect(names()).toEqual(["3.jpg", "1.jpg", "2.jpg"]);
  await user.click(
    screen.getByRole("button", { name: /switch to ascending|switch to descending/ }),
  );
  expect(names()).toEqual(["1.jpg", "3.jpg", "2.jpg"]);
});

test("the panel shows the pixel size once the picture has loaded", async () => {
  const { user } = library([item(1, { url: "https://cdn.example.com/1.jpg" })]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  const panel = await screen.findByRole("complementary", { name: /Details for 1.jpg/ });
  expect(panel.textContent).not.toMatch(/Dimensions/);
  const img = panel.querySelector("img")!;
  Object.defineProperty(img, "naturalWidth", { value: 1600 });
  Object.defineProperty(img, "naturalHeight", { value: 900 });
  fireEvent.load(img);
  expect(panel.textContent).toMatch(/Dimensions1600 × 900 px/);
});

test("an object in a bucket can be removed, with a warning that it is permanent", async () => {
  const obj = item(1, {
    id: "s3:CDN:uploads/cat.jpg",
    path: "",
    source: "s3",
    key: "uploads/cat.jpg",
    targets: ["CDN"],
    url: "https://cdn.example.com/uploads/cat.jpg",
  });
  const { b, user } = library([obj, item(2)]);
  await user.click(await screen.findByRole("button", { name: "Open folder uploads" }));
  await screen.findByRole("button", { name: "cat.jpg" });
  await user.click(screen.getByRole("checkbox", { name: "Select cat.jpg" }));
  await user.click(screen.getByRole("button", { name: "Remove" }));
  expect(screen.getByRole("alertdialog").textContent).toMatch(/deleted for good/);
  await user.click(screen.getByRole("button", { name: "Remove file" }));
  await vi.waitFor(() =>
    expect(b.calls.find((c) => c.method === "deleteStorageMedia")?.args.slice(1)).toEqual([
      "CDN",
      ["uploads/cat.jpg"],
    ]),
  );
  expect(b.calls.some((c) => c.method === "deleteMedia")).toBe(false);
  await vi.waitFor(() => expect(screen.queryByRole("button", { name: "cat.jpg" })).toBeNull());
});

test("a file can be replaced from the panel, keeping its path", async () => {
  const { b, user } = library([item(1)]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "More" }));
  await user.click(screen.getByRole("menuitem", { name: /replace file/i }));
  await user.upload(screen.getByLabelText("Choose the replacement file"), jpeg("new.jpg"));
  await vi.waitFor(() =>
    expect(b.calls.find((c) => c.method === "replaceMedia")?.args[1]).toMatchObject({
      path: "static/img/1.jpg",
    }),
  );
  expect(await screen.findByText("File replaced")).toBeTruthy();
});

test("sorting by name can be reversed", async () => {
  const { user } = library([item(1), item(2)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.selectOptions(screen.getByLabelText("Sort by"), "name");
  await user.click(screen.getByRole("button", { name: /switch to descending/i }));
  const names = screen
    .getAllByRole("button", { name: /^\d\.jpg$/ })
    .map((b) => b.getAttribute("aria-label"));
  expect(names).toEqual(["2.jpg", "1.jpg"]);
});

test("an image can be converted in the editor and saved as a copy", async () => {
  const { b, user } = library([item(1)]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  const dialog = await screen.findByRole("dialog", { name: /edit 1\.jpg/i });
  await user.click(within(dialog).getByRole("button", { name: "Output" }));
  await user.click(
    within(dialog).getByRole("checkbox", { name: "Keep the original format and quality" }),
  );
  await user.click(within(dialog).getByRole("radio", { name: "AVIF" }));
  expect(b.calls.some((c) => c.method === "previewImageEdit")).toBe(false);
  const savePreview = await within(dialog).findByRole("button", { name: "Save…" });
  await vi.waitFor(() => expect((savePreview as HTMLButtonElement).disabled).toBe(false));
  await user.click(savePreview);
  await user.click(
    within(await screen.findByRole("dialog", { name: "Save the edited image" })).getByRole(
      "button",
      { name: "Save" },
    ),
  );
  await vi.waitFor(() =>
    expect(b.calls.find((c) => c.method === "saveImageEdit")?.args[1]).toMatchObject({
      edit: { format: "avif", quality: 80 },
    }),
  );
  expect(await screen.findByText("Saved as a copy")).toBeTruthy();
});

test("converting can update the entries that use the image, as drafts", async () => {
  const used = item(1, {
    usage: [
      { entry: { collection: "posts", path: "content/posts/a.md" }, version: { rev: "tip" } },
    ],
  });
  const { b, user } = library([used]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  const dialog = await screen.findByRole("dialog", { name: /edit 1\.jpg/i });
  expect(
    within(dialog)
      .getAllByRole("status")
      .some((s) => s.textContent?.includes("10 B")),
  ).toBe(true);
  expect(b.calls.some((c) => c.method === "previewImageEdit")).toBe(false);
  // Save… is for a picture that has changed: turn it once.
  await user.click(within(dialog).getByRole("button", { name: "Rotate right" }));
  const saveBtn = within(dialog).getByRole("button", { name: "Save…" }) as HTMLButtonElement;
  await vi.waitFor(() => expect(saveBtn.disabled).toBe(false));
  await user.click(saveBtn);
  const sheet = await screen.findByRole("dialog", { name: "Save the edited image" });
  await user.click(within(sheet).getByRole("radio", { name: /update 1 entry/ }));
  await user.click(within(sheet).getByRole("button", { name: "Save" }));
  await vi.waitFor(() => expect(b.calls.find((c) => c.method === "convertImage")).toBeTruthy());
  expect(await screen.findByText(/1 entry is a draft now/)).toBeTruthy();
});

test("adds a downloadable file from the library", async () => {
  const { b, user } = library([]);
  await screen.findByText(/no media yet/i);
  await user.upload(
    screen.getByLabelText("Choose media"),
    new File(["%PDF-1.7\nexample"], "report.pdf", { type: "application/pdf" }),
  );
  const dialog = screen.getByRole("dialog", { name: /^Add \d+ files?$/ });
  await vi.waitFor(() =>
    expect(
      (within(dialog).getByRole("button", { name: "Add 1 file" }) as HTMLButtonElement).disabled,
    ).toBe(false),
  );
  await user.click(within(dialog).getByRole("button", { name: "Add 1 file" }));
  await vi.waitFor(async () =>
    expect((await b.listMedia("site1", { kind: "file" })).items[0]?.path).toMatch(/\/report\.pdf$/),
  );
});

test("the attachment picker keeps files from other drafts unavailable", async () => {
  const own = item(1, {
    id: "git:static/img/notes.txt",
    path: "static/img/notes.txt",
    kind: "file",
    url: "/img/notes.txt",
    versions: [{ rev: "main" }],
  });
  const other = item(2, {
    id: "git:static/img/private.pdf",
    path: "static/img/private.pdf",
    kind: "file",
    versions: [{ rev: "tip", draft: "posts/other" }],
  });
  const seed = sampleSeed();
  seed.mediaItems = { site1: [own, other, item(3)] };
  const onPick = vi.fn();
  render(
    <MediaPicker
      attachment
      bridge={createFakeBridge(seed)}
      siteId="site1"
      entryPath="posts/current.md"
      draft="posts/current"
      onPick={onPick}
      onUpload={vi.fn()}
      onClose={vi.fn()}
    />,
  );
  const notes = await screen.findByRole("button", { name: "notes.txt" });
  expect((screen.getByRole("button", { name: "private.pdf" }) as HTMLButtonElement).disabled).toBe(
    true,
  );
  expect(screen.queryByRole("button", { name: "3.jpg" })).toBeNull();
  await userEvent.click(notes);
  expect(onPick).toHaveBeenCalledWith(expect.objectContaining({ url: "/img/notes.txt" }));
});

test("uploads a PDF and an image dropped together", async () => {
  const { b, user } = library([]);
  await screen.findByText(/no media yet/i);
  const pdf = new File(["%PDF-1.7\nexample"], "report.PDF", { type: "application/pdf" });
  fireEvent.drop(screen.getByRole("region", { name: "Media library" }), {
    dataTransfer: { files: [pdf, jpeg("photo.jpg")] },
  });
  const dialog = screen.getByRole("dialog", { name: /^Add \d+ files?$/ });
  const add = within(dialog).getByRole("button", { name: "Add 2 files" }) as HTMLButtonElement;
  await vi.waitFor(() => expect(add.disabled).toBe(false));
  await user.click(add);
  await vi.waitFor(async () => {
    const { items } = await b.listMedia("site1", {});
    expect(items.map((i) => [i.path.split("/").at(-1), i.kind])).toEqual([
      ["photo.jpg", "image"],
      ["report.pdf", "file"],
    ]);
  });
});

test("uses the PDF thumbnail for the published version of a file", async () => {
  const pdf = item(1, {
    id: "git:static/img/report.pdf",
    path: "static/img/report.pdf",
    kind: "file",
    versions: [{ rev: "draft-tip", draft: "posts/edit" }, { rev: "published" }],
  });
  const seed = sampleSeed();
  seed.mediaItems = { site1: [pdf] };
  const pdfThumbnail = vi.fn(async () => ({ mime: "image/png", data: "cG5n" }));
  renderScreen(
    <MediaLibrary bridge={{ ...createFakeBridge(seed), pdfThumbnail }} siteId="site1" />,
  );
  const tile = await screen.findByRole("button", { name: "report.pdf" });
  await vi.waitFor(() =>
    expect(tile.querySelector("img")?.getAttribute("src")).toBe("data:image/png;base64,cG5n"),
  );
  expect(pdfThumbnail).toHaveBeenCalledWith("site1", "", pdf.path, "published");
});

test("edits an object storage image and saves a separate copy", async () => {
  const source = item(1, {
    id: "s3:default:images/photo.jpg",
    path: "",
    key: "images/photo.jpg",
    source: "s3",
    url: "https://img.example.com/images/photo.jpg",
  });
  const { b, user } = library([source]);
  await user.click(await screen.findByRole("button", { name: "photo.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  const dialog = screen.getByRole("dialog", { name: "Edit photo.jpg" });
  await user.click(within(dialog).getByRole("button", { name: "Rotate right" }));
  const save = within(dialog).getByRole("button", { name: "Save…" }) as HTMLButtonElement;
  await vi.waitFor(() => expect(save.disabled).toBe(false));
  await user.click(save);
  await user.click(
    within(await screen.findByRole("dialog", { name: "Save the edited image" })).getByRole(
      "button",
      { name: "Save" },
    ),
  );
  await vi.waitFor(async () => {
    const { items } = await b.listMedia("site1", {});
    expect(items.map((asset) => asset.key)).toEqual([
      "images/photo-edited.jpg",
      "images/photo.jpg",
    ]);
  });
});

test("the editor puts a gradient behind the picture and a canvas size around it", async () => {
  const { b, user } = library([item(1)]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  const dialog = await screen.findByRole("dialog", { name: /edit 1\.jpg/i });
  const lastEdit = () =>
    (
      b.calls.filter((c) => c.method === "saveImageEdit").at(-1)!.args[1] as {
        edit: Record<string, unknown>;
      }
    ).edit;

  await user.click(within(dialog).getByRole("button", { name: "Frame" }));
  // A link-card canvas, entered in the number fields: 1200 × 630.
  fireEvent.change(within(dialog).getByRole("spinbutton", { name: "Canvas width" }), {
    target: { value: "1200" },
  });
  fireEvent.change(within(dialog).getByRole("spinbutton", { name: "Canvas height" }), {
    target: { value: "630" },
  });
  await user.click(within(dialog).getByRole("radio", { name: "Mesh" }));
  expect(b.calls.some((c) => c.method === "previewImageEdit")).toBe(false);
  await user.click(within(dialog).getByRole("button", { name: "Save…" }));
  await user.click(
    within(screen.getByRole("dialog", { name: "Save the edited image" })).getByRole("button", {
      name: "Save",
    }),
  );
  await vi.waitFor(() =>
    expect(lastEdit().gradient).toMatchObject({
      kind: "mesh",
      colors: ["#7ef2c8", "#5b6cf0", "#c38bff", "#1d2a6b"],
    }),
  );
  expect(lastEdit()).toMatchObject({ canvasW: 1200, canvasH: 630 });
  expect(lastEdit().background).toBeUndefined();
});

test("with an editor window, an upload's edit opens there and the edited file replaces it", async () => {
  const seed = sampleSeed();
  seed.mediaItems = { site1: [item(1)] };
  const opened: EditorPayload[] = [];
  let deliver: ((r: EditorResult) => void) | undefined;
  const b: Bridge = {
    ...createFakeBridge(seed),
    imageEditor: {
      open: vi.fn(async (p: EditorPayload) => {
        opened.push(p);
      }),
      take: vi.fn(),
      finish: vi.fn(async () => {}),
      close: vi.fn(async () => {}),
      setDirty: vi.fn(async () => {}),
      onResult: (cb) => {
        deliver = cb;
        return () => {
          deliver = undefined;
        };
      },
    },
  };
  renderScreen(<MediaLibrary bridge={b} siteId="site1" />);
  const user = userEvent.setup();
  await screen.findByRole("button", { name: "1.jpg" });
  await user.upload(screen.getByLabelText("Choose media"), [jpeg("Harbour Dawn.jpg")]);
  const add = await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  await user.click(within(add).getByRole("button", { name: "Edit Harbour Dawn.jpg" }));
  await vi.waitFor(() => expect(opened).toHaveLength(1));
  expect(opened[0]).toMatchObject({ kind: "file", siteId: "site1", name: "Harbour Dawn.jpg" });
  expect(screen.queryByRole("dialog", { name: "Edit Harbour Dawn.jpg" })).toBeNull();
  act(() => {
    deliver?.({
      kind: "used",
      edited: { name: "Harbour Dawn.webp", mime: "image/webp", data: "AAAA" },
    });
  });
  expect(await within(add).findByText("Harbour Dawn.webp")).toBeTruthy();
});

test("an image can be edited before it is uploaded, and the edited file is what is added", async () => {
  const { b, user } = library([item(1)]);
  await screen.findByRole("button", { name: "1.jpg" });
  await user.upload(screen.getByLabelText("Choose media"), [
    jpeg("Harbour Dawn.jpg"),
    new File(["%PDF-1.7\nexample"], "report.pdf", { type: "application/pdf" }),
  ]);
  let add = await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  // Only images can be edited.
  expect(within(add).queryByRole("button", { name: "Edit report.pdf" })).toBeNull();
  await user.click(within(add).getByRole("button", { name: "Edit Harbour Dawn.jpg" }));
  const editor = await screen.findByRole("dialog", { name: "Edit Harbour Dawn.jpg" });
  await user.click(within(editor).getByRole("button", { name: "Output" }));
  await user.click(
    within(editor).getByRole("checkbox", { name: "Keep the original format and quality" }),
  );
  await user.click(within(editor).getByRole("radio", { name: "WebP" }));
  expect(b.calls.some((c) => c.method === "previewImageData")).toBe(false);
  expect(b.calls.some((c) => c.method === "previewImageEdit")).toBe(false); // nothing stored is touched
  const useFirst = within(editor).getByRole("button", {
    name: "Use edited image",
  }) as HTMLButtonElement;
  await vi.waitFor(() => expect(useFirst.disabled).toBe(false));
  await user.click(useFirst);
  await vi.waitFor(() =>
    expect(b.calls.find((c) => c.method === "previewImageData")?.args[1]).toMatchObject({
      format: "webp",
    }),
  );
  await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  expect(screen.queryByRole("dialog", { name: /^Edit / })).toBeNull();
  // The upload dialog steps aside while the editor is open and comes back after.
  add = await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  // The list now holds the edited file, with its sizes, and can be put back.
  expect(within(add).getByText("Harbour Dawn.webp")).toBeTruthy();
  expect(within(add).getByText(/ → /)).toBeTruthy();
  await user.click(within(add).getByRole("button", { name: "Undo edit of Harbour Dawn.webp" }));
  expect(within(add).getByText("Harbour Dawn.jpg")).toBeTruthy();
  await user.click(within(add).getByRole("button", { name: "Edit Harbour Dawn.jpg" }));
  const secondEditor = await screen.findByRole("dialog", { name: "Edit Harbour Dawn.jpg" });
  await user.click(within(secondEditor).getByRole("button", { name: "Output" }));
  await user.click(
    within(secondEditor).getByRole("checkbox", { name: "Keep the original format and quality" }),
  );
  await user.click(
    within(await screen.findByRole("dialog", { name: "Edit Harbour Dawn.jpg" })).getByRole(
      "radio",
      { name: "AVIF" },
    ),
  );
  const use = within(screen.getByRole("dialog", { name: "Edit Harbour Dawn.jpg" })).getByRole(
    "button",
    { name: "Use edited image" },
  ) as HTMLButtonElement;
  await vi.waitFor(() => expect(use.disabled).toBe(false));
  await user.click(use);
  add = await screen.findByRole("dialog", { name: /^Add \d+ files?$/ });
  await user.click(within(add).getByRole("button", { name: "Add 2 files" }));
  await vi.waitFor(() =>
    expect(
      b.calls
        .filter((c) => c.method === "uploadMedia")
        .map((c) => (c.args[1] as { name: string }).name),
    ).toContain("Harbour Dawn.avif"),
  );
});

test("closing the editor with changes asks first; an untouched editor closes at once", async () => {
  const { user } = library([item(1)]);
  await user.click(await screen.findByRole("button", { name: "1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Edit image" }));
  let dialog = await screen.findByRole("dialog", { name: /edit 1\.jpg/i });
  await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog", { name: /edit 1\.jpg/i })).toBeNull();

  await user.click(screen.getByRole("button", { name: "Edit image" }));
  dialog = await screen.findByRole("dialog", { name: /edit 1\.jpg/i });
  await user.click(within(dialog).getByRole("button", { name: "Frame" }));
  await user.type(within(dialog).getByRole("spinbutton", { name: "Canvas width" }), "1");
  await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
  const guard = await screen.findByRole("alertdialog", { name: "Discard this edit?" });
  await user.click(within(guard).getByRole("button", { name: "Keep editing" }));
  expect(screen.getByRole("dialog", { name: /edit 1\.jpg/i })).toBeTruthy();
  await user.keyboard("{Escape}"); // the open Frame card closes first
  await user.keyboard("{Escape}"); // Escape asks too
  expect(await screen.findByRole("alertdialog", { name: "Discard this edit?" })).toBeTruthy();
  await user.keyboard("{Escape}"); // and a second one closes the question
  expect(screen.queryByRole("alertdialog")).toBeNull();
  await user.click(
    within(screen.getByRole("dialog", { name: /edit 1\.jpg/i })).getByRole("button", {
      name: "Cancel",
    }),
  );
  await user.click(
    await within(await screen.findByRole("alertdialog")).findByRole("button", { name: "Discard" }),
  );
  expect(screen.queryByRole("dialog", { name: /edit 1\.jpg/i })).toBeNull();
});

test("Escape closes an open menu over a picked selection, and the selection stays", async () => {
  const seed = sampleSeed();
  seed.mediaItems = { site1: [item(1), item(2)] };
  const bridge = createFakeBridge(seed);
  const user = userEvent.setup();
  // A library Menu beside the screen: a picked selection and the menu are both live.
  renderScreen(
    <>
      <MediaLibrary bridge={bridge} siteId="site1" onChanged={vi.fn()} />
      <Menu label="Extra" items={[{ label: "Do nothing", onSelect: () => {} }]} />
    </>,
  );
  await user.click(await screen.findByRole("checkbox", { name: "Select 1.jpg" }));
  await user.click(screen.getByRole("button", { name: "Extra" }));
  expect(await screen.findByRole("menu")).toBeTruthy();
  await user.keyboard("{Escape}");
  await vi.waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
  expect((screen.getByRole("checkbox", { name: "Select 1.jpg" }) as HTMLInputElement).checked).toBe(
    true,
  );
});

test("Escape closes the command palette over a picked selection, and the selection stays", async () => {
  const { user } = library([item(1)]);
  await user.click(await screen.findByRole("checkbox", { name: "Select 1.jpg" }));
  fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
  expect(await screen.findByRole("dialog")).toBeTruthy();
  await user.keyboard("{Escape}");
  await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect((screen.getByRole("checkbox", { name: "Select 1.jpg" }) as HTMLInputElement).checked).toBe(
    true,
  );
});

test("shift-click picks the range from the last box clicked, through the group", async () => {
  const { user } = library([item(1), item(2), item(3), item(4)]);
  await user.click(await screen.findByRole("checkbox", { name: "Select 1.jpg" }));
  await user.keyboard("{Shift>}");
  await user.click(screen.getByRole("checkbox", { name: "Select 3.jpg" }));
  await user.keyboard("{/Shift}");
  for (const n of [1, 2, 3])
    expect(
      (screen.getByRole("checkbox", { name: `Select ${n}.jpg` }) as HTMLInputElement).checked,
    ).toBe(true);
  expect((screen.getByRole("checkbox", { name: "Select 4.jpg" }) as HTMLInputElement).checked).toBe(
    false,
  );
});

test("two box clicks in one batch both stick", async () => {
  library([item(1), item(2), item(3)]);
  await screen.findByRole("checkbox", { name: "Select 1.jpg" });
  act(() => {
    fireEvent.click(screen.getByRole("checkbox", { name: "Select 1.jpg" }));
    fireEvent.click(screen.getByRole("checkbox", { name: "Select 3.jpg" }));
  });
  expect((screen.getByRole("checkbox", { name: "Select 1.jpg" }) as HTMLInputElement).checked).toBe(
    true,
  );
  expect((screen.getByRole("checkbox", { name: "Select 3.jpg" }) as HTMLInputElement).checked).toBe(
    true,
  );
});

test("shift-clicking a tile picks from the box clicked last, sharing that anchor", async () => {
  const { user } = library([item(1), item(2), item(3), item(4)]);
  await user.click(await screen.findByRole("checkbox", { name: "Select 1.jpg" }));
  await user.keyboard("{Shift>}");
  await user.click(screen.getByRole("button", { name: "3.jpg" }));
  await user.keyboard("{/Shift}");
  for (const n of [1, 2, 3])
    expect(
      (screen.getByRole("checkbox", { name: `Select ${n}.jpg` }) as HTMLInputElement).checked,
    ).toBe(true);
  expect((screen.getByRole("checkbox", { name: "Select 4.jpg" }) as HTMLInputElement).checked).toBe(
    false,
  );
});

test("Escape with nothing open clears the picked selection", async () => {
  const { user } = library([item(1)]);
  await user.click(await screen.findByRole("checkbox", { name: "Select 1.jpg" }));
  await user.keyboard("{Escape}");
  await vi.waitFor(() =>
    expect(
      (screen.getByRole("checkbox", { name: "Select 1.jpg" }) as HTMLInputElement).checked,
    ).toBe(false),
  );
});
