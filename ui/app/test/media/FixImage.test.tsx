import { renderApp } from "../support/renderApp";
import { pick } from "../support/menu";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { MediaItem } from "@pressroom/bridge";
import { FixImage } from "../../src/media";
import { canKeepOriginalFormat } from "../../src/media/ImageEditor";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const item: MediaItem = {
  id: "git:static/images/new.png",
  source: "repo",
  path: "static/images/new.png",
  url: "/images/new.png",
  exists: true,
  targets: ["default"],
  kind: "image",
  size: 5,
  versions: [{ rev: "main" }],
  usage: [],
  metadata: { alt: null, focal: null },
  metadataBase: "main",
};

test("repairs an image through the selected library item", async () => {
  const seed = sampleSeed();
  seed.entries!.site1["content/posts/hello.md"].body = "![old](/old.png)";
  const bridge = createFakeBridge(seed);
  const ref = { collection: "posts", path: "content/posts/hello.md" };
  const [image] = await bridge.entryImages("site1", ref);
  const fixed = vi.fn();
  render(
    <FixImage
      bridge={bridge}
      siteId="site1"
      image={image}
      items={[item]}
      onFixed={fixed}
      onCancel={vi.fn()}
    />,
  );
  await userEvent.setup().click(screen.getByRole("button", { name: "new.png" }));
  await waitFor(() => expect(fixed).toHaveBeenCalledOnce());
  expect((await bridge.getEntry("site1", ref)).body).toBe("![old](/images/new.png)");
});

test("entry editor exposes the repair flow and saves a draft", async () => {
  const seed = sampleSeed();
  seed.entries!.site1["content/posts/hello.md"].body = "![old](/old.png)";
  seed.mediaItems = { site1: [item] };
  const bridge = createFakeBridge(seed);
  const { App } = await import("../../src/App");
  const user = userEvent.setup();
  await renderApp(<App bridge={bridge} />);
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  // The footer offers the repair only because this image is broken.
  await user.click(await screen.findByRole("button", { name: /1 broken image/ }));
  await user.click(await screen.findByRole("button", { name: /\/old.png · line 1/ }));
  await user.click(screen.getByRole("button", { name: "new.png" }));
  await waitFor(async () =>
    expect(
      (await bridge.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" }))
        .body,
    ).toBe("![old](/images/new.png)"),
  );
});

test("the footer has no repair button when every image resolves", async () => {
  const bridge = createFakeBridge(sampleSeed());
  const { App } = await import("../../src/App");
  const user = userEvent.setup();
  await renderApp(<App bridge={bridge} />);
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  await screen.findByLabelText(/^Title/);
  await new Promise((r) => setTimeout(r, 50));
  expect(screen.queryByRole("button", { name: /broken image/ })).toBeNull();
  await pick(user, "More actions", "Repair image…"); // still in the menu
  expect(await screen.findByText(/No image references found/)).toBeTruthy();
});

test("opening and closing the repair dialog leaves the editor in place", async () => {
  const bridge = createFakeBridge(sampleSeed());
  const { App } = await import("../../src/App");
  const user = userEvent.setup();
  await renderApp(<App bridge={bridge} />);
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  await screen.findByLabelText(/^Title/);
  await pick(user, "More actions", "Repair image…");
  await screen.findByText(/No image references found/);
  await user.click(screen.getByRole("button", { name: "Close" }));
  expect(screen.queryByText(/No image references found/)).toBeNull();
  expect(screen.getByLabelText(/^Title/)).toBeTruthy();
  expect(screen.queryByText(/could not be fully listed/)).toBeNull();
});
test("does not claim to keep formats the editor cannot encode", () => {
  expect(canKeepOriginalFormat("loop.gif", "image/gif")).toBe(false);
  expect(canKeepOriginalFormat("loop.gif", "image/jpeg")).toBe(false);
  expect(canKeepOriginalFormat("vector.svg", "image/svg+xml")).toBe(false);
  expect(canKeepOriginalFormat("photo.png", "image/png")).toBe(true);
});
