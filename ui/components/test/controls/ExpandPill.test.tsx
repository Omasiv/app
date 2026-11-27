import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ExpandPill } from "../../src";
import { renderThemed } from "../support/render";

describe("ExpandPill", () => {
  it("shows its summary and keeps the panel content in the page", () => {
    renderThemed(
      <ExpandPill label="Legend" summary={<span>dots</span>}>
        <p>Full legend</p>
      </ExpandPill>,
    );
    const b = screen.getByRole("button", { name: "Legend" });
    expect(b.getAttribute("aria-expanded")).toBe("false");
    expect(b.textContent).toBe("dots");
    expect(screen.getByText("Full legend")).toBeTruthy();
    expect(b.getAttribute("aria-controls")).toBe(screen.getByRole("group").id);
  });

  it("pins open and closed from the button, and reports it", async () => {
    const onPinnedChange = vi.fn();
    renderThemed(
      <ExpandPill label="Legend" summary="s" onPinnedChange={onPinnedChange}>
        x
      </ExpandPill>,
    );
    const b = screen.getByRole("button", { name: "Legend" });
    await userEvent.click(b);
    expect(b.getAttribute("aria-expanded")).toBe("true");
    await userEvent.keyboard("{Enter}");
    expect(b.getAttribute("aria-expanded")).toBe("false");
    expect(onPinnedChange.mock.calls).toEqual([[true], [false]]);
  });

  it("can be controlled", async () => {
    const onPinnedChange = vi.fn();
    renderThemed(
      <ExpandPill label="Legend" summary="s" pinned onPinnedChange={onPinnedChange}>
        x
      </ExpandPill>,
    );
    const b = screen.getByRole("button", { name: "Legend" });
    expect(b.getAttribute("aria-expanded")).toBe("true");
    await userEvent.click(b);
    expect(onPinnedChange).toHaveBeenCalledWith(false);
    expect(b.getAttribute("aria-expanded")).toBe("true");
  });
});
