import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, render } from "@testing-library/react";
import { ExternalCheck } from "../../src/health/ExternalCheck";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("the external check is read when the core announces progress, not on a timer", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("does not poll while a pass runs", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.startExternalCheck("site1");
    const read = vi.spyOn(bridge, "externalCheckStatus");
    render(<ExternalCheck bridge={bridge} siteId="site1" onFinished={() => {}} />);
    await act(async () => {});
    const start = read.mock.calls.length;

    await act(async () => vi.advanceTimersByTimeAsync(10000));
    expect(read.mock.calls.length).toBe(start);
  });

  it("reads again when this site's pass moves, and ignores another site's", async () => {
    const bridge = createFakeBridge(sampleSeed());
    await bridge.startExternalCheck("site1");
    const read = vi.spyOn(bridge, "externalCheckStatus");
    render(<ExternalCheck bridge={bridge} siteId="site1" onFinished={() => {}} />);
    await act(async () => {});
    const start = read.mock.calls.length;

    await act(async () => bridge.emitExternalCheckChanged("site1"));
    expect(read.mock.calls.length).toBe(start + 1);

    await act(async () => bridge.emitExternalCheckChanged("site2"));
    expect(read.mock.calls.length).toBe(start + 1);
  });
});
