import { afterEach, describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { WELCOME } from "../../../src/onboarding/scenes/beats";
import { WelcomeScene } from "../../../src/onboarding/scenes/WelcomeScene";

afterEach(() => {
  delete (window as Partial<Window> & { matchMedia?: unknown }).matchMedia;
});

describe("WelcomeScene", () => {
  it("shows the finished picture when still", () => {
    render(<WelcomeScene still />);
    const svg = screen.getByRole("img", { name: WELCOME.caption });
    expect(svg.getAttribute("data-still")).toBe("true");
    const text = svg.textContent ?? "";
    for (const s of [
      "posts/hello-world.md",
      "title: Hello, world",
      "Add hello-world · 3f9a1c",
      "your repository",
      "your site",
    ]) {
      expect(text).toContain(s);
    }
    expect(text).not.toContain("no server");
  });

  it("chooses the still frame when the user prefers reduced motion", () => {
    window.matchMedia = ((query: string) => ({
      matches: true,
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    })) as unknown as typeof window.matchMedia;
    render(<WelcomeScene />);
    expect(screen.getByRole("img", { name: WELCOME.caption }).getAttribute("data-still")).toBe(
      "true",
    );
  });

  it("plays when motion is allowed and still is not forced", () => {
    window.matchMedia = ((query: string) => ({
      matches: false,
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    })) as unknown as typeof window.matchMedia;
    render(<WelcomeScene />);
    const svg = screen.getByRole("img", { name: WELCOME.caption });
    expect(svg.getAttribute("data-still")).toBe("false");
    expect(svg.textContent).toContain("no server");
  });
});
