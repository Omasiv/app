import { afterEach, describe, expect, it } from "vitest";
import type { ReactElement } from "react";
import { render, screen } from "@testing-library/react";
import { BEATS, type BeatId } from "../../../src/onboarding/scenes/beats";
import { BEAT_VIEWBOX } from "../../../src/onboarding/scenes/BeatSvg";
import { RepositoryBeat } from "../../../src/onboarding/scenes/beats/RepositoryBeat";
import { SetupBeat } from "../../../src/onboarding/scenes/beats/SetupBeat";
import { SignInBeat } from "../../../src/onboarding/scenes/beats/SignInBeat";

afterEach(() => {
  delete (window as Partial<Window> & { matchMedia?: unknown }).matchMedia;
});

const CASES: {
  id: BeatId;
  Beat: (props: { still?: boolean }) => ReactElement;
  texts: string[];
}[] = [
  { id: "signin", Beat: SignInBeat, texts: ["system keychain"] },
  { id: "repository", Beat: RepositoryBeat, texts: ["my-blog", "notes", "docs-site", "main"] },
  { id: "setup", Beat: SetupBeat, texts: ["Hugo found"] },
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

describe("moving layers", () => {
  it("leaves the key out of the still signin frame and draws it while animating", () => {
    const { unmount } = render(<SignInBeat still />);
    expect(document.querySelector('[data-layer="key"]')).toBeNull();
    unmount();
    render(<SignInBeat still={false} />);
    expect(document.querySelector('[data-layer="key"]')).not.toBeNull();
  });

  it("leaves the scan line out of the still setup frame and draws it while animating", () => {
    const { unmount } = render(<SetupBeat still />);
    expect(document.querySelector('[data-layer="scan"]')).toBeNull();
    unmount();
    render(<SetupBeat still={false} />);
    expect(document.querySelector('[data-layer="scan"]')).not.toBeNull();
  });
});
