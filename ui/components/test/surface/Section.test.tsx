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
  it("insets its heading to line up with the text inside the card below", () => {
    renderThemed(
      <Section title="Site">
        <span>body</span>
      </Section>,
    );
    // The heading sits in a column, inside the row that carries the inset and the action.
    const row = screen.getByRole("heading", { name: "Site" }).parentElement!.parentElement!;
    // jsdom can't read Tamagui's padding values; Tamagui padding classes start "_p".
    expect(row.className.split(" ").some((c) => c.startsWith("_p"))).toBe(true);
  });

  it("puts its action beside the heading", () => {
    renderThemed(
      <Section title="Collections" action={<button type="button">Add collection</button>}>
        <span>body</span>
      </Section>,
    );
    const heading = screen.getByRole("heading", { name: "Collections" });
    const action = screen.getByRole("button", { name: "Add collection" });
    expect(heading.parentElement!.parentElement!.contains(action)).toBe(true);
  });
});

describe("Notice without a title", () => {
  it("shows only its message", () => {
    renderThemed(<Notice kind="warn">Not live until you push.</Notice>);
    expect(screen.getByRole("status").textContent).toBe("Not live until you push.");
  });
});
