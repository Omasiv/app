import { describe, expect, it } from "vitest";
import { EMPTY_DRAFT, scopeSummary } from "../../src/maps/scopeDraft";

describe("scopeSummary", () => {
  it("says nothing is scanned for an empty scope", () => {
    expect(scopeSummary(EMPTY_DRAFT)).toBe("Scans nothing yet");
  });

  it("lists sites, Library areas and tags", () => {
    expect(
      scopeSummary({ ...EMPTY_DRAFT, siteIds: ["a", "b"], notes: true, tags: "x, y, z," }),
    ).toBe("Scans 2 sites, Notes, 3 tags");
    expect(scopeSummary({ ...EMPTY_DRAFT, siteIds: ["a"], saved: true, tags: "x" })).toBe(
      "Scans 1 site, Saved items, 1 tag",
    );
  });
});
