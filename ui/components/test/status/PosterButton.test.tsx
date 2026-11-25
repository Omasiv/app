import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { PosterButton } from "../../src";
import { renderThemed } from "../support/render";

describe("PosterButton", () => {
  it("is a named button that presses", () => {
    const onPress = vi.fn();
    renderThemed(
      <PosterButton
        image="http://example.com/p.jpg"
        label="Watch it"
        onPress={onPress}
        badge={<span>▶</span>}
      />,
    );
    const b = screen.getByRole("button", { name: "Watch it" });
    expect(b.getAttribute("style")).toContain("https://example.com/p.jpg");
    fireEvent.click(b);
    expect(onPress).toHaveBeenCalledOnce();
  });
});
