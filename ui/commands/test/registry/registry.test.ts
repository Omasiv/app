import { describe, expect, it, vi } from "vitest";
import { createRegistry, type Command } from "../../src";

const cmd = (id: string, extra: Partial<Command> = {}): Command => ({
  id,
  title: id,
  run: () => {},
  ...extra,
});

describe("registry", () => {
  it("the newest context wins a shortcut; removing it brings back the older", () => {
    const r = createRegistry();
    r.add([cmd("save", { keys: "$mod+s", title: "screen" })]);
    const dialog = r.add([cmd("save-dialog", { keys: "$mod+s", title: "dialog" })]);
    expect(r.forKeys("$mod+s")?.title).toBe("dialog");
    dialog.remove();
    expect(r.forKeys("$mod+s")?.title).toBe("screen");
  });
  it("a disabled command doesn't block an older one", () => {
    const r = createRegistry();
    r.add([cmd("a", { keys: "$mod+s" })]);
    r.add([cmd("b", { keys: "$mod+s", enabled: false })]);
    expect(r.forKeys("$mod+s")?.id).toBe("a");
  });
  it("lists commands once per id, newest version, without disabled ones, in registration order", () => {
    const r = createRegistry();
    r.add([cmd("back", { title: "old back" }), cmd("fwd")]);
    r.add([cmd("back", { title: "new back" }), cmd("off", { enabled: false }), cmd("save")]);
    expect(r.list().map((c) => c.title)).toEqual(["new back", "fwd", "save"]);
  });
  it("update replaces a context and notifies; remove notifies", () => {
    const r = createRegistry();
    const fn = vi.fn();
    r.subscribe(fn);
    const h = r.add([cmd("a")]);
    h.update([cmd("b", { keys: "$mod+b" })]);
    expect(r.list().map((c) => c.id)).toEqual(["b"]);
    expect(r.allKeys()).toEqual(["$mod+b"]);
    h.remove();
    expect(r.list()).toEqual([]);
    expect(fn).toHaveBeenCalledTimes(3);
  });
});
