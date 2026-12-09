import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Field } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Field", () => {
  it("keeps the label's own inset unless flushLabel takes it off", () => {
    const { unmount } = renderThemed(<Field label="Inset">Value</Field>);
    const inset = screen.getByText("Inset").className;
    unmount();

    renderThemed(
      <Field label="Flush" flushLabel>
        Value
      </Field>,
    );
    // Tamagui styles each variant with its own class, so the flush label renders a different one.
    expect(screen.getByText("Flush").className).not.toBe(inset);
  });

  it("draws a hairline under the row unless divider is off", () => {
    const { unmount } = renderThemed(<Field label="On">Value</Field>);
    expect(css(screen.getByText("On").closest("div")!.parentElement!, "border-bottom-width")).toBe(
      "1px",
    );
    unmount();

    renderThemed(
      <Field label="Off" divider={false}>
        Value
      </Field>,
    );
    expect(css(screen.getByText("Off").closest("div")!.parentElement!, "border-bottom-width")).toBe(
      "0px",
    );
  });

  it("insets an element value the same as text when plain is set", () => {
    renderThemed(
      <Field label="Branch" help="Help line" plain>
        <span>main</span>
      </Field>,
    );
    expect(getComputedStyle(screen.getByText("main").parentElement!).paddingLeft).toBe(
      getComputedStyle(screen.getByText("Help line")).paddingLeft,
    );
  });

  it("insets plain-text content to line up with its help line", () => {
    renderThemed(
      <Field label="Permission" help="Help line">
        Not allowed yet
      </Field>,
    );
    const text = screen.getByText("Not allowed yet");
    const help = screen.getByText("Help line");
    // Both carry the same horizontal inset (2.5), so the two lines share a left edge.
    expect(text.closest("div")).toBeTruthy();
    expect(getComputedStyle(text.parentElement!).paddingLeft).toBe(
      getComputedStyle(help).paddingLeft,
    );
  });
});
