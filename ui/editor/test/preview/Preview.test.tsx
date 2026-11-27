import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Preview } from "../../src/preview/Preview";

describe("Preview", () => {
  it("supports a flat full-height writing surface", () => {
    const { container } = render(<Preview source="Body" writingSurface />);
    const preview = container.querySelector(".pe-preview-writing");
    expect(preview).toBeTruthy();
    expect(preview?.textContent?.trim()).toBe("Body");
  });
  it("turns an image title into a caption only when requested", () => {
    const source = '![A comic](https://example.com/comic.png "The hover joke")';
    const { container, rerender } = render(<Preview source={source} />);
    expect(container.querySelector("figure")).toBeNull();
    expect(container.querySelector("figcaption")).toBeNull();
    expect(screen.getByRole<HTMLImageElement>("img", { name: "A comic" }).title).toBe(
      "The hover joke",
    );
    rerender(<Preview source={source} captions />);
    const figure = container.querySelector("figure")!;
    expect(figure.querySelector("img")!.alt).toBe("A comic");
    expect(figure.querySelector("figcaption")!.textContent).toBe("The hover joke");
    rerender(<Preview source="![No title](https://example.com/photo.png)" captions />);
    expect(container.querySelector("figure")).toBeNull();
  });

  it("opens an unlinked image with its source, alt text and title", async () => {
    const onImage = vi.fn();
    const onLink = vi.fn();
    render(
      <Preview
        source={'![A comic](https://example.com/comic.png "The hover joke")'}
        onImage={onImage}
        onLink={onLink}
        captions
      />,
    );
    await userEvent.click(screen.getByRole("img", { name: "A comic" }));
    expect(onImage).toHaveBeenCalledWith(
      "https://example.com/comic.png",
      "A comic",
      "The hover joke",
    );
    expect(onLink).not.toHaveBeenCalled();
  });

  it("follows an image's wrapping link instead of opening the image", async () => {
    const onImage = vi.fn();
    const onLink = vi.fn();
    render(
      <Preview
        source="[![Photo](https://example.com/photo.png)](https://example.com/article)"
        onImage={onImage}
        onLink={onLink}
      />,
    );
    await userEvent.click(screen.getByRole("img", { name: "Photo" }));
    expect(onLink).toHaveBeenCalledWith("https://example.com/article");
    expect(onImage).not.toHaveBeenCalled();
  });

  it("routes page anchors and external links to their respective callbacks", async () => {
    const onAnchor = vi.fn();
    const onLink = vi.fn();
    render(
      <Preview
        source="[Chapter](#seek-90) and [Article](https://example.com/article)"
        onAnchor={onAnchor}
        onLink={onLink}
      />,
    );
    await userEvent.click(screen.getByRole("link", { name: "Chapter" }));
    expect(onAnchor).toHaveBeenCalledWith("#seek-90");
    expect(onLink).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("link", { name: "Article" }));
    expect(onLink).toHaveBeenCalledWith("https://example.com/article");
    expect(onAnchor).toHaveBeenCalledOnce();
  });
});
