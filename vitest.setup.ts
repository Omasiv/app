import { afterEach, expect, vi } from "vitest";
import { createElement, type ReactNode } from "react";
import { cleanup } from "@testing-library/react";

afterEach(() => {
  cleanup();
  // Entry lists kept on the device (EntryList) would carry from one test's fake site to the next.
  try {
    for (const k of Object.keys(localStorage))
      if (k.startsWith("pr-entries:")) localStorage.removeItem(k);
    // A device that has had a site (see shell/onboarded.ts) would otherwise carry that into the next test.
    localStorage.removeItem("omasiv.onboarded");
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

// Tamagui components need the theme. ui/app and ui/editor tests that call render() without a wrapper get one, the way
// App provides it (renderScreen adds toasts and commands; App itself brings its own, nested fine).
vi.mock("@testing-library/react", async (orig) => {
  const rtl = await orig<typeof import("@testing-library/react")>();
  const { ThemeProvider } = await import("./ui/theme/src/web");
  const store = { get: () => "light" as const, set: () => {} };
  const Themed = ({ children }: { children: ReactNode }) =>
    createElement(ThemeProvider, { store }, children);
  return {
    ...rtl,
    render: ((ui: Parameters<typeof rtl.render>[0], opts?: Parameters<typeof rtl.render>[1]) =>
      rtl.render(
        ui,
        opts?.wrapper || !/\/ui\/(app|editor)\//.test(expect.getState().testPath ?? "")
          ? opts
          : { ...opts, wrapper: Themed },
      )) as typeof rtl.render,
  };
});
