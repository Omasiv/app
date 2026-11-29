import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { StepBars } from "../../src";
import { renderThemed } from "../support/render";

describe("StepBars", () => {
  it("names the current step and marks done, current and next bars", () => {
    renderThemed(<StepBars steps={["One", "Two", "Three"]} at={1} />);
    const group = screen.getByRole("group", { name: "Step 2 of 3: Two" });
    const states = [...group.querySelectorAll("[data-state]")].map((n) =>
      n.getAttribute("data-state"),
    );
    expect(states).toEqual(["done", "on", "next"]);
    expect(group.textContent).toContain("Two");
  });
});
