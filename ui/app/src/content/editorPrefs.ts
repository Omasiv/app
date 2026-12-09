// Per-device editor choices (the editor's cog). A convenience only: the editor works without them.
import { useEffect, useState } from "react";
import type { Bridge } from "@omasiv/bridge";
import { EDITOR_PREF_DEFAULTS, type EditorPrefs } from "@omasiv/editor";

const KEY = "omasiv.editor.prefs";
/** The entry editor shows line numbers by default, as it did before the choice existed. */
const DEFAULTS: EditorPrefs = { ...EDITOR_PREF_DEFAULTS, lineNumbers: "always" };
const MODES = ["never", "hover", "focus", "always"];
const FAMILIES = ["sans", "serif", "charter", "palatino", "rounded", "mono"];

/** A built-in face, or a font installed on this computer (stored as "installed:<name>"). */
function isFamily(value: unknown): value is EditorPrefs["family"] {
  if (typeof value !== "string") return false;
  return FAMILIES.includes(value) || (value.startsWith("installed:") && value.length > 10);
}

/** Reads the stored choices, keeping each one only if it is still a valid value. */
export function loadEditorPrefs(): EditorPrefs {
  try {
    const v = JSON.parse(localStorage.getItem(KEY) ?? "null") as Partial<EditorPrefs> | null;
    if (!v || typeof v !== "object") return DEFAULTS;
    return {
      lineNumbers: MODES.includes(v.lineNumbers as string)
        ? (v.lineNumbers as EditorPrefs["lineNumbers"])
        : DEFAULTS.lineNumbers,
      size: [15, 17, 19, 21].includes(v.size as number) ? (v.size as number) : DEFAULTS.size,
      family: isFamily(v.family) ? v.family : DEFAULTS.family,
      wrap: typeof v.wrap === "boolean" ? v.wrap : DEFAULTS.wrap,
      spellcheck: typeof v.spellcheck === "boolean" ? v.spellcheck : DEFAULTS.spellcheck,
      dimOthers: typeof v.dimOthers === "boolean" ? v.dimOthers : DEFAULTS.dimOthers,
      showWords: typeof v.showWords === "boolean" ? v.showWords : DEFAULTS.showWords,
      showReadingTime:
        typeof v.showReadingTime === "boolean" ? v.showReadingTime : DEFAULTS.showReadingTime,
    };
  } catch {
    return DEFAULTS;
  }
}

export function useEditorPrefs(): [EditorPrefs, (next: EditorPrefs) => void] {
  const [prefs, setPrefs] = useState<EditorPrefs>(loadEditorPrefs);
  const choose = (next: EditorPrefs) => {
    setPrefs(next);
    try {
      localStorage.setItem(KEY, JSON.stringify(next));
    } catch {
      // Not remembered.
    }
  };
  return [prefs, choose];
}

/** The fonts installed on this computer, read once when a screen opens. Empty until they arrive,
 * and empty for good when the computer's font list cannot be read. */
export function useInstalledFonts(bridge: Bridge): string[] {
  const [fonts, setFonts] = useState<string[]>([]);
  useEffect(() => {
    let live = true;
    bridge.installedFonts().then(
      (names) => live && setFonts(names),
      () => live && setFonts([]),
    );
    return () => {
      live = false;
    };
  }, [bridge]);
  return fonts;
}
