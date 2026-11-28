import { describe, expect, it, vi } from "vitest";
import { createRef } from "react";
import { fireEvent, screen } from "@testing-library/react";
import { FilePicker } from "../../src";
import { renderThemed } from "../support/render";

describe("FilePicker", () => {
  it("hands over the chosen files and resets, so the same file can be chosen again", () => {
    const onFiles = vi.fn();
    const ref = createRef<HTMLInputElement>();
    renderThemed(<FilePicker label="Choose media" onFiles={onFiles} multiple inputRef={ref} />);
    const input = screen.getByLabelText("Choose media", { selector: "input" }) as HTMLInputElement;
    expect(ref.current).toBe(input);
    expect(input.hidden).toBe(true);
    const a = new File(["a"], "a.txt");
    fireEvent.change(input, { target: { files: [a] } });
    expect(onFiles).toHaveBeenCalledWith([a]);
    expect(input.value).toBe("");
  });

  it("stays quiet when nothing was chosen", () => {
    const onFiles = vi.fn();
    renderThemed(<FilePicker label="Choose media" onFiles={onFiles} />);
    const input = screen.getByLabelText("Choose media", { selector: "input" });
    fireEvent.change(input, { target: { files: [] } });
    expect(onFiles).not.toHaveBeenCalled();
  });
});
