import { afterEach, describe, expect, it } from "vitest";
import { act, render, screen } from "@testing-library/react";
import { useTheme } from "@tamagui/core";
import { parseMode, resolveMode, type PreferenceStore } from "../src";
import * as root from "../src";
import { ThemeProvider, useThemeMode } from "../src/web";

type Listener = (e: { matches: boolean }) => void;
function mockDark(initial: boolean) {
  const listeners = new Set<Listener>();
  const mq = {
    matches: initial,
    media: "(prefers-color-scheme: dark)",
    addEventListener: (_: string, l: Listener) => listeners.add(l),
    removeEventListener: (_: string, l: Listener) => listeners.delete(l),
  };
  window.matchMedia = ((q: string) => ({
    ...mq,
    media: q,
    matches: mq.matches,
  })) as unknown as typeof window.matchMedia;
  return {
    set(dark: boolean) {
      mq.matches = dark;
      listeners.forEach((l) => l({ matches: dark }));
    },
  };
}
const memory = (
  init: Record<string, string> = {},
): PreferenceStore & { data: Record<string, string> } => {
  const data = { ...init };
  return { data, get: (k) => data[k] ?? null, set: (k, v) => void (data[k] = v) };
};

function Probe() {
  const { mode, resolved, setMode } = useThemeMode();
  const t = useTheme();
  return (
    <div>
      <span data-testid="mode">{mode}</span>
      <span data-testid="resolved">{resolved}</span>
      <span data-testid="accent">{String(t.accent?.val ?? "")}</span>
      <button onClick={() => setMode("dark")}>dark</button>
    </div>
  );
}

afterEach(() => {
  delete document.documentElement.dataset.theme;
});

describe("mode helpers", () => {
  it("parses only known modes", () => {
    expect(parseMode("dark")).toBe("dark");
    expect(parseMode("purple")).toBe("system");
    expect(parseMode(null)).toBe("system");
  });
  it("resolves system from the OS", () => {
    expect(resolveMode("system", true)).toBe("dark");
    expect(resolveMode("light", true)).toBe("light");
  });
});

describe("ThemeProvider", () => {
  it("follows the OS in system mode, also when it changes", () => {
    const os = mockDark(false);
    render(
      <ThemeProvider store={memory()}>
        <Probe />
      </ThemeProvider>,
    );
    expect(screen.getByTestId("mode").textContent).toBe("system");
    expect(screen.getByTestId("resolved").textContent).toBe("light");
    expect(document.documentElement.dataset.theme).toBe("light");
    act(() => os.set(true));
    expect(screen.getByTestId("resolved").textContent).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(screen.getByTestId("accent").textContent).toBe("#8ea6f2");
  });

  it("saves a chosen mode and applies it", () => {
    mockDark(false);
    const store = memory();
    render(
      <ThemeProvider store={store}>
        <Probe />
      </ThemeProvider>,
    );
    act(() => screen.getByRole("button", { name: "dark" }).click());
    expect(store.data["theme"]).toBe("dark");
    expect(screen.getByTestId("resolved").textContent).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
  });

  it("starts from the saved mode", () => {
    mockDark(false);
    render(
      <ThemeProvider store={memory({ theme: "dark" })}>
        <Probe />
      </ThemeProvider>,
    );
    expect(screen.getByTestId("resolved").textContent).toBe("dark");
    expect(screen.getByTestId("accent").textContent).toBe("#8ea6f2");
  });

  it("falls back to system when the store throws or holds junk", () => {
    mockDark(true);
    const broken: PreferenceStore = {
      get: () => {
        throw new Error("blocked");
      },
      set: () => {
        throw new Error("blocked");
      },
    };
    const { unmount } = render(
      <ThemeProvider store={broken}>
        <Probe />
      </ThemeProvider>,
    );
    expect(screen.getByTestId("mode").textContent).toBe("system");
    act(() => screen.getByRole("button", { name: "dark" }).click());
    expect(screen.getByTestId("resolved").textContent).toBe("dark");
    unmount();
    render(
      <ThemeProvider store={memory({ theme: "purple" })}>
        <Probe />
      </ThemeProvider>,
    );
    expect(screen.getByTestId("mode").textContent).toBe("system");
  });

  it("writes the CSS variables for the resolved scheme", () => {
    mockDark(false);
    render(
      <ThemeProvider store={memory({ theme: "dark" })}>
        <Probe />
      </ThemeProvider>,
    );
    const style = document.head.querySelector("style[data-pr-theme]");
    expect(style?.textContent).toContain("--color-bg: #121211;");
  });
  it("defines the spinner animation, still under reduced motion", () => {
    mockDark(false);
    render(
      <ThemeProvider store={memory()}>
        <Probe />
      </ThemeProvider>,
    );
    const css = document.head.querySelector("style[data-pr-theme]")?.textContent ?? "";
    expect(css).toContain("@keyframes pr-spin");
    expect(css).toMatch(/\.pr-spin\s*\{[^}]*animation:/);
    expect(css).toContain("prefers-reduced-motion");
  });
  it("clears data-theme when it unmounts", () => {
    mockDark(false);
    const { unmount } = render(
      <ThemeProvider store={memory({ theme: "dark" })}>
        <Probe />
      </ThemeProvider>,
    );
    expect(document.documentElement.dataset.theme).toBe("dark");
    unmount();
    expect(document.documentElement.dataset.theme).toBeUndefined();
  });
});

describe("package entry points", () => {
  it("the root entry is mobile-safe: no web provider", () => {
    expect("ThemeProvider" in root).toBe(false);
    expect("useThemeMode" in root).toBe(false);
  });
});
