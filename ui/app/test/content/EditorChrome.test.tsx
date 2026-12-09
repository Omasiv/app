import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { EntryScreen } from "../../src/content/EntryScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

async function open() {
  const s = sampleSeed();
  const collections = s.schemas!.site1.collections;
  const user = userEvent.setup();
  renderScreen(
    <EntryScreen
      bridge={createFakeBridge(s)}
      siteId="site1"
      collection={collections[0]}
      entryRef={{ collection: "posts", path: "content/posts/hello.md" }}
      collections={collections}
      onDirty={() => {}}
      onSaved={() => {}}
    />,
  );
  await screen.findByRole("textbox", { name: /^Title$/ });
  return user;
}

test("the footer shows the word count and, after a save, when it was saved", async () => {
  const user = await open();
  expect(screen.getByText(/min read/)).toBeTruthy();
  await user.click(await screen.findByRole("textbox", { name: /body/i }));
  await user.keyboard("{Control>}{End}{/Control} more");
  expect(screen.getByText("Not saved yet")).toBeTruthy();
  await user.click(screen.getByRole("button", { name: /save draft/i }));
  expect(await screen.findByText(/^Saved \d/)).toBeTruthy();
});

test("drawers start closed, switch between fields and preview, and Focus hides them", async () => {
  const user = await open();
  const insp = () => screen.getByLabelText("Inspector", { selector: "aside" });
  expect(insp().hidden).toBe(true);
  await user.click(screen.getByRole("button", { name: "Fields" }));
  expect(screen.getByRole("region", { name: "Fields" })).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Preview" }));
  expect(screen.queryByRole("region", { name: "Fields" })).toBeNull();
  expect(insp().hidden).toBe(false);
  await user.click(screen.getByRole("button", { name: "Focus mode" }));
  expect(screen.getByRole("button", { name: "Focus mode" }).getAttribute("aria-pressed")).toBe(
    "true",
  );
  expect(document.querySelector(".pr-work")!.classList.contains("pr-focus")).toBe(true);
});

test("Focus mode lights the current paragraph, has a shortcut, and Esc leaves it", async () => {
  const user = await open();
  const work = () => document.querySelector(".pr-work")!;
  await user.click(await screen.findByRole("textbox", { name: /body/i }));
  await user.keyboard("{Control>}{Shift>}f{/Shift}{/Control}");
  expect(work().classList.contains("pr-focus")).toBe(true);
  // Two paragraphs; the cursor is in the last one, so the first one recedes.
  await user.keyboard("{Control>}{End}{/Control}{Enter}{Enter}Second paragraph");
  expect(document.querySelectorAll(".cm-line.cm-dim").length).toBeGreaterThan(0);
  await user.keyboard("{Escape}");
  await vi.waitFor(() => expect(work().classList.contains("pr-focus")).toBe(false));
  await vi.waitFor(() => expect(document.querySelectorAll(".cm-line.cm-dim").length).toBe(0));
});

test("the inspector resizes from its edge, is remembered, and the wide preview folds the fields", async () => {
  localStorage.removeItem("pr-inspector-width");
  // jsdom has no layout: give the pane a real width so the arrow key resizes it, not closes it.
  const measured = Element.prototype.getBoundingClientRect;
  const spy = vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (
    this: Element,
  ) {
    const rect = measured.call(this);
    return this.matches(".pr-inspector") ? { ...rect, width: 420, right: 900 } : rect;
  });
  const user = await open();
  const insp = () => screen.getByLabelText("Inspector", { selector: "aside" });
  await user.click(screen.getByRole("button", { name: "Preview" }));
  const edge = screen.getByRole("separator", { name: "Resize the inspector" });
  edge.focus();
  await user.keyboard("{ArrowLeft}");
  expect(insp().style.flexBasis).not.toBe("");
  expect(Number(localStorage.getItem("pr-inspector-width"))).toBeGreaterThan(0);
  await user.dblClick(edge);
  expect(insp().style.flexBasis).toBe("");
  expect(localStorage.getItem("pr-inspector-width")).toBeNull();

  await user.click(screen.getByRole("radio", { name: "Site" }));
  await user.click(screen.getByRole("button", { name: "Wide preview" }));
  expect(document.querySelector(".pr-work.pr-wide-preview")).toBeTruthy();
  expect(screen.queryByRole("separator", { name: "Resize the inspector" })).toBeNull();
  await user.click(screen.getByRole("button", { name: "Back to the normal layout" }));
  expect(document.querySelector(".pr-wide-preview")).toBeNull();
  spy.mockRestore();
});
