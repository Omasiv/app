import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { BEATS } from "../../../src/onboarding/scenes/beats";
import { StepMap } from "../../../src/onboarding/scenes/StepMap";

describe("StepMap", () => {
  it("renders nothing for the welcome step", () => {
    const { container } = render(<StepMap step="welcome" variant="side" still />);
    expect(container.querySelector("aside")).toBeNull();
  });

  it("shows the sign-in beat and its caption", () => {
    const { container } = render(<StepMap step="signin" variant="side" still />);
    const aside = container.querySelector("aside.sc-map");
    expect(aside?.getAttribute("data-beat")).toBe("signin");
    expect(screen.getByText(BEATS.signin.caption).tagName).toBe("P");
    expect(screen.getByText(BEATS.signin.caption).className).toBe("sc-caption");
  });

  it("keeps the same aside and swaps to the repository beat on a step change", async () => {
    const { container, rerender } = render(<StepMap step="signin" variant="side" still />);
    const aside = container.querySelector("aside.sc-map");
    rerender(<StepMap step="repository" variant="side" still />);
    expect(container.querySelector("aside.sc-map")).toBe(aside);
    expect(aside?.getAttribute("data-beat")).toBe("repository");
    expect(screen.getByText(BEATS.repository.caption)).toBeTruthy();
    await waitFor(() => {
      expect(container.querySelectorAll("svg[data-beat]").length).toBe(1);
    });
  });

  // Regression: a beat inside the cross-fade must actually play. `AnimatePresence initial={false}`
  // is inherited by every motion element below it and blocks their mount animation, so each beat
  // sat on its first frame (open lock, no check) and never started its loop.
  describe("when motion is allowed", () => {
    beforeEach(() => {
      vi.stubGlobal("matchMedia", (query: string) => ({
        matches: false,
        media: query,
        onchange: null,
        addEventListener: () => {},
        removeEventListener: () => {},
        addListener: () => {},
        removeListener: () => {},
        dispatchEvent: () => false,
      }));
    });
    afterEach(() => {
      vi.unstubAllGlobals();
    });

    it("plays the beat: the key layer moves after mount", async () => {
      const { container } = render(<StepMap step="signin" variant="side" />);
      const key = container.querySelector('[data-layer="key"]')?.parentElement;
      expect(key).toBeTruthy();
      const first = key?.style.transform;
      await waitFor(() => expect(key?.style.transform).not.toBe(first), { timeout: 4000 });
    }, 8000);
  });

  it("sets data-variant to strip", () => {
    const { container } = render(<StepMap step="setup" variant="strip" still />);
    expect(container.querySelector("aside.sc-map")?.getAttribute("data-variant")).toBe("strip");
  });
});
