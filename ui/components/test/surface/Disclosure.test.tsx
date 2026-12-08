import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { Disclosure } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Disclosure", () => {
  it("starts closed and opens from its summary button", () => {
    renderThemed(
      <Disclosure summary="Fields (2)">
        <span>field list</span>
      </Disclosure>,
    );
    const toggle = screen.getByRole("button", { name: "Fields (2)" });
    const region = document.getElementById(toggle.getAttribute("aria-controls")!)!;
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    expect(css(region, "display")).toBe("none");
    fireEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(css(region, "display")).not.toBe("none");
  });

  it("points aria-controls at the region it shows", () => {
    renderThemed(
      <Disclosure summary="Details" defaultOpen>
        <span>body</span>
      </Disclosure>,
    );
    const toggle = screen.getByRole("button", { name: "Details" });
    const controls = toggle.getAttribute("aria-controls");
    expect(controls).toBeTruthy();
    expect(document.getElementById(controls!)!.textContent).toBe("body");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
  });

  it("reports changes and leaves a controlled open state to its parent", () => {
    const onOpenChange = vi.fn();
    renderThemed(
      <Disclosure summary="Kept" open={false} onOpenChange={onOpenChange}>
        <span>kept text</span>
      </Disclosure>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Kept" }));
    expect(onOpenChange).toHaveBeenCalledWith(true);
    // Controlled: the prop is still false, so it stays closed.
    expect(screen.getByRole("button", { name: "Kept" }).getAttribute("aria-expanded")).toBe(
      "false",
    );
  });

  it("frames the summary and its section in one box, and only when asked", () => {
    const { unmount } = renderThemed(
      <Disclosure summary="Plain" defaultOpen>
        <span>body</span>
      </Disclosure>,
    );
    const plain = screen.getByRole("button", { name: "Plain" });
    expect(css(plain.parentElement!, "border-top-width")).not.toBe("1px");
    unmount();

    renderThemed(
      <Disclosure summary="Boxed" framed defaultOpen>
        <span>body</span>
      </Disclosure>,
    );
    const boxed = screen.getByRole("button", { name: "Boxed" });
    const box = boxed.parentElement!;
    expect(css(box, "border-top-width")).toBe("1px");
    expect(box.contains(document.getElementById(boxed.getAttribute("aria-controls")!))).toBe(true);
    // The summary has no chrome of its own: the box's border is the only one.
    expect(css(boxed, "border-top-width")).not.toBe("1px");
  });

  it("starts open when defaultOpen is set", () => {
    renderThemed(
      <Disclosure summary="Open" defaultOpen>
        <span>body</span>
      </Disclosure>,
    );
    expect(screen.getByRole("button", { name: "Open" }).getAttribute("aria-expanded")).toBe("true");
  });
});
