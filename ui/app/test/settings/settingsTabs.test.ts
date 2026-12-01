import { describe, expect, it } from "vitest";
import { isServiceTab, serviceTabFor } from "../../src/settings/settingsTabs";

describe("service tabs", () => {
  it("maps each cross-post destination to its service tab", () => {
    expect(serviceTabFor("bluesky")).toBe("atproto");
    expect(serviceTabFor("fediverse")).toBe("fediverse");
    expect(serviceTabFor("micropub")).toBe("micropub");
    expect(serviceTabFor("devto")).toBe("devto");
  });

  it("falls back to object storage for a destination it does not know", () => {
    expect(serviceTabFor("unknown")).toBe("storage");
  });

  it("knows the six service tabs and not the old Services tab", () => {
    for (const t of ["storage", "atproto", "fediverse", "micropub", "devto", "deploy-hosts"])
      expect(isServiceTab(t as never)).toBe(true);
    expect(isServiceTab("services" as never)).toBe(false);
    expect(isServiceTab("git")).toBe(false);
  });
});
