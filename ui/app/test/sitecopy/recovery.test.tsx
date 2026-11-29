import { act, renderHook, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { SiteCopyPlan } from "@pressroom/bridge";
import { useSiteCopy } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const source = {
  siteId: "site1",
  entry: { collection: "posts", path: "content/posts/hello.md" },
  base: "rev1",
};
const destination = { siteId: "site2", collection: "posts" };
const setup = () => {
  const seed = sampleSeed();
  seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
  seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
  return createFakeBridge(seed);
};

describe("site copy operation identity", () => {
  it("ignores a late preparation result after destination changes", async () => {
    const bridge = setup();
    let release!: (plan: SiteCopyPlan) => void;
    const first = new Promise<SiteCopyPlan>((resolve) => {
      release = resolve;
    });
    const prepare = bridge.prepareSiteCopy.bind(bridge);
    vi.spyOn(bridge, "prepareSiteCopy")
      .mockImplementationOnce(() => first)
      .mockImplementation(prepare);
    const { result } = renderHook(() => useSiteCopy(bridge));
    await act(async () => {
      void result.current.prepare(source, { siteId: "site2", collection: "posts" });
      await result.current.prepare(source, destination);
    });
    const current = result.current.plan;
    expect(current).toBeTruthy();
    release({ ...current!, sourceRev: "late-result" });
    await waitFor(() => expect(result.current.plan?.sourceRev).not.toBe("late-result"));
  });

  it("reuses the persisted UUID after remount when the reviewed payload is identical", async () => {
    const bridge = setup();
    const values = new Map<string, string>();
    const preferences = {
      get: (key: string) => values.get(key) ?? null,
      set: (key: string, value: string) => {
        values.set(key, value);
      },
    };
    bridge.fail("createSiteCopy", new Error("response lost"));
    const first = renderHook(() => useSiteCopy(bridge, preferences));
    await act(async () => {
      await first.result.current.prepare(source, destination);
    });
    await act(async () => {
      await first.result.current.create();
    });
    const original = JSON.parse(values.get("site-copy-pending-v1") ?? "null") as {
      operationId: string;
    };
    expect(original.operationId).toMatch(/^[0-9a-f-]{36}$/i);
    first.unmount();

    const second = renderHook(() => useSiteCopy(bridge, preferences));
    await act(async () => {
      await second.result.current.prepare(source, destination);
    });
    await act(async () => {
      await second.result.current.create();
    });
    const creates = bridge.calls.filter((call) => call.method === "createSiteCopy");
    expect(creates).toHaveLength(2);
    expect((creates[0].args[0] as { operationId: string }).operationId).toBe(original.operationId);
    expect((creates[1].args[0] as { operationId: string }).operationId).toBe(original.operationId);
    second.unmount();
  });

  it("discloses changed payload before a new UUID and preserves the prior recovery identity", async () => {
    const bridge = setup();
    const values = new Map<string, string>();
    const preferences = {
      get: (key: string) => values.get(key) ?? null,
      set: (key: string, value: string) => {
        values.set(key, value);
      },
    };
    bridge.fail("createSiteCopy", new Error("transfer interrupted"));
    const { result } = renderHook(() => useSiteCopy(bridge, preferences));
    await act(async () => {
      await result.current.prepare(source, destination);
    });
    await act(async () => {
      await result.current.create();
    });
    const prior = JSON.parse(values.get("site-copy-pending-v1") ?? "null") as {
      operationId: string;
    };
    const changed = { ...result.current.choices!, slug: "different-copy" };
    await act(async () => {
      await result.current.update(changed);
    });
    expect(result.current.newOperationNotice).toBe(true);
    await act(async () => {
      await result.current.create();
    });
    expect(bridge.calls.filter((call) => call.method === "createSiteCopy")).toHaveLength(1);
    act(() => result.current.confirmNewOperation());
    expect(result.current.newOperationNotice).toBe(false);
    await act(async () => {
      await result.current.create();
    });
    const creates = bridge.calls.filter((call) => call.method === "createSiteCopy");
    expect(creates).toHaveLength(2);
    expect((creates[0].args[0] as { operationId: string }).operationId).toBe(prior.operationId);
    expect((creates[1].args[0] as { operationId: string }).operationId).not.toBe(prior.operationId);
    expect(JSON.parse(values.get("site-copy-history-v1") ?? "[]")).toEqual([
      expect.objectContaining({ operationId: prior.operationId }),
    ]);
  });

  it("recovers a successful create whose response was lost", async () => {
    const bridge = setup();
    const preferences = { get: () => null, set: vi.fn() };
    const original = bridge.createSiteCopy.bind(bridge);
    vi.spyOn(bridge, "createSiteCopy").mockImplementationOnce(async (request) => {
      await original(request);
      throw new Error("response lost after commit");
    });
    const { result } = renderHook(() => useSiteCopy(bridge, preferences));
    await act(async () => {
      await result.current.prepare(source, destination);
    });
    let outcome;
    await act(async () => {
      outcome = await result.current.create();
    });
    expect(outcome).toMatchObject({ state: "draft", draft: expect.anything() });
    expect(bridge.calls.filter((call) => call.method === "createSiteCopy")).toHaveLength(1);
  });

  it("allows only one create when the action is clicked twice quickly", async () => {
    const bridge = setup();
    const { result } = renderHook(() => useSiteCopy(bridge));
    await act(async () => {
      await result.current.prepare(source, destination);
    });
    await act(async () => {
      await Promise.all([result.current.create(), result.current.create()]);
    });
    expect(bridge.calls.filter((call) => call.method === "createSiteCopy")).toHaveLength(1);
  });
});
