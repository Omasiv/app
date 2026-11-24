import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IconButton, RowButton } from "../../src";
import { renderThemed } from "../support/render";

describe("IconButton", () => {
  it("is named by its label, shows it on hover, and presses", async () => {
    const onPress = vi.fn();
    renderThemed(
      <IconButton label="Close" onPress={onPress}>
        ✕
      </IconButton>,
    );
    const b = screen.getByRole("button", { name: "Close" });
    expect(b.getAttribute("title")).toBe("Close");
    await userEvent.click(b);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
  it("does nothing when disabled and carries pressed state", async () => {
    const onPress = vi.fn();
    renderThemed(
      <IconButton label="Focus mode" pressed disabled onPress={onPress}>
        ◎
      </IconButton>,
    );
    const b = screen.getByRole("button", { name: "Focus mode", pressed: true });
    await userEvent.click(b);
    expect(onPress).not.toHaveBeenCalled();
  });
});

describe("RowButton", () => {
  it("is a full-width button holding any content, and can be selected", async () => {
    const onPress = vi.fn();
    renderThemed(
      <RowButton onPress={onPress} selected aria-label="Open Hello">
        <b>Hello</b> <span>content/posts/hello.md</span>
      </RowButton>,
    );
    const b = screen.getByRole("button", { name: "Open Hello" });
    expect(b.getAttribute("aria-current")).toBe("true");
    await userEvent.click(b);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
});
