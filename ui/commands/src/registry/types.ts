/** Something the user can do: from a shortcut now, from the command palette next. */
export interface Command {
  /** Stable id; the same id in a newer context replaces the older one. */
  id: string;
  title: string;
  /** tinykeys syntax: "$mod+s", "$mod+Shift+k" ($mod is ⌘ on macOS, Ctrl elsewhere). */
  keys?: string;
  run(): void | Promise<void>;
  /** Palette group, e.g. "Navigation". */
  group?: string;
  /** false: hidden and not run; an older context's command for the same keys runs instead. */
  enabled?: boolean;
  /** Other names the palette finds it by ("new note" for "Create note"). */
  aliases?: string[];
  /** false: a shortcut only; the palette lists it itself (with these keys) in a group of its own. */
  palette?: boolean;
  /** Run the shortcut even while typing in a text field (e.g. save). */
  allowInInputs?: boolean;
  /**
   * false: a fallback. The key event is left alone (not default-prevented), so an open
   * dialog's own Escape (Dismissable checks defaultPrevented) still runs. Default true.
   */
  preventDefault?: boolean;
}

/** A registered set of commands, e.g. one screen's. */
export interface ContextHandle {
  update(commands: Command[]): void;
  remove(): void;
}
