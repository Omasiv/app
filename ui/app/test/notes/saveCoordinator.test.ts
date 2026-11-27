import { afterEach, describe, expect, it, vi } from "vitest";
import { createDocumentSaver } from "../../src/notes/saveCoordinator";
import type { LibraryNote } from "@pressroom/bridge";

const note = (body: string, revision: string): LibraryNote => ({
  id: "abc",
  title: "A note",
  tags: [],
  created: "2026-11-27T00:00:00Z",
  updated: "2026-11-27T00:00:00Z",
  revision,
  body,
});

afterEach(() => vi.useRealTimers());

describe("createDocumentSaver", () => {
  it("waits 750ms and saves the latest body", async () => {
    vi.useFakeTimers();
    const save = vi.fn(async (_revision: string, body: string) => note(body, "r2"));
    const saver = createDocumentSaver(save, note("old", "r1"));
    saver.edit("new");
    await vi.advanceTimersByTimeAsync(749);
    expect(save).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    await vi.waitFor(() => expect(save).toHaveBeenCalledWith("r1", "new"));
    expect(saver.snapshot()).toMatchObject({ body: "new", revision: "r2", dirty: false });
    saver.dispose();
  });

  it("serializes a late response without replacing text typed in flight", async () => {
    vi.useFakeTimers();
    let resolve!: (saved: LibraryNote) => void;
    const save = vi.fn(() => new Promise<LibraryNote>((r) => (resolve = r)));
    const saver = createDocumentSaver(save, note("old", "r1"));
    saver.edit("first");
    await vi.advanceTimersByTimeAsync(750);
    saver.edit("second");
    resolve(note("first", "r2"));
    await vi.waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    resolve(note("second", "r3"));
    await vi.waitFor(() =>
      expect(saver.snapshot()).toMatchObject({ body: "second", revision: "r3", dirty: false }),
    );
    saver.dispose();
  });

  it("retains failures and retries on explicit flush", async () => {
    vi.useFakeTimers();
    const save = vi
      .fn()
      .mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce(note("new", "r2"));
    const onChange = vi.fn();
    const saver = createDocumentSaver(save, note("old", "r1"), onChange);
    saver.edit("new");
    await vi.advanceTimersByTimeAsync(750);
    await vi.waitFor(() => expect(saver.snapshot().error).toBe("offline"));
    expect(saver.snapshot()).toMatchObject({ body: "new", dirty: true });
    await saver.flush();
    expect(saver.snapshot()).toMatchObject({ revision: "r2", dirty: false, error: "" });
    saver.dispose();
  });

  it("adopts the extraction revision and rebases typing made while extraction was in flight", async () => {
    const save = vi.fn(async (_revision: string, body: string) => note(body, "r2"));
    const saver = createDocumentSaver(save, note("base", "r1"));
    const baseline = await saver.pause();
    saver.edit("base later");
    const returned = note(`${baseline}\n\n## Extracted notes\n\n- [Extracted](notes/id.md)`, "r3");
    saver.resume(returned, baseline);
    expect(saver.snapshot()).toMatchObject({
      body: `${baseline} later\n\n## Extracted notes\n\n- [Extracted](notes/id.md)`,
      revision: "r3",
      dirty: true,
    });
    saver.dispose();
  });
});
