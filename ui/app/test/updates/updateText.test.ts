import { describe, expect, it } from "vitest";
import type { UpdateStatus } from "@omasiv/bridge";
import { isBusy, lastCheckedText, updateSummary } from "../../src/updates";

const base: UpdateStatus = {
  currentVersion: "0.0.2",
  channel: "stable",
  phase: "idle",
  signed: true,
  automatic: true,
};

describe("updateSummary", () => {
  it.each<[UpdateStatus, string]>([
    [{ ...base, phase: "disabled" }, "Updates are off in this development build."],
    [
      { ...base, phase: "disabled", error: "no update repository configured" },
      "Updates are off. no update repository configured",
    ],
    [{ ...base, phase: "idle" }, "omasiv checks for updates when it starts, then every 24 hours."],
    [
      { ...base, phase: "idle", automatic: false },
      "Automatic checks are off. Check for updates to look now.",
    ],
    [{ ...base, phase: "checking" }, "Checking for updates…"],
    [{ ...base, phase: "up-to-date" }, "omasiv 0.0.2 is up to date."],
    [{ ...base, phase: "downloading", availableVersion: "0.0.3" }, "Downloading omasiv 0.0.3…"],
    [{ ...base, phase: "downloading" }, "Downloading omasiv…"],
    [
      { ...base, phase: "ready", availableVersion: "0.0.3" },
      "omasiv 0.0.3 is ready. Restart to finish updating.",
    ],
    [{ ...base, phase: "error", error: "HTTP 500" }, "The last check failed."],
  ])("words %j", (status, text) => {
    expect(updateSummary(status)).toBe(text);
  });
});

describe("lastCheckedText", () => {
  it("is empty before the first check", () => {
    expect(lastCheckedText(base)).toBe("");
  });

  it("is empty for a time it cannot read", () => {
    expect(lastCheckedText({ ...base, lastChecked: "not a time" })).toBe("");
  });

  it("names the time of the last check", () => {
    const text = lastCheckedText({ ...base, lastChecked: "2026-11-30T09:00:00Z" });
    expect(text.startsWith("Last checked ")).toBe(true);
    expect(text.endsWith(".")).toBe(true);
  });
});

describe("isBusy", () => {
  it.each<[UpdateStatus["phase"], boolean]>([
    ["checking", true],
    ["downloading", true],
    ["idle", false],
    ["up-to-date", false],
    ["ready", false],
    ["error", false],
    ["disabled", false],
  ])("%s is busy: %s", (phase, busy) => {
    expect(isBusy({ ...base, phase })).toBe(busy);
  });
});
