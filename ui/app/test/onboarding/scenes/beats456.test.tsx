import { afterEach, describe, expect, it } from "vitest";
import type { ReactElement } from "react";
import { render, screen } from "@testing-library/react";
import { BEATS, type BeatId } from "../../../src/onboarding/scenes/beats";
import { BEAT_VIEWBOX } from "../../../src/onboarding/scenes/BeatSvg";
import { AddingBeat } from "../../../src/onboarding/scenes/beats/AddingBeat";
import { FoundBeat } from "../../../src/onboarding/scenes/beats/FoundBeat";
import { LocalBeat } from "../../../src/onboarding/scenes/beats/LocalBeat";

afterEach(() => {
  delete (window as Partial<Window> & { matchMedia?: unknown }).matchMedia;
});

const CASES: {
  id: BeatId;
  Beat: (props: { still?: boolean }) => ReactElement;
  texts: string[];
}[] = [
  { id: "adding", Beat: AddingBeat, texts: ["host", "this computer"] },
  { id: "found", Beat: FoundBeat, texts: ["Blog", "Notes", "Pages", "Start writing"] },
  { id: "local", Beat: LocalBeat, texts: ["your folder"] },
];

describe.each(CASES)("$id beat", ({ id, Beat, texts }) => {
  it("shows the finished picture when still", () => {
    render(<Beat still />);
    const svg = screen.getByRole("img", { name: BEATS[id].caption });
    expect(svg.getAttribute("data-beat")).toBe(id);
    expect(svg.getAttribute("data-still")).toBe("true");
    expect(svg.getAttribute("viewBox")).toBe(BEAT_VIEWBOX[id]);
    const text = svg.textContent ?? "";
    for (const s of texts) expect(text).toContain(s);
  });
});

describe("adding beat", () => {
  it("names the computer the files come down to", () => {
    render(<AddingBeat still />);
    const svg = screen.getByRole("img", { name: BEATS.adding.caption });
    expect(svg.textContent).toContain("this computer");
  });

  it("keeps the check visible in the still frame", () => {
    render(<AddingBeat still />);
    const svg = screen.getByRole("img", { name: BEATS.adding.caption });
    expect(svg.querySelector(".sc-ok")).not.toBeNull();
  });

  it("has no files in flight in the still frame, but does while animating", () => {
    const { unmount } = render(<AddingBeat still />);
    expect(document.querySelector('[data-layer="file"]')).toBeNull();
    unmount();
    render(<AddingBeat still={false} />);
    expect(document.querySelectorAll('[data-layer="file"]').length).toBeGreaterThan(0);
  });
});

describe("found beat", () => {
  it("shows the three collection chips and the start pill", () => {
    render(<FoundBeat still />);
    const svg = screen.getByRole("img", { name: BEATS.found.caption });
    expect(svg.querySelectorAll(".sc-box").length).toBeGreaterThanOrEqual(3);
    expect(svg.textContent).toContain("Start writing");
  });
});

describe("local beat", () => {
  it("reads your folder in place, with no keychain step", () => {
    render(<LocalBeat still />);
    const svg = screen.getByRole("img", { name: BEATS.local.caption });
    expect(svg.textContent).toContain("your folder");
    expect(svg.textContent).not.toContain("keychain");
  });

  it("keeps the check visible in the still frame", () => {
    render(<LocalBeat still />);
    const svg = screen.getByRole("img", { name: BEATS.local.caption });
    expect(svg.querySelector(".sc-ok")).not.toBeNull();
  });

  it("has no scan line in the still frame, but does while animating", () => {
    const { unmount } = render(<LocalBeat still />);
    expect(document.querySelector('[data-layer="scan"]')).toBeNull();
    unmount();
    render(<LocalBeat still={false} />);
    expect(document.querySelector('[data-layer="scan"]')).not.toBeNull();
  });
});
