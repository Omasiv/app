import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IconButton, PillBar, PillBarDivider } from "../../src";
import { renderThemed } from "../support/render";

describe("PillBar", () => {
  it("is a named toolbar of its buttons, with groups apart", async () => {
    const onPress = vi.fn();
    renderThemed(
      <PillBar label="Tools">
        <IconButton label="One" onPress={onPress}>
          <svg />
        </IconButton>
        <PillBarDivider />
        <IconButton label="Two">
          <svg />
        </IconButton>
      </PillBar>,
    );
    const bar = screen.getByRole("toolbar", { name: "Tools" });
    expect(bar.querySelectorAll("button")).toHaveLength(2);
    await userEvent.click(screen.getByRole("button", { name: "One" }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });
});
