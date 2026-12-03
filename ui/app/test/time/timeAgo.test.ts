import { describe, expect, it } from "vitest";
import { timeAgo } from "../../src/time";

describe("timeAgo", () => {
  it("says how long ago a time was, in the largest whole unit", () => {
    const now = Date.parse("2026-11-16T10:00:00Z");
    expect(timeAgo("2026-11-16T09:59:40Z", now)).toBe("just now");
    expect(timeAgo("2026-11-16T09:59:00Z", now)).toBe("1 minute ago");
    expect(timeAgo("2026-11-16T08:00:00Z", now)).toBe("2 hours ago");
    expect(timeAgo("2026-11-10T10:00:00Z", now)).toBe("6 days ago");
  });

  it("is empty for a time that cannot be read", () => {
    expect(timeAgo("not a date", Date.now())).toBe("");
  });
});
