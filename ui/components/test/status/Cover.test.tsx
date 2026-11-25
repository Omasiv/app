import { describe, expect, it } from "vitest";
import { fireEvent, render } from "@testing-library/react";
import { Cover } from "../../src";
import { renderThemed } from "../support/render";

describe("Cover", () => {
  it("draws the picture over https", () => {
    const { container } = renderThemed(<Cover src="http://example.com/a.jpg" />);
    expect(container.querySelector("img")?.getAttribute("src")).toBe("https://example.com/a.jpg");
  });

  it("draws nothing without a picture or a fallback", () => {
    const { container } = renderThemed(<Cover src={undefined} />);
    expect(container.querySelector("img")).toBeNull();
    expect(container.textContent).toBe("");
  });

  it("shows the fallback when there is no picture or it breaks", () => {
    const { container, getByText } = renderThemed(
      <Cover src="https://example.com/a.jpg" fallback={<span>fallback</span>} />,
    );
    fireEvent.error(container.querySelector("img")!);
    expect(getByText("fallback")).toBeTruthy();
    expect(container.querySelector("img")).toBeNull();
  });

  it("hides itself when the picture breaks and there is no fallback", () => {
    const { container } = renderThemed(<Cover src="https://example.com/a.jpg" />);
    fireEvent.error(container.querySelector("img")!);
    expect(container.querySelector("img")).toBeNull();
    void render;
  });
});
