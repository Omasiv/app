/** When the line-number gutter shows: never, while the pointer is over the editor, while the editor has focus, or always. */
export type LineNumbers = "never" | "hover" | "focus" | "always";

/** The editor's own choices, set from its cog. A host keeps them per device. */
export interface EditorPrefs {
  lineNumbers: LineNumbers;
  /** The writing text's size in px; its line height stays at 1.7. */
  size: number;
  /** The writing text's typeface. */
  family: FontFamily;
  /** Long lines wrap (on) or scroll sideways (off). */
  wrap: boolean;
  spellcheck: boolean;
  /** In focus mode, dim every paragraph but the current one. */
  dimOthers: boolean;
  /** The status line shows the word count. */
  showWords: boolean;
  /** The status line shows the reading time. */
  showReadingTime: boolean;
}

/** The writing text's typeface: the app's face, a serif, or monospace. */
/** The built-in typefaces: the app's face, a serif, a few system faces, and monospace. */
export type BuiltinFamily = "sans" | "serif" | "charter" | "palatino" | "rounded" | "mono";
/** A font installed on this computer, stored by its family name. */
export type InstalledFamily = `installed:${string}`;
export type FontFamily = BuiltinFamily | InstalledFamily;

export const EDITOR_PREF_DEFAULTS: EditorPrefs = {
  lineNumbers: "never",
  size: 17,
  family: "sans",
  wrap: true,
  spellcheck: true,
  dimOthers: true,
  showWords: true,
  showReadingTime: true,
};

export const LINE_NUMBER_OPTIONS: { value: LineNumbers; label: string }[] = [
  { value: "never", label: "Never" },
  { value: "hover", label: "On hover" },
  { value: "focus", label: "On focus" },
  { value: "always", label: "Always" },
];

export const SIZE_OPTIONS = [15, 17, 19, 21].map((n) => ({ value: String(n), label: String(n) }));

export const FAMILY_OPTIONS: { value: BuiltinFamily; label: string }[] = [
  { value: "sans", label: "Sans" },
  { value: "serif", label: "Serif" },
  { value: "charter", label: "Charter" },
  { value: "palatino", label: "Palatino" },
  { value: "rounded", label: "Rounded" },
  { value: "mono", label: "Mono" },
];

/** The CSS font stack each built-in face stands for. */
export const FAMILY_STACKS: Record<BuiltinFamily, string> = {
  sans: "var(--font-ui, var(--text-md))",
  serif: "Georgia, 'Iowan Old Style', serif",
  charter: "Charter, 'Bitstream Charter', 'Sitka Text', Cambria, serif",
  palatino: "'Palatino Linotype', Palatino, 'Book Antiqua', serif",
  rounded: "ui-rounded, 'SF Pro Rounded', system-ui, sans-serif",
  mono: "var(--font-mono)",
};

/** The value an installed font is stored under. */
export function installedFamily(name: string): InstalledFamily {
  return `installed:${name}`;
}

/** A family name as a quoted CSS font-family name. */
function quoteFamily(name: string): string {
  return `'${name.replace(/\\/g, "\\\\").replace(/'/g, "\\'")}'`;
}

/** The CSS font stack a family value stands for. */
export function familyStack(value: FontFamily): string {
  if (value.startsWith("installed:")) {
    return `${quoteFamily(value.slice("installed:".length))}, system-ui, sans-serif`;
  }
  return FAMILY_STACKS[value as BuiltinFamily] ?? FAMILY_STACKS.sans;
}

export interface FontOption {
  value: FontFamily;
  label: string;
  /** How the option is drawn in the picker: in its own face. */
  style: { fontFamily: string };
}

/** The font picker's choices: the built-in faces, then the installed ones, each in its own face. */
export function fontOptions(installed: readonly string[]): FontOption[] {
  const builtin = FAMILY_OPTIONS.map((o) => ({
    value: o.value,
    label: o.label,
    style: { fontFamily: familyStack(o.value) },
  }));
  const fonts = installed.map((name) => ({
    value: installedFamily(name),
    label: name,
    style: { fontFamily: familyStack(installedFamily(name)) },
  }));
  return [...builtin, ...fonts];
}
