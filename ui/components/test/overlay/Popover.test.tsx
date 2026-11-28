import { describe, expect, it } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { colors } from "@pressroom/theme";
import { Button, Popover } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Popover", () => {
  it("opens from its trigger and closes on Escape", async () => {
    const user = userEvent.setup();
    renderThemed(
      <Popover trigger={<Button>More</Button>}>
        <span>Inside</span>
      </Popover>,
    );
    expect(screen.queryByText("Inside")).toBeNull();
    await user.click(screen.getByRole("button", { name: "More" }));
    expect(await screen.findByText("Inside")).toBeTruthy();
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByText("Inside")).toBeNull());
  });
  it("is a named dialog when it has a label, and Escape closes it from inside", async () => {
    const user = userEvent.setup();
    renderThemed(
      <Popover label="Settings" trigger={<Button>More</Button>}>
        <input aria-label="Field" />
      </Popover>,
    );
    await user.click(screen.getByRole("button", { name: "More" }));
    expect(await screen.findByRole("dialog", { name: "Settings" })).toBeTruthy();
    await user.click(screen.getByLabelText("Field"));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("dialog", { name: "Settings" })).toBeNull());
  });
  it("scrolls tall content inside the window", async () => {
    const user = userEvent.setup();
    renderThemed(
      <Popover trigger={<Button>More</Button>}>
        <span>Inside</span>
      </Popover>,
    );
    await user.click(screen.getByRole("button", { name: "More" }));
    await screen.findByText("Inside");
    const s = screen.getByTestId("popover-content");
    expect(css(s, "overflow-y")).toBe("auto");
    expect(css(s, "max-height")).not.toBe("none");
  });
  it("dark variant inverts the surface", async () => {
    const user = userEvent.setup();
    renderThemed(
      <Popover dark trigger={<Button>More</Button>}>
        <span>Inside</span>
      </Popover>,
    );
    await user.click(screen.getByRole("button", { name: "More" }));
    await screen.findByText("Inside");
    const bg = css(screen.getByTestId("popover-content"), "background-color");
    expect(bg).not.toBe(colors.light.panel);
    expect(bg).toBe(colors.dark.panel);
  });
});
