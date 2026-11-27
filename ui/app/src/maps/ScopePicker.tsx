import { Checkbox, Chip, Notice, TextField } from "@pressroom/components";
import type { Bridge, Collection, SiteSummary } from "@pressroom/bridge";
import { useEffect, useState } from "react";
import { toggle, type ScopeDraft } from "./scopeDraft";
import { MAP_WORDS as W } from "./words";

export interface ScopePickerProps {
  bridge: Bridge;
  /** The sites the app has. A scope may name others: those are kept and flagged. */
  sites: SiteSummary[];
  value: ScopeDraft;
  onChange(next: ScopeDraft): void;
}

/** What a map's discovery scans: sites and their collections, Library areas and tags. */
export function ScopePicker({ bridge, sites, value, onChange }: ScopePickerProps) {
  const [schemas, setSchemas] = useState<Record<string, Collection[]>>({});
  const known = new Set(sites.map((s) => s.id));
  const gone = value.siteIds.filter((id) => !known.has(id));

  // The collections of each picked site that the app has, read once.
  useEffect(() => {
    for (const id of value.siteIds) {
      if (!known.has(id) || schemas[id]) continue;
      void bridge.getSchema(id).then(
        (s) => setSchemas((all) => ({ ...all, [id]: s.collections })),
        () => setSchemas((all) => ({ ...all, [id]: [] })),
      );
    }
    // known is rebuilt each render from sites; the effect follows the picked ids and the cache.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, value.siteIds, schemas]);

  return (
    <>
      <div role="group" aria-label={W.sitesLabel} className="pr-map-scope">
        <p className="pr-map-label">{W.sitesLabel}</p>
        <p className="pr-map-help">{sites.length ? W.sitesHelp : W.noSites}</p>
        <div className="pr-map-chips">
          {sites.map((site) => (
            <Chip
              key={site.id}
              pressed={value.siteIds.includes(site.id)}
              onPress={() => onChange({ ...value, siteIds: toggle(value.siteIds, site.id) })}
            >
              {site.name}
            </Chip>
          ))}
          {gone.map((id) => (
            <Chip
              key={id}
              pressed
              tone="warn"
              onPress={() => onChange({ ...value, siteIds: toggle(value.siteIds, id) })}
            >
              {id}
            </Chip>
          ))}
        </div>
        {gone.map((id) => (
          <Notice key={id} kind="warn">
            {W.siteGone(id)}
          </Notice>
        ))}
      </div>
      {value.siteIds.map((id) => {
        const site = sites.find((x) => x.id === id);
        const all = schemas[id];
        if (!site || !all?.length) return null;
        return (
          <div
            role="group"
            key={id}
            aria-label={W.collectionsLabel(site.name)}
            className="pr-map-scope"
          >
            <p className="pr-map-label">{W.collectionsLabel(site.name)}</p>
            <p className="pr-map-help">{W.collectionsHelp}</p>
            <div className="pr-map-chips">
              {all.map((c) => (
                <Chip
                  key={c.name}
                  pressed={(value.collections[id] ?? []).includes(c.name)}
                  onPress={() =>
                    onChange({
                      ...value,
                      collections: {
                        ...value.collections,
                        [id]: toggle(value.collections[id] ?? [], c.name),
                      },
                    })
                  }
                >
                  {c.label || c.name}
                </Chip>
              ))}
            </div>
          </div>
        );
      })}
      <div role="group" aria-label={W.libraryLabel} className="pr-map-scope">
        <p className="pr-map-label">{W.libraryLabel}</p>
        <p className="pr-map-help">{W.libraryHelp}</p>
        <Checkbox
          checked={value.notes}
          onChange={(notes) => onChange({ ...value, notes })}
          label={W.notesArea}
        />
        <Checkbox
          checked={value.saved}
          onChange={(saved) => onChange({ ...value, saved })}
          label={W.savedArea}
        />
      </div>
      <TextField
        label={W.tagsField}
        value={value.tags}
        onChange={(tags) => onChange({ ...value, tags })}
        help={W.tagsHelp}
      />
    </>
  );
}
