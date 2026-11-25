import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Progress } from "../../src";
import { renderThemed } from "../support/render";

describe("Progress", () => {
  it("is a named progress bar", () => {
    renderThemed(<Progress value={0.4} label="Listened" />);
    const p = screen.getByRole("progressbar", { name: "Listened" });
    expect(p.getAttribute("aria-valuenow")).toBe("40");
  });

  it("keeps the value between 0 and 1", () => {
    renderThemed(
      <>
        <Progress value={3} label="over" />
        <Progress value={-1} label="under" />
        <Progress value={Number.NaN} label="nan" />
      </>,
    );
    expect(screen.getByRole("progressbar", { name: "over" }).getAttribute("aria-valuenow")).toBe(
      "100",
    );
    expect(screen.getByRole("progressbar", { name: "under" }).getAttribute("aria-valuenow")).toBe(
      "0",
    );
    expect(screen.getByRole("progressbar", { name: "nan" }).getAttribute("aria-valuenow")).toBe(
      "0",
    );
  });
});
