import type { StateName } from "@pressroom/theme";

/** One row in the palette. */
export interface PaletteItem {
  id: string;
  title: string;
  subtitle?: string;
  badge?: { state: StateName | "neutral"; label: string };
  /** Shortcut (tinykeys syntax), shown as a hint. */
  keys?: string;
  run(): void;
  /** A toggle that is on now (e.g. Bold for bold text): shown with a check. */
  on?: boolean;
  /** Informational status displayed outside selectable results. */
  status?: boolean;
}

/** A result group a context adds, e.g. the current site's entries. */
export interface PaletteSource {
  id: string;
  title: string;
  /** "@": shown alone when the query starts with @ (sites). */
  prefix?: "@" | ">" | "#";
  /** Fixed items (matched here), or a search the source does itself. */
  items: PaletteItem[] | ((query: string) => Promise<PaletteItem[]>);
  /** Rows shown at most; default 5. */
  limit?: number;
  /** Preserve the ordering and matches returned by an async source. */
  ranked?: boolean;
  /** Shown before anything is typed. */
  emptyQuery?: boolean;
  /**
   * A CSS selector: when focus was inside a matching element as the palette opened (e.g. the
   * text editor), this group leads, and shows before anything is typed.
   */
  focus?: string;
  /** Set by the palette for a `focus` source that applies now: the group goes first. */
  priority?: boolean;
}

export type Prefix = "@" | ">" | "#" | null;

export interface Ranked {
  item: PaletteItem;
  /** Matched character ranges in the title, [start, end). */
  highlight: [number, number][];
  /** How well it matched, 0 (barely) to 1 (exactly); orders the groups. */
  score?: number;
  /** The subtitle as shown (one line, around the match) and its matched ranges. */
  sub?: { text: string; highlight: [number, number][] };
}
