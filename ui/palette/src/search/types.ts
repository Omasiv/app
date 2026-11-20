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
}

export type Prefix = "@" | ">" | "#" | null;

export interface Ranked {
  item: PaletteItem;
  /** Matched character ranges in the title, [start, end). */
  highlight: [number, number][];
}
