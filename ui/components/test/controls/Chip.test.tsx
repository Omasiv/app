import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Chip } from "../../src";
import { renderThemed } from "../support/render";

describe("Chip", () => {
  it("is a toggle named by its label, with a count shown outside the name", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Chip pressed count={3} onPress={onPress}>
        Missing
      </Chip>,
    );
    const b = screen.getByRole("button", { name: "Missing", pressed: true });
    expect(b.textContent).toContain("3");
    await userEvent.click(b);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
  it("can open something instead of toggling, and be disabled", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Chip expanded={false} disabled onPress={onPress}>
        + State
      </Chip>,
    );
    const b = screen.getByRole("button", { name: "+ State", expanded: false });
    expect(b.getAttribute("aria-pressed")).toBeNull();
    await userEvent.click(b);
    expect(onPress).not.toHaveBeenCalled();
  });
});
