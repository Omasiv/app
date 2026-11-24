import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Fab } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Fab", () => {
  it("is a named button that presses", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Fab label="Reading settings" onPress={onPress}>
        Aa
      </Fab>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Reading settings" }));
    expect(onPress).toHaveBeenCalled();
  });

  it("is filled when pressed, and shows a count on its corner", () => {
    renderThemed(
      <>
        <Fab label="Off">x</Fab>
        <Fab label="Quotes (2)" pressed count={2}>
          x
        </Fab>
      </>,
    );
    const on = screen.getByRole("button", { name: "Quotes (2)" });
    expect(on.getAttribute("aria-pressed")).toBe("true");
    expect(on.textContent).toContain("2");
    expect(css(on, "background-color")).not.toBe(
      css(screen.getByRole("button", { name: "Off" }), "background-color"),
    );
  });

  it("shows no count of zero, and doesn't press when disabled", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Fab label="Quotes" count={0} disabled onPress={onPress}>
        x
      </Fab>,
    );
    const b = screen.getByRole("button", { name: "Quotes" });
    expect(b.textContent).toBe("x");
    await userEvent.click(b);
    expect(onPress).not.toHaveBeenCalled();
  });
});
