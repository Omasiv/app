import { afterEach, describe, expect, it } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useSceneMotion } from "../../../src/onboarding/scenes/useSceneMotion";

type Listener = () => void;

function stubMatchMedia(matches: boolean) {
  const listeners = new Set<Listener>();
  window.matchMedia = ((query: string) => ({
    matches,
    media: query,
    onchange: null,
    addEventListener: (_: string, fn: Listener) => listeners.add(fn),
    removeEventListener: (_: string, fn: Listener) => listeners.delete(fn),
    addListener: () => undefined,
    removeListener: () => undefined,
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia;
}

function setHidden(hidden: boolean) {
  Object.defineProperty(document, "hidden", { configurable: true, value: hidden });
}

afterEach(() => {
  // jsdom has no matchMedia by default; restore that state for other tests.
  delete (window as Partial<Window> & { matchMedia?: unknown }).matchMedia;
  setHidden(false);
});

describe("useSceneMotion", () => {
  it("animates when motion is allowed and the page is visible", () => {
    stubMatchMedia(false);
    setHidden(false);
    const { result } = renderHook(() => useSceneMotion());
    expect(result.current.animate).toBe(true);
  });

  it("stops when the user prefers reduced motion", () => {
    stubMatchMedia(true);
    setHidden(false);
    const { result } = renderHook(() => useSceneMotion());
    expect(result.current.animate).toBe(false);
  });

  it("stops when matchMedia is missing", () => {
    setHidden(false);
    const { result } = renderHook(() => useSceneMotion());
    expect(result.current.animate).toBe(false);
  });

  it("stops when the page is hidden, and resumes when it is shown", () => {
    stubMatchMedia(false);
    setHidden(false);
    const { result } = renderHook(() => useSceneMotion());
    expect(result.current.animate).toBe(true);

    act(() => {
      setHidden(true);
      document.dispatchEvent(new Event("visibilitychange"));
    });
    expect(result.current.animate).toBe(false);

    act(() => {
      setHidden(false);
      document.dispatchEvent(new Event("visibilitychange"));
    });
    expect(result.current.animate).toBe(true);
  });
});
