import { describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import { FlowPath, Track, type Stop } from "../../../src/onboarding/scenes/Track";

const STOPS: Stop[] = [
  [0, { opacity: 0 }],
  [50, { opacity: 1 }],
  [100, { opacity: 0 }],
];

function inSvg(node: React.ReactNode) {
  return render(<svg>{node}</svg>).container.querySelector("svg")!;
}

describe("Track", () => {
  it("renders a plain static group when still", () => {
    const svg = inSvg(
      <Track animate={false} seconds={6} stops={STOPS} className="x">
        <circle r="1" />
      </Track>,
    );
    const g = svg.querySelector("g")!;
    expect(g.getAttribute("class")).toBe("x");
    expect(g.getAttribute("style")).toBeNull();
    expect(g.querySelector("circle")).not.toBeNull();
  });

  it("renders a motion group that starts at the first stop when animating", () => {
    const svg = inSvg(
      <Track animate seconds={6} stops={STOPS} className="x">
        <circle r="1" />
      </Track>,
    );
    const g = svg.querySelector("g")!;
    expect(g.getAttribute("class")).toBe("x");
    expect(g.getAttribute("style")).toContain("opacity: 0");
  });

  it("renders nothing when still and only for animation", () => {
    const svg = inSvg(
      <Track animate={false} seconds={6} stops={STOPS} onlyWhenAnimating>
        <circle r="1" />
      </Track>,
    );
    expect(svg.querySelector("g")).toBeNull();
    expect(svg.querySelector("circle")).toBeNull();
  });

  it("keeps an onlyWhenAnimating layer while animating", () => {
    const svg = inSvg(
      <Track animate seconds={6} stops={STOPS} onlyWhenAnimating>
        <circle r="1" />
      </Track>,
    );
    expect(svg.querySelector("circle")).not.toBeNull();
  });
});

describe("FlowPath", () => {
  it("draws the dashed path in both modes", () => {
    for (const animate of [false, true]) {
      const svg = inSvg(<FlowPath animate={animate} className="f" d="M0 0 H10" />);
      expect(svg.querySelector("path")!.getAttribute("d")).toBe("M0 0 H10");
    }
  });
});
