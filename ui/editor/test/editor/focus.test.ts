import { EditorView } from "@codemirror/view";
import { afterEach, describe, expect, it } from "vitest";
import { scrollBoxOf } from "../../src/editor/focus";

/** jsdom has no layout, so a box "scrolls" when we say its content is taller than it. */
function overflow(el: HTMLElement, on: boolean) {
  el.style.overflowY = "auto";
  Object.defineProperty(el, "scrollHeight", { configurable: true, value: on ? 500 : 100 });
  Object.defineProperty(el, "clientHeight", { configurable: true, value: 100 });
}

const mounted: HTMLElement[] = [];
afterEach(() => mounted.splice(0).forEach((el) => el.remove()));

function setup() {
  const page = document.createElement("div");
  page.className = "pr-page-scroll";
  const pane = document.createElement("div");
  pane.className = "pe-editor";
  page.append(pane);
  document.body.append(page);
  mounted.push(page);
  const view = new EditorView({ doc: "text", parent: pane });
  return { page, pane, view };
}

describe("scrollBoxOf", () => {
  it("is the entry page when the page is what scrolls", () => {
    const { page, pane, view } = setup();
    overflow(view.scrollDOM, false);
    overflow(pane, false);
    overflow(page, true);
    expect(scrollBoxOf(view)).toBe(page);
  });

  it("is the editor's own scroller on a writing surface, where the page does not scroll", () => {
    const { page, pane, view } = setup();
    overflow(view.scrollDOM, true);
    overflow(pane, false);
    overflow(page, false);
    expect(scrollBoxOf(view)).toBe(view.scrollDOM);
  });

  it("is the editor pane when the pane scrolls and the scroller does not", () => {
    const { page, pane, view } = setup();
    overflow(view.scrollDOM, false);
    overflow(pane, true);
    overflow(page, false);
    expect(scrollBoxOf(view)).toBe(pane);
  });

  it("falls back to the page when nothing overflows yet", () => {
    const { page, pane, view } = setup();
    overflow(view.scrollDOM, false);
    overflow(pane, false);
    overflow(page, false);
    expect(scrollBoxOf(view)).toBe(page);
  });
});
