import { describe, expect, it } from "vitest";
import { screenForTarget } from "../../src/notifications";

describe("screenForTarget", () => {
  it("opens the screen a notification names", () => {
    expect(screenForTarget("/settings/about")).toMatchObject({ kind: "settings", tab: "about" });
  });

  it("opens a site's screen", () => {
    expect(screenForTarget("/sites/one/overview")).toMatchObject({
      kind: "overview",
      siteId: "one",
    });
  });

  it("ignores a target that is not an address", () => {
    expect(screenForTarget("")).toBeNull();
    expect(screenForTarget("outbox")).toBeNull();
  });

  it("ignores an address the app does not know", () => {
    expect(screenForTarget("/nowhere/at/all")).toBeNull();
  });
});
