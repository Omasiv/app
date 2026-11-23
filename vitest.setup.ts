import { afterEach } from "vitest";
import { cleanup } from "@testing-library/react";

afterEach(() => {
  cleanup();
  // Entry lists kept on the device (EntryList) would carry from one test's fake site to the next.
  try {
    for (const k of Object.keys(localStorage))
      if (k.startsWith("pr-entries:")) localStorage.removeItem(k);
  } catch {
    // no storage in this environment
  }
});

// jsdom has no layout. CodeMirror measures text ranges; give it empty boxes.
const emptyRects = () => Object.assign([], { item: () => null }) as unknown as DOMRectList;
const emptyRect = () =>
  ({
    x: 0,
    y: 0,
    width: 0,
    height: 0,
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    toJSON: () => ({}),
  }) as DOMRect;
if (typeof Range !== "undefined") {
  Range.prototype.getClientRects ??= emptyRects;
  Range.prototype.getBoundingClientRect ??= emptyRect;
}
