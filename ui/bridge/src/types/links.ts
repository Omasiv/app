import type { EntryRef } from "./content";

export type LinkKind = "internal" | "external";
/**
 * ok links are not listed in a LinkReport. "anchor": the entry has no such heading.
 * "unchecked" only appears in EntryLinks: an external link never checked on this device.
 */
export type LinkStatus =
  "ok" | "broken" | "anchor" | "moved" | "unreachable" | "unknown" | "unchecked";

/** One link in an entry's body and what is known about it. */
export interface Link {
  /** The entry the link is in. */
  ref: EntryRef;
  /** That entry's title. */
  title: string;
  /** 1-based line in the file. */
  line: number;
  /** 1-based line in the body (what a fix points at). */
  bodyLine: number;
  /** Byte offset of the URL within that line. */
  col: number;
  /** Link text, cut at 80 characters; empty for autolinks. */
  text: string;
  /** As written. */
  url: string;
  kind: LinkKind;
  status: LinkStatus;
  /** "Entry not found", "Heading #setup not found", "404", … */
  detail: string;
  /** moved: the new address. */
  to?: string;
  /** anchor links: the entry that lacks the heading. */
  target?: EntryRef;
  ignored?: boolean;
  /** The cached result is over a week old. */
  stale?: boolean;
}

export interface LinkReport {
  /** Links whose status is not ok, at most 500 per status. */
  links: Link[];
  /** Links indexed. */
  total: number;
  /** Collections with no page address, by name: their links are not checked. */
  unchecked: string[];
  /** External links nobody has checked yet. */
  uncheckedExternal: number;
  /** RFC 3339. */
  checkedAt: string;
  /** RFC 3339: when an external result was last saved; absent if never. */
  externalAt?: string;
  rev: string;
  /** A status hit its 500-row limit. */
  truncated: boolean;
}

export interface ExternalCheckStatus {
  running: boolean;
  done: number;
  total: number;
  cancelled: boolean;
}

/** Replaces one link in an entry's body. Give `new`, or `to` to point at an entry. */
export interface LinkFix {
  ref: EntryRef;
  bodyLine: number;
  col: number;
  /** What the link says now. */
  old: string;
  new?: string;
  /** Its first address is written; a #fragment on `old` is kept. */
  to?: EntryRef;
}

/** The links in and to one entry (as of the last synced revision). */
export interface EntryLinks {
  /** Every link in the entry's body, in file order. Internal links to an entry carry target. */
  outgoing: Link[];
  /** Links in other entries that reach this one; ref and title name the entry the link is in. */
  incoming: Link[];
}
