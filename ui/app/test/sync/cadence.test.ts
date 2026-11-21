import { describe, expect, it } from "vitest";
import {
  CADENCES,
  MIN_GAP_MS,
  SYNC_CADENCE_KEY,
  parseCadence,
  readCadence,
  writeCadence,
} from "../../src/sync/cadence";

describe("sync cadence", () => {
  it("has a few presets, balanced in the middle, and manual does nothing on its own", () => {
    expect(Object.keys(CADENCES)).toEqual(["frequent", "balanced", "relaxed", "manual"]);
    const { frequent, balanced, relaxed, manual } = CADENCES;
    expect(frequent.quietMs).toBeLessThan(balanced.quietMs);
    expect(balanced.quietMs).toBeLessThan(relaxed.quietMs);
    expect(frequent.everyMs).toBeLessThan(balanced.everyMs);
    expect(balanced.everyMs).toBeLessThan(relaxed.everyMs);
    expect(balanced).toMatchObject({ quietMs: 30_000, everyMs: 300_000, auto: true });
    expect(manual.auto).toBe(false);
    for (const c of Object.values(CADENCES)) expect(c.label && c.description).toBeTruthy();
    // No automatic trigger may fire more often than the minimum gap.
    for (const c of [frequent, balanced, relaxed])
      expect(c.everyMs).toBeGreaterThanOrEqual(MIN_GAP_MS);
  });
  it("parses what was saved and falls back to balanced", () => {
    expect(parseCadence("relaxed")).toBe("relaxed");
    expect(parseCadence("manual")).toBe("manual");
    for (const bad of [null, undefined, "", "fast", "BALANCED"])
      expect(parseCadence(bad)).toBe("balanced");
  });
  it("reads and writes through the shell's store, and survives one that throws", () => {
    const data = new Map<string, string>();
    const store = {
      get: (k: string) => data.get(k) ?? null,
      set: (k: string, v: string) => void data.set(k, v),
    };
    expect(readCadence(store)).toBe("balanced");
    writeCadence(store, "frequent");
    expect(data.get(SYNC_CADENCE_KEY)).toBe("frequent");
    expect(readCadence(store)).toBe("frequent");
    const broken = {
      get: () => {
        throw new Error("blocked");
      },
      set: () => {
        throw new Error("blocked");
      },
    };
    expect(readCadence(broken)).toBe("balanced");
    expect(() => writeCadence(broken, "manual")).not.toThrow();
    expect(readCadence(undefined)).toBe("balanced");
  });
});
