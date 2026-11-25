import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { Lightbox } from "../../src";
import { renderThemed } from "../support/render";

describe("Lightbox", () => {
  it("shows the picture and its caption, and closes when pressed", () => {
    const onClose = vi.fn();
    renderThemed(
      <Lightbox src="https://x.example/a.png" alt="Comic" caption="Hover text" onClose={onClose} />,
    );
    expect(screen.getByAltText("Comic").getAttribute("src")).toBe("https://x.example/a.png");
    expect(screen.getByText("Hover text")).toBeTruthy();
    fireEvent.click(screen.getByAltText("Comic"));
    expect(onClose).toHaveBeenCalled();
  });

  it("shows nothing without an address", () => {
    renderThemed(<Lightbox src="" onClose={() => {}} />);
    expect(screen.queryByRole("img")).toBeNull();
  });
});
