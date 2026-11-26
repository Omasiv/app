import { describe, expect, it } from "vitest";
import {
  linkChapters,
  seekOf,
  secure,
  stampSeconds,
  upgradeImages,
} from "../../src/reader/episode";

describe("episode notes", () => {
  it.each([
    ["12:30 Topic", "[12:30](#seek-750) Topic"],
    ["- 01:02:03 Topic", "- [01:02:03](#seek-3723) Topic"],
    ["**12:30** Topic", "[12:30](#seek-750) Topic"],
    ["(12:30) Topic", "[12:30](#seek-750) Topic"],
    ["Starts at 12:30 today", "Starts at 12:30 today"],
  ])("links chapter %s", (input, expected) => expect(linkChapters(input)).toBe(expected));
  it("accepts only seek anchors and converts hours", () => {
    expect(stampSeconds("1:02:03")).toBe(3723);
    expect(seekOf("#seek-750")).toBe(750);
    for (const value of ["#other", "#seek--1", "https://example.test/#seek-30", "#seek-1.5"])
      expect(seekOf(value)).toBeNull();
  });
  it("upgrades pictures while leaving ordinary links and secure images intact", () => {
    expect(
      upgradeImages("![cover](http://a.test/a.jpg) [site](http://a.test) ![b](https://b.test)"),
    ).toBe("![cover](https://a.test/a.jpg) [site](http://a.test) ![b](https://b.test)");
    expect(secure("HTTP://a.test/cover.jpg")).toBe("https://a.test/cover.jpg");
    expect(secure("https://a.test/cover.jpg")).toBe("https://a.test/cover.jpg");
  });
});
