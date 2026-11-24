import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IconButton, RowButton, RowHeader } from "../../src";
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

describe("RowButton columns", () => {
  it("lays its children out in the given grid columns", () => {
    renderThemed(
      <RowButton aria-label="Open Hello" columns="30px minmax(0, 1fr) 54px">
        <span>H</span>
        <b>Hello</b>
        <span>3</span>
      </RowButton>,
    );
    const b = screen.getByRole("button", { name: "Open Hello" });
    const s = getComputedStyle(b);
    expect(s.display).toBe("grid");
    expect(s.gridTemplateColumns).toBe("30px minmax(0, 1fr) 54px");
  });
  it("uses its narrow columns at the md breakpoint", () => {
    const real = window.matchMedia;
    window.matchMedia = ((q: string) => ({
      matches: q.includes("900"),
      media: q,
      onchange: null,
      addListener() {},
      removeListener() {},
      addEventListener() {},
      removeEventListener() {},
      dispatchEvent: () => false,
    })) as typeof window.matchMedia;
    try {
      renderThemed(
        <RowButton
          aria-label="Open Hello"
          columns="30px 1fr 54px 150px"
          narrowColumns="30px 1fr 40px"
        >
          <span>H</span>
        </RowButton>,
      );
      const b = screen.getByRole("button", { name: "Open Hello" });
      expect(getComputedStyle(b).gridTemplateColumns).toBe("30px 1fr 40px");
    } finally {
      window.matchMedia = real;
    }
  });
});

describe("RowButton flush", () => {
  it("has no padding of its own, for use inside a card that pads", () => {
    renderThemed(
      <RowButton flush aria-label="Open Hello">
        <b>Hello</b>
      </RowButton>,
    );
    const s = getComputedStyle(screen.getByRole("button", { name: "Open Hello" }));
    expect(parseFloat(s.paddingLeft)).toBe(0);
    expect(parseFloat(s.paddingTop)).toBe(0);
  });
});

describe("RowHeader", () => {
  it("labels the columns of the rows below it on the same grid", () => {
    renderThemed(
      <RowHeader columns="30px 1fr 54px" narrowColumns="30px 1fr">
        <span />
        <span>Site</span>
        <span>Drafts</span>
      </RowHeader>,
    );
    const h = screen.getByText("Site").parentElement!;
    expect(getComputedStyle(h).gridTemplateColumns).toBe("30px 1fr 54px");
  });
});

describe("RowButton", () => {
  it("is a full-width button holding any content, and can be selected", async () => {
    const onPress = vi.fn();
    renderThemed(
      <RowButton onPress={onPress} selected aria-label="Open Hello" data-site="s1">
        <b>Hello</b> <span>content/posts/hello.md</span>
      </RowButton>,
    );
    const b = screen.getByRole("button", { name: "Open Hello" });
    expect(b.getAttribute("aria-current")).toBe("true");
    expect(b.getAttribute("data-site")).toBe("s1");
    await userEvent.click(b);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
});
