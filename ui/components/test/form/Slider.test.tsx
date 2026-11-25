import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { Slider } from "../../src";
import { renderThemed } from "../support/render";

describe("Slider", () => {
  it("is a named range with the filled share set", () => {
    renderThemed(<Slider label="Position" value={25} onChange={() => {}} valueText="25 of 100" />);
    const s = screen.getByRole("slider", { name: "Position" }) as HTMLInputElement;
    expect(s.value).toBe("25");
    expect(s.getAttribute("aria-valuetext")).toBe("25 of 100");
    expect(s.style.getPropertyValue("--fill")).toBe("25%");
  });

  it("reports the new number", () => {
    const onChange = vi.fn();
    renderThemed(<Slider label="Position" value={0} max={200} onChange={onChange} />);
    fireEvent.change(screen.getByRole("slider"), { target: { value: "50" } });
    expect(onChange).toHaveBeenCalledWith(50);
  });

  it("can be disabled and handles an empty range", () => {
    renderThemed(
      <Slider label="Position" value={0} min={0} max={0} onChange={() => {}} disabled />,
    );
    const s = screen.getByRole("slider") as HTMLInputElement;
    expect(s.disabled).toBe(true);
    expect(s.style.getPropertyValue("--fill")).toBe("0%");
  });
});
