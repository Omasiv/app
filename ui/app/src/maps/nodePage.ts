import type { Bridge } from "@omasiv/bridge";
import type { Screen } from "../shell/nav";
import { collectionFor, parseEntryKey } from "./planDraft";
import { MAP_WORDS as W } from "./words";

/**
 * The screen a note, a saved item or an entry is on, from its key ("note:…", "saved:…",
 * "entry:<site>:<path>"). Null for any other key: a link has no screen and opens in the browser.
 * Throws with the reason when an entry's key or its collection cannot be found; a failed schema
 * read throws as it is.
 */
export async function pageOfNode(bridge: Bridge, key: string): Promise<Screen | null> {
  const id = key.slice(key.indexOf(":") + 1);
  if (key.startsWith("note:")) return { kind: "library-notes", noteId: id };
  if (key.startsWith("saved:")) return { kind: "library", item: id };
  if (!key.startsWith("entry:")) return null;
  const parts = parseEntryKey(key);
  if (!parts) throw new Error(W.openFailed);
  const schema = await bridge.getSchema(parts.siteId);
  const c = collectionFor(parts.path, schema.collections);
  if (!c) throw new Error(W.openNoCollection);
  return { kind: "entry", siteId: parts.siteId, ref: { collection: c.name, path: parts.path } };
}
