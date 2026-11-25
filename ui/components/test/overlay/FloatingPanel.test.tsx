import { beforeEach, describe, expect, it } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { FloatingPanel } from "../../src";
import { renderThemed } from "../support/render";

const KEY = "test-panel";

function pointer(type: string, el: Element, x: number, y: number) {
  fireEvent(
    el,
    Object.assign(new MouseEvent(type, { bubbles: true, clientX: x, clientY: y }), {
      pointerId: 1,
    }),
  );
}

describe("FloatingPanel", () => {
  beforeEach(() => {
    localStorage.clear();
    document.body.className = "";
    Element.prototype.setPointerCapture = () => {};
    Element.prototype.releasePointerCapture = () => {};
  });

  it("is a named region at its starting place", () => {
    renderThemed(
      <FloatingPanel
        label="Now playing"
        storageKey={KEY}
        width={280}
        initial={{ right: 30, bottom: 50 }}
      >
        content
      </FloatingPanel>,
    );
    const p = screen.getByRole("region", { name: "Now playing" });
    expect(p.style.right).toBe("30px");
    expect(p.style.bottom).toBe("50px");
  });

  it("is dragged by its body, and the place is kept", () => {
    renderThemed(
      <FloatingPanel
        label="Now playing"
        storageKey={KEY}
        width={280}
        initial={{ right: 30, bottom: 50 }}
      >
        <span data-testid="body">content</span>
      </FloatingPanel>,
    );
    const p = screen.getByRole("region");
    const body = screen.getByTestId("body");
    pointer("pointerdown", body, 500, 400);
    expect(document.body.classList.contains("pr-dragging")).toBe(true);
    pointer("pointermove", body, 480, 390);
    pointer("pointerup", body, 480, 390);
    expect(document.body.classList.contains("pr-dragging")).toBe(false);
    expect(p.style.right).toBe("50px");
    expect(p.style.bottom).toBe("60px");
    expect(JSON.parse(localStorage.getItem(KEY)!)).toEqual({ right: 50, bottom: 60 });
  });

  it("is not dragged from a button", () => {
    renderThemed(
      <FloatingPanel
        label="Now playing"
        storageKey={KEY}
        width={280}
        initial={{ right: 30, bottom: 50 }}
      >
        <button>Play</button>
      </FloatingPanel>,
    );
    const b = screen.getByRole("button");
    pointer("pointerdown", b, 500, 400);
    pointer("pointermove", b, 300, 300);
    pointer("pointerup", b, 300, 300);
    expect(screen.getByRole("region").style.right).toBe("30px");
  });
});
