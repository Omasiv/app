import type { Bridge, MapGraph, MapScope } from "@pressroom/bridge";
import { entryKeyOf, type MapCandidate } from "./mapOps";
import { MAP_WORDS as W } from "./words";

/**
 * What the author can add from the Library and the map's sites: every note and saved item, and
 * the entries of the sites in the map's scope (its chosen collections, or all of them). A
 * candidate already on the map is marked so the picker can show it as taken.
 */
export async function loadCandidates(
  bridge: Bridge,
  scope: MapScope,
  graph: MapGraph,
): Promise<MapCandidate[]> {
  const onMap = new Set(graph.nodes.map((n) => n.key));
  const [notes, saved] = await Promise.all([bridge.listNotes(), bridge.listSaved()]);
  const out: MapCandidate[] = [];
  const add = (c: Omit<MapCandidate, "onMap">) => out.push({ ...c, onMap: onMap.has(c.key) });

  for (const n of notes.notes) {
    const title = n.title || W.untitledNote;
    add({
      key: `note:${n.id}`,
      type: "note",
      title,
      detail: n.tags.join(", "),
      node: { key: `note:${n.id}`, type: "note", title, note: "", color: "", url: "" },
    });
  }
  for (const s of saved) {
    const title = s.title || s.url;
    add({
      key: `saved:${s.id}`,
      type: "saved",
      title,
      detail: s.site,
      node: { key: `saved:${s.id}`, type: "saved", title, note: "", color: "", url: s.url },
    });
  }
  for (const site of scope.sites) {
    const schema = await bridge.getSchema(site.siteId);
    const wanted = site.collections.length
      ? schema.collections.filter((c) => site.collections.includes(c.name))
      : schema.collections;
    for (const c of wanted) {
      const list = await bridge.listEntries(site.siteId, c.name);
      for (const e of list.entries) {
        const key = entryKeyOf(site.siteId, e.ref.path);
        const title = e.title || e.slug || e.ref.path;
        add({
          key,
          type: "entry",
          title,
          detail: c.label || c.name,
          node: { key, type: "entry", title, note: "", color: "", url: "" },
        });
      }
    }
  }
  return out;
}
