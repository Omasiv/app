import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test, vi } from "vitest";
import type { MediaItem } from "@omasiv/bridge";
import { ImageEditor } from "../../src/media/ImageEditor";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";

const item: MediaItem = {
  id: "git:static/photo.jpg",
  path: "static/photo.jpg",
  url: "/photo.jpg",
  source: "repo",
  targets: ["default"],
  kind: "image",
  size: 600 * 1024,
  exists: true,
  versions: [{ rev: "main" }],
  usage: [],
  metadata: { alt: null, focal: null },
  metadataBase: "main",
};

test.each(["Linear", "Solid", "None"])(
  "saving sends the selected %s background only when requested",
  async (mode) => {
    const bridge = createFakeBridge(sampleSeed());
    render(
      <ImageEditor
        bridge={bridge}
        siteId="site1"
        online
        item={item}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    const user = userEvent.setup();
    const editor = within(screen.getByRole("dialog", { name: "Edit photo.jpg" }));
    await user.click(screen.getByRole("button", { name: "Frame" }));
    await user.click(editor.getByRole("radio", { name: "Linear" }));
    await user.click(editor.getByRole("radio", { name: "Sea" }));
    await user.click(editor.getByRole("button", { name: "+ Stop" }));
    if (mode !== "Linear") await user.click(editor.getByRole("radio", { name: mode }));
    // With no background there is nothing to save yet, so turn the picture once.
    if (mode === "None") await user.click(editor.getByRole("button", { name: "Rotate left" }));
    expect(bridge.calls.some((c) => c.method === "previewImageEdit")).toBe(false);
    await user.click(editor.getByRole("button", { name: "Save…" }));
    await user.click(
      within(screen.getByRole("dialog", { name: "Save the edited image" })).getByRole("button", {
        name: "Save",
      }),
    );
    await vi.waitFor(() =>
      expect(bridge.calls.some((c) => c.method === "saveImageEdit")).toBe(true),
    );
    const ops = (
      bridge.calls.find((c) => c.method === "saveImageEdit")!.args[1] as {
        edit: { background?: string; gradient?: { kind: string; angle: number; stops: unknown[] } };
      }
    ).edit;
    if (mode === "Linear") {
      expect(ops.gradient).toMatchObject({
        kind: "linear",
        angle: 135,
        stops: [
          { color: "#9fe2d6", pos: 0 },
          { color: "#2f6f8e", pos: 100 },
          { color: "#2f6f8e", pos: 100 },
        ],
      });
      expect(ops.background).toBeUndefined();
    } else {
      expect(ops.gradient).toBeUndefined();
      expect(ops.background).toBe(mode === "Solid" ? "#ffffff" : undefined);
    }
  },
);

// Spec: Escape closes the open tool card first, then the editor (through its unsaved check).
test("Escape closes the open tool card first, then the editor", async () => {
  const onClose = vi.fn();
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={item}
      onClose={onClose}
      onSaved={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  const dialog = await screen.findByRole("dialog", { name: /^Edit /i });
  expect(within(dialog).getByRole("region", { name: "Crop" })).toBeTruthy();
  await user.keyboard("{Escape}");
  expect(within(dialog).queryByRole("region", { name: "Crop" })).toBeNull();
  expect(onClose).not.toHaveBeenCalled();
  await user.keyboard("{Escape}");
  expect(onClose).toHaveBeenCalled();
});

// Spec: ⌘S runs Save… once there are changes to save.
test("⌘S opens the save sheet once the picture has changes", async () => {
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={item}
      onClose={vi.fn()}
      onSaved={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  const dialog = await screen.findByRole("dialog", { name: /^Edit /i });
  await user.keyboard("{Control>}s{/Control}");
  expect(screen.queryByRole("dialog", { name: "Save the edited image" })).toBeNull();
  await user.click(
    within(screen.getByRole("toolbar", { name: "Image tools" })).getByRole("button", {
      name: "Flip horizontally",
    }),
  );
  expect(dialog).toBeTruthy();
  await user.keyboard("{Control>}s{/Control}");
  expect(await screen.findByRole("dialog", { name: "Save the edited image" })).toBeTruthy();
});

test("a large stored image offers to resize it, and rotate and flip stay in the tool bar", async () => {
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={item}
      onClose={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Resize myself" }));
  expect(screen.getByRole("button", { name: "Size" }).getAttribute("aria-pressed")).toBe("true");
  const toolbar = within(screen.getByRole("toolbar", { name: "Image tools" }));
  await user.click(toolbar.getByRole("button", { name: "Flip horizontally" }));
  expect(
    toolbar.getByRole("button", { name: "Flip horizontally" }).getAttribute("aria-pressed"),
  ).toBe("true");
  // A flip changes the shape, so Split is off, and says why.
  expect(screen.getByRole("radio", { name: "Split" }).hasAttribute("disabled")).toBe(true);
});

// The editor loads the picture into its own Image, so tests give it a fixed natural size.
function stubPicture(w: number, h: number) {
  class Picture {
    naturalWidth = w;
    naturalHeight = h;
    onload: (() => void) | null = null;
    set src(_v: string) {
      queueMicrotask(() => this.onload?.());
    }
  }
  vi.stubGlobal("Image", Picture);
}

afterEach(() => vi.unstubAllGlobals());

const field = (scope: ReturnType<typeof within>, name: string) =>
  (scope.getByRole("spinbutton", { name }) as HTMLInputElement).value;

// Spec: with the canvas's aspect lock on, typing one side keeps the picture's shape.
test("the canvas aspect lock keeps the shape while a side is typed", async () => {
  stubPicture(1000, 500);
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={{ ...item, url: "https://example.test/photo.jpg" }}
      onClose={vi.fn()}
      onSaved={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Frame" }));
  const frame = within(screen.getByRole("region", { name: "Frame" }));
  await vi.waitFor(() => expect(field(frame, "Canvas width")).toBe("1000"));
  expect(field(frame, "Canvas height")).toBe("500");

  await user.click(frame.getByRole("checkbox", { name: "Lock aspect ratio" }));
  fireEvent.change(frame.getByRole("spinbutton", { name: "Canvas width" }), {
    target: { value: "500" },
  });
  expect(field(frame, "Canvas height")).toBe("250");
  fireEvent.change(frame.getByRole("spinbutton", { name: "Canvas height" }), {
    target: { value: "100" },
  });
  expect(field(frame, "Canvas width")).toBe("200");

  // Unlocked, each side is free again.
  await user.click(frame.getByRole("checkbox", { name: "Lock aspect ratio" }));
  fireEvent.change(frame.getByRole("spinbutton", { name: "Canvas width" }), {
    target: { value: "400" },
  });
  expect(field(frame, "Canvas width")).toBe("400");
  expect(field(frame, "Canvas height")).toBe("100");
});

// Spec: the output size's aspect lock keeps the height to the picture's shape, and it is on by default.
test("the size aspect lock follows the width, and unlocking lets the height change alone", async () => {
  stubPicture(1000, 500);
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={{ ...item, url: "https://example.test/photo.jpg" }}
      onClose={vi.fn()}
      onSaved={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Size" }));
  const size = within(screen.getByRole("region", { name: "Size" }));
  const lock = size.getByRole("checkbox", { name: "Lock aspect ratio" });
  expect((lock as HTMLInputElement).checked).toBe(true);

  fireEvent.change(size.getByRole("spinbutton", { name: "Output width" }), {
    target: { value: "500" },
  });
  expect(field(size, "Output height")).toBe("250");

  await user.click(lock);
  fireEvent.change(size.getByRole("spinbutton", { name: "Output height" }), {
    target: { value: "100" },
  });
  expect(field(size, "Output width")).toBe("500");
  expect(field(size, "Output height")).toBe("100");
});

// Spec: the canvas is there from the start and follows the output size, so the Frame tool shows the
// size the picture will be saved at.
test("the canvas follows the output size", async () => {
  stubPicture(1000, 500);
  render(
    <ImageEditor
      bridge={createFakeBridge(sampleSeed())}
      siteId="site1"
      online
      item={{ ...item, url: "https://example.test/photo.jpg" }}
      onClose={vi.fn()}
      onSaved={vi.fn()}
    />,
  );
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Size" }));
  const size = within(screen.getByRole("region", { name: "Size" }));
  fireEvent.change(size.getByRole("spinbutton", { name: "Output width" }), {
    target: { value: "500" },
  });
  await user.click(screen.getByRole("button", { name: "Frame" }));
  const frame = within(screen.getByRole("region", { name: "Frame" }));
  expect(field(frame, "Canvas width")).toBe("500");
  expect(field(frame, "Canvas height")).toBe("250");
});
