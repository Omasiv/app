import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { LivePreviewPane, PreviewTab } from "../../src/content/panel";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ref = { collection: "posts", path: "content/posts/hello.md" };
const edit = { base: "r1", fields: { title: "Hello" }, body: "text" };

test("starts only when asked, then shows the entry's page and sends the edit", async () => {
  const b = createFakeBridge(sampleSeed());
  render(<LivePreviewPane bridge={b} siteId="site1" entryRef={ref} edit={edit} />);
  await userEvent.setup().click(await screen.findByRole("button", { name: "Start preview" }));
  const frame = await screen.findByTitle("Live preview");
  expect(frame.getAttribute("src")).toBe("http://127.0.0.1:4321/hello/");
  await waitFor(() => expect(b.calls.some((c) => c.method === "updatePreview")).toBe(true));
});

test("says what is missing and does not start anything itself", async () => {
  const b = createFakeBridge(sampleSeed());
  b.setPreviewOutcome("site1", {
    state: "missing",
    needs: [
      {
        name: "Hugo",
        program: "hugo",
        command: "brew install hugo",
        url: "https://gohugo.io/installation/",
      },
    ],
    limits: [],
  });
  render(<LivePreviewPane bridge={b} siteId="site1" entryRef={ref} edit={edit} />);
  await userEvent.setup().click(await screen.findByRole("button", { name: "Start preview" }));
  expect(await screen.findByText("brew install hugo")).toBeTruthy();
  expect(b.calls.filter((c) => c.method === "startPreview")).toHaveLength(1);
});

test("PreviewTab shows the clean view first, switches to the site and sets a width", async () => {
  const user = userEvent.setup();
  renderScreen(<PreviewTab clean={<p>clean view</p>} site={<p>site view</p>} />);
  expect(screen.getByText("clean view")).toBeTruthy();
  expect(screen.queryByRole("radiogroup", { name: "Width" })).toBeNull();
  await user.click(screen.getByRole("radio", { name: "Site" }));
  expect(screen.getByText("site view")).toBeTruthy();
  await user.click(screen.getByRole("radio", { name: "Phone width" }));
  expect(screen.getByText("site view").parentElement!.style.maxWidth).toBe("390px");
});

test("restarts the site's server from the toolbar", async () => {
  const b = createFakeBridge(sampleSeed());
  const user = userEvent.setup();
  render(<LivePreviewPane bridge={b} siteId="site1" entryRef={ref} edit={edit} />);
  await user.click(await screen.findByRole("button", { name: "Start preview" }));
  await user.click(await screen.findByRole("button", { name: "Restart server" }));
  await waitFor(() => expect(b.calls.some((c) => c.method === "restartPreview")).toBe(true));
  expect(await screen.findByTitle("Live preview")).toBeTruthy();
});

test("PreviewTab offers a wide layout and a full-window view", async () => {
  const user = userEvent.setup();
  let wide = false;
  renderScreen(
    <PreviewTab
      clean={<p>clean view</p>}
      site={<p>site view</p>}
      wide={false}
      onWide={() => (wide = true)}
    />,
  );
  await user.click(screen.getByRole("radio", { name: "Site" }));
  await user.click(screen.getByRole("button", { name: "Wide preview" }));
  expect(wide).toBe(true);
  await user.click(screen.getByRole("button", { name: "Full window" }));
  expect(document.querySelector(".pr-preview-tab.full")).toBeTruthy();
  // The wide switch has no meaning over the whole window.
  expect(screen.queryByRole("button", { name: "Wide preview" })).toBeNull();
  await user.click(screen.getByRole("button", { name: "Leave full window" }));
  expect(document.querySelector(".pr-preview-tab.full")).toBeNull();
});

test("stops the site's server from the toolbar", async () => {
  const b = createFakeBridge(sampleSeed());
  const user = userEvent.setup();
  render(<LivePreviewPane bridge={b} siteId="site1" entryRef={ref} edit={edit} />);
  await user.click(await screen.findByRole("button", { name: "Start preview" }));
  await user.click(await screen.findByRole("button", { name: "Stop server" }));
  expect(await screen.findByRole("button", { name: "Start preview" })).toBeTruthy();
});
