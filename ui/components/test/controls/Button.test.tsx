import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { colors } from "@pressroom/theme";
import { Button } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Button", () => {
  it("is a named button that calls onPress", async () => {
    const onPress = vi.fn();
    renderThemed(<Button onPress={onPress}>Save</Button>);
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });
  it("does nothing when disabled", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Button disabled onPress={onPress}>
        Save
      </Button>,
    );
    const b = screen.getByRole("button", { name: "Save" }) as HTMLButtonElement;
    expect(b.disabled).toBe(true);
    await userEvent.click(b);
    expect(onPress).not.toHaveBeenCalled();
  });
  it("uses the accent for primary, per scheme", () => {
    const { unmount } = renderThemed(<Button variant="primary">Go</Button>);
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.light.accent);
    unmount();
    renderThemed(<Button variant="primary">Go</Button>, { scheme: "dark" });
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.dark.accent);
  });
  it("uses red for danger", () => {
    renderThemed(<Button variant="danger">Delete</Button>);
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.light.red);
  });
  it("danger label uses the scheme's danger ink (readable on dark mode's light red)", () => {
    const { unmount } = renderThemed(<Button variant="danger">Delete</Button>);
    expect(css(screen.getByText("Delete"), "color")).toBe(colors.light.dangerInk);
    unmount();
    renderThemed(<Button variant="danger">Delete</Button>, { scheme: "dark" });
    expect(css(screen.getByText("Delete"), "color")).toBe(colors.dark.dangerInk);
  });
});
