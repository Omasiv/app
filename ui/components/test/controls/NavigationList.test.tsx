import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NavigationList } from "../../src";
import { renderThemed } from "../support/render";

function Grid({ columns }: { columns?: number }) {
  return (
    <NavigationList itemSelector="button" columns={columns}>
      <button type="button">A</button>
      <button type="button">B</button>
      <button type="button">C</button>
      <button type="button">D</button>
    </NavigationList>
  );
}

describe("NavigationList", () => {
  it("moves one item at a time by default", async () => {
    renderThemed(<Grid />);
    screen.getByRole("button", { name: "A" }).focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "B" }));
  });

  it("in a grid, Up and Down move a whole row, and Left and Right move along it", async () => {
    renderThemed(<Grid columns={2} />);
    screen.getByRole("button", { name: "A" }).focus();
    await userEvent.keyboard("{ArrowDown}");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "C" }));
    await userEvent.keyboard("{ArrowRight}");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "D" }));
    await userEvent.keyboard("{ArrowUp}");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "B" }));
    await userEvent.keyboard("{ArrowUp}");
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "B" }));
  });
});
