import { describe, expect, it } from "vitest";
import { BEATS, WELCOME, beatForStep, type BeatId } from "../../../src/onboarding/scenes/beats";

describe("beatForStep", () => {
  it("maps a flow step to the beat of the same name", () => {
    expect(beatForStep("signin")).toBe("signin");
    expect(beatForStep("repository")).toBe("repository");
    expect(beatForStep("setup")).toBe("setup");
    expect(beatForStep("adding")).toBe("adding");
    expect(beatForStep("found")).toBe("found");
    expect(beatForStep("local")).toBe("local");
  });

  it("gives no beat for welcome or an unknown step", () => {
    expect(beatForStep("welcome")).toBeNull();
    expect(beatForStep("nope")).toBeNull();
  });
});

describe("beat data", () => {
  const ids: BeatId[] = ["signin", "repository", "setup", "adding", "found", "local"];

  it("gives every beat a caption and six seconds", () => {
    for (const id of ids) {
      expect(BEATS[id].id).toBe(id);
      expect(BEATS[id].caption.length).toBeGreaterThan(0);
      expect(BEATS[id].seconds).toBe(6);
    }
  });

  it("gives the welcome scene a caption and ten seconds", () => {
    expect(WELCOME.caption.length).toBeGreaterThan(0);
    expect(WELCOME.seconds).toBe(10);
  });

  it("never names the old product", () => {
    for (const id of ids) {
      expect(BEATS[id].caption).not.toContain("pressroom");
    }
    expect(WELCOME.caption).not.toContain("pressroom");
  });
});
