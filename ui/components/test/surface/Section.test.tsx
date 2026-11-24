import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Notice, Section } from "../../src";
import { renderThemed } from "../support/render";

describe("Section", () => {
  it("is a region named by its heading, with a description", () => {
    renderThemed(
      <Section title="Site" description="What the site is called.">
        <span>body</span>
      </Section>,
    );
    const region = screen.getByRole("region", { name: "Site" });
    expect(screen.getByRole("heading", { name: "Site" })).toBeTruthy();
    expect(region.textContent).toContain("What the site is called.");
    expect(region.textContent).toContain("body");
  });
});

describe("Notice without a title", () => {
  it("shows only its message", () => {
    renderThemed(<Notice kind="warn">Not live until you push.</Notice>);
    expect(screen.getByRole("status").textContent).toBe("Not live until you push.");
  });
});
