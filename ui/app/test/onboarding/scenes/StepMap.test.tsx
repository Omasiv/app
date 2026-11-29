import { describe, expect, it } from "vitest";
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

  it("sets data-variant to strip", () => {
    const { container } = render(<StepMap step="setup" variant="strip" still />);
    expect(container.querySelector("aside.sc-map")?.getAttribute("data-variant")).toBe("strip");
  });
});
