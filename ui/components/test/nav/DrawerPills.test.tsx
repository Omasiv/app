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

  it("renders as a rail of tabs when asked, with the same toggle state", async () => {
    const onToggle = vi.fn();
    const user = userEvent.setup();
    const { container } = renderThemed(
      <DrawerPills
        variant="rail"
        pills={[{ icon: "fields", label: "Fields", title: "Show fields", open: true, onToggle }]}
      />,
    );
    expect(container.querySelector(".pr-rail-tabs")).not.toBeNull();
    const tab = screen.getByRole("button", { name: "Fields" });
    expect(tab.getAttribute("aria-pressed")).toBe("true");
    await user.click(tab);
    expect(onToggle).toHaveBeenCalledOnce();
  });
});
