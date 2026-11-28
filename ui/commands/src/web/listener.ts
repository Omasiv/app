import { tinykeys } from "tinykeys";
import type { Registry } from "../registry";

const FIELD = 'input, textarea, select, [contenteditable]:not([contenteditable="false"])';

function inField(t: EventTarget | null): boolean {
  return t instanceof Element && t.closest(FIELD) !== null;
}

/** One keydown listener for every shortcut in the registry; re-bound when the set of keys changes. */
export function attachKeys(
  target: Window | Document | Element | undefined,
  registry: Registry,
  platform: "mac" | "other",
): () => void {
  // The window by default: keys bubble to it after the document's own handlers (Dismissable
  // dialogs and menus mark an Escape they closed as defaultPrevented), whatever their order.
  const on = target ?? window;
  // $mod resolved here, not by tinykeys (which reads the platform once at import), so hints and matching agree.
  const mod = platform === "mac" ? "Meta" : "Control";
  let unbind = () => {};
  let bound = "";
  const bind = () => {
    const keys = registry.allKeys().sort();
    const sig = keys.join("\n");
    if (sig === bound) return;
    bound = sig;
    unbind();
    const map: Record<string, (e: KeyboardEvent) => void> = {};
    for (const k of keys)
      map[k.replace(/\$mod/g, mod)] = (e) => {
        if (e.defaultPrevented) return; // e.g. CodeMirror's own Mod-[
        const cmd = registry.forKeys(k);
        if (!cmd) return;
        if (inField(e.target) && !cmd.allowInInputs) return;
        if (cmd.preventDefault !== false) e.preventDefault();
        void cmd.run();
      };
    // Our own rule for text fields above, so tinykeys ignores only repeats and IME composition.
    unbind = tinykeys(on, map, { ignore: (e) => e.repeat || e.isComposing });
  };
  bind();
  const unsubscribe = registry.subscribe(bind);
  return () => {
    unsubscribe();
    unbind();
  };
}
