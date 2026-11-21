import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useDeployStatus } from "../../src/content/DeployStatus";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("useDeployStatus offline", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("says it needs a connection, keeps trying, and recovers when the connection is back", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("deployStatus", new Error("api: deploy status: dial tcp: no such host [offline]"), 2);
    const { result } = renderHook(() => useDeployStatus(b, "site1", "rev2", 1000));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(result.current.error).toBe("You're offline. Checking the deploy needs a connection.");
    expect(result.current.settled).toBe(false); // it is not given up on
    await act(async () => {
      await vi.advanceTimersByTimeAsync(3000);
    });
    expect(result.current.error).toBe("");
    expect(result.current.status).toBeTruthy();
  });

  it("gives up on any other error, as before", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("deployStatus", new Error("this needs a site on GitHub for now"), 1);
    const { result } = renderHook(() => useDeployStatus(b, "site1", "rev2", 1000));
    await act(async () => {
      await vi.advanceTimersByTimeAsync(0);
    });
    expect(result.current.error).toMatch(/needs a site on GitHub/);
    expect(result.current.settled).toBe(true);
  });
});
