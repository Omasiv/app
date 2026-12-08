import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IconButton, RowButton, RowHeader } from "../../src";
import { css, renderThemed } from "../support/render";

// Tamagui's atomic padding classes start with "_p".
const paddingClass = (name: string) =>
  screen
    .getByRole("button", { name })
    .className.split(" ")
    .filter((c) => c.startsWith("_p"))
    .join(" ");

describe("IconButton", () => {
  it("is named by its label, shows it on hover, and presses", async () => {
    const onPress = vi.fn();
    renderThemed(
      <IconButton label="Close" onPress={onPress}>
        ✕
      </IconButton>,
    );
    const b = screen.getByRole("button", { name: "Close" });
    await userEvent.hover(b);
    // The button's own text is the glyph, so "Close" appears only in its hover label.
    expect(await screen.findByText("Close")).toBeTruthy();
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

describe("IconButton icon size", () => {
  it("gives an svg with no size of its own a 16px box, and leaves a sized one alone", () => {
    renderThemed(
      <>
        <IconButton label="Unsized">
          <svg viewBox="0 0 16 16" aria-hidden="true" />
        </IconButton>
        <IconButton label="Sized" size="small">
          <svg viewBox="0 0 16 16" width="12" height="12" aria-hidden="true" />
        </IconButton>
      </>,
    );
    const unsized = screen.getByRole("button", { name: "Unsized" }).querySelector("svg")!;
    expect(unsized.getAttribute("width")).toBe("16");
    expect(unsized.getAttribute("height")).toBe("16");
    const sized = screen.getByRole("button", { name: "Sized" }).querySelector("svg")!;
    expect(sized.getAttribute("width")).toBe("12");
  });
});

describe("RowButton state", () => {
  it("marks the row busy, expanded and current", () => {
    renderThemed(
      <RowButton selected busy expanded>
        Row
      </RowButton>,
    );
    const b = screen.getByRole("button", { name: "Row" });
    expect(b.getAttribute("aria-busy")).toBe("true");
    expect(b.getAttribute("aria-expanded")).toBe("true");
    expect(b.getAttribute("aria-current")).toBe("true");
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
      <>
        <RowButton flush aria-label="Open Hello">
          <b>Hello</b>
        </RowButton>
        <RowButton aria-label="Plain">
          <b>Plain</b>
        </RowButton>
      </>,
    );
    // jsdom can't read Tamagui's padding values, so check the padding class changed.
    expect(paddingClass("Open Hello")).not.toBe(paddingClass("Plain"));
  });
});

describe("RowButton modes", () => {
  it("is a checkbox while choosing several", async () => {
    const onPress = vi.fn();
    renderThemed(
      <RowButton checked={false} aria-label="Select Hello" onPress={onPress}>
        <b>Hello</b>
      </RowButton>,
    );
    const c = screen.getByRole("checkbox", { name: "Select Hello" });
    expect(c.getAttribute("aria-checked")).toBe("false");
    expect(c.getAttribute("aria-current")).toBeNull();
    await userEvent.click(c);
    expect(onPress).toHaveBeenCalledTimes(1);
  });
  it("fills with the accent when selected with strong emphasis, and can align to the top", () => {
    renderThemed(
      <>
        <RowButton selected aria-label="Subtle">
          <b>a</b>
        </RowButton>
        <RowButton selected emphasis="strong" align="top" aria-label="Strong">
          <b>b</b>
        </RowButton>
      </>,
    );
    const subtle = getComputedStyle(screen.getByRole("button", { name: "Subtle" }));
    const strong = getComputedStyle(screen.getByRole("button", { name: "Strong" }));
    expect(strong.backgroundColor).not.toBe(subtle.backgroundColor);
    expect(strong.alignItems).toBe("flex-start");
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

describe("IconButton field size", () => {
  it("is 30px square, the height of a text input", () => {
    renderThemed(
      <IconButton label="Icon" size="field">
        ✕
      </IconButton>,
    );
    const b = screen.getByRole("button", { name: "Icon" });
    expect(getComputedStyle(b).width).toBe("30px");
    expect(getComputedStyle(b).height).toBe("30px");
  });
});

describe("IconButton tone", () => {
  it("fills a filled or primary button and leaves a plain one open", () => {
    renderThemed(
      <>
        <IconButton label="Plain" size="pill">
          <svg viewBox="0 0 16 16" aria-hidden="true" />
        </IconButton>
        <IconButton label="Filled" size="pill" tone="filled">
          <svg viewBox="0 0 16 16" aria-hidden="true" />
        </IconButton>
        <IconButton label="Main" size="pill" tone="primary">
          <svg viewBox="0 0 16 16" aria-hidden="true" />
        </IconButton>
      </>,
    );
    const bg = (name: string) => css(screen.getByRole("button", { name }), "background-color");
    expect(bg("Filled")).not.toBe(bg("Plain"));
    expect(bg("Main")).not.toBe(bg("Plain"));
    expect(bg("Main")).not.toBe(bg("Filled"));
  });
});
