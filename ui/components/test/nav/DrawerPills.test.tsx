import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DrawerPills } from "../../src";
import { renderThemed } from "../support/render";

describe("DrawerPills", () => {
  it("announces toggle state and calls its action", async () => {
    const onToggle = vi.fn();
    const user = userEvent.setup();
    renderThemed(
      <DrawerPills
        pills={[
          { icon: "preview", label: "Preview", title: "Show preview", open: false, onToggle },
        ]}
      />,
    );
    const pill = screen.getByRole("button", { name: "Preview" });
    expect(pill.getAttribute("aria-pressed")).toBe("false");
    await user.click(pill);
    expect(onToggle).toHaveBeenCalledOnce();
  });
});
