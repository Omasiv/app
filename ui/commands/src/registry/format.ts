const MAC: Record<string, string> = {
  $mod: "⌘",
  Meta: "⌘",
  Control: "⌃",
  Shift: "⇧",
  Alt: "⌥",
  Enter: "↩",
  Escape: "⎋",
  Backspace: "⌫",
  ArrowUp: "↑",
  ArrowDown: "↓",
  ArrowLeft: "←",
  ArrowRight: "→",
};
const OTHER: Record<string, string> = { $mod: "Ctrl", Control: "Ctrl", Meta: "Win", Escape: "Esc" };

/** A shortcut as shown to people: "$mod+Shift+k" → ⌘⇧K on macOS, Ctrl+Shift+K elsewhere. */
export function formatKeys(keys: string, platform: "mac" | "other"): string {
  // The last part can itself be "+", e.g. "$mod++".
  const parts = keys.endsWith("++") ? [...keys.slice(0, -2).split("+"), "+"] : keys.split("+");
  const names = platform === "mac" ? MAC : OTHER;
  const shown = parts.map((p) => names[p] ?? (p.length === 1 ? p.toUpperCase() : p));
  return shown.join(platform === "mac" ? "" : "+");
}
