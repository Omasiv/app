/** When the line-number gutter shows: never, while the pointer is over the editor, or always. */
export type LineNumbers = "never" | "hover" | "always";

/** The editor's own choices, set from its cog. A host keeps them per device. */
export interface EditorPrefs {
  lineNumbers: LineNumbers;
  /** The writing text's size in px; its line height stays at 1.7. */
  size: number;
  /** Long lines wrap (on) or scroll sideways (off). */
  wrap: boolean;
  spellcheck: boolean;
  /** In focus mode, dim every paragraph but the current one. */
  dimOthers: boolean;
}

export const EDITOR_PREF_DEFAULTS: EditorPrefs = {
  lineNumbers: "never",
  size: 17,
  wrap: true,
  spellcheck: true,
  dimOthers: true,
};

export const LINE_NUMBER_OPTIONS: { value: LineNumbers; label: string }[] = [
  { value: "never", label: "Never" },
  { value: "hover", label: "On hover" },
  { value: "always", label: "Always" },
];

export const SIZE_OPTIONS = [15, 17, 19, 21].map((n) => ({ value: String(n), label: String(n) }));
