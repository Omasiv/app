/** The keys of a key press that matter for naming a shortcut. */
export interface KeyPress {
  code: string;
  key: string;
  metaKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
}

// Only the keys the shell can register as a global shortcut (see desktop/capture/shortcut.go).
const KEY_NAME = /^(?:Key([A-Z])|Digit([0-9])|(F(?:[1-9]|1[0-9]|20))|(Space))$/;

/**
 * The shell's name for a key press, such as "Cmd+Shift+N", for a global shortcut (ADR 0076). Null
 * when the press is not a complete shortcut: no modifier, a modifier alone, or a key the shell
 * cannot register.
 */
export function acceleratorFromKeys(press: KeyPress): string | null {
  const match = KEY_NAME.exec(press.code);
  if (!match) return null;
  const key = match[1] ?? match[2] ?? match[3] ?? match[4];
  const modifiers = [
    press.metaKey && "Cmd",
    press.ctrlKey && "Ctrl",
    press.altKey && "Alt",
    press.shiftKey && "Shift",
  ].filter((m): m is string => typeof m === "string");
  if (modifiers.length === 0) return null;
  return [...modifiers, key].join("+");
}
