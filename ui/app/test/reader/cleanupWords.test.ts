import { describe, expect, it } from "vitest";
import type { CleanupEntry } from "@pressroom/bridge";
import { keepLine } from "../../src/reader/cleanup/words";

const entry = (o: Partial<CleanupEntry>): CleanupEntry => ({
  sourceId: "a",
  title: "Dup Blog",
  url: "",
  action: "remove",
  reason: "",
  newAddress: "",
  keep: "k",
  evidence: [],
  review: false,
  problem: "",
  ...o,
});
const find = () => undefined;

describe("keepLine", () => {
  it("says what is removed only for a remove action", () => {
    expect(keepLine(entry({}), find)).toBe("Keeping another feed; removing Dup Blog.");
    expect(keepLine(entry({ action: "replace_address" }), find)).toBe("Keeping another feed.");
  });
  it("is empty without a keeper", () => {
    expect(keepLine(entry({ keep: "" }), find)).toBe("");
  });
});
