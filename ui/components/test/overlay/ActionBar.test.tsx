import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ActionBar, Button } from "../../src";
import { css, renderThemed } from "../support/render";

describe("ActionBar", () => {
  it("is a named toolbar showing a lead line and its actions, which press", async () => {
    const onPublish = vi.fn();
    renderThemed(
      <ActionBar label="Selection" lead="2 selected">
        <Button variant="primary" onPress={onPublish}>
          Publish 2
        </Button>
      </ActionBar>,
    );
    const bar = screen.getByRole("toolbar", { name: "Selection" });
    expect(bar.textContent).toContain("2 selected");
    await userEvent.click(screen.getByRole("button", { name: "Publish 2" }));
    expect(onPublish).toHaveBeenCalled();
  });

  it("follows the active theme with the frosted floating bar surface", () => {
    renderThemed(
      <>
        <Button>Outside</Button>
        <ActionBar label="Selection" lead="1 selected">
          <Button>Inside</Button>
        </ActionBar>
      </>,
    );
    const out = css(screen.getByRole("button", { name: "Outside" }), "color");
    const inn = css(screen.getByRole("button", { name: "Inside" }), "color");
    expect(inn).toBe(out);
    expect(screen.getByRole("toolbar", { name: "Selection" }).className).toContain(
      "ctl-action-bar",
    );
  });

  it("can sit at a point in its container (over selected text), with no lead line", () => {
    renderThemed(
      <ActionBar label="Selection" at={{ x: 40, y: 12 }}>
        <Button>Copy as quote</Button>
      </ActionBar>,
    );
    const s = getComputedStyle(screen.getByRole("toolbar", { name: "Selection" }));
    expect(s.position).toBe("absolute");
    expect(s.left).toBe("40px");
    expect(s.top).toBe("12px");
  });
});
