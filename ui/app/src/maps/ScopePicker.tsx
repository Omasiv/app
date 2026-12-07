import { Checkbox, Chip, Notice, TagInput } from "@omasiv/components";
import type { Bridge, Collection, SiteSummary } from "@omasiv/bridge";
import { useEffect, useState } from "react";
import { scopeSummary, tagsOf, toggle, type ScopeDraft } from "./scopeDraft";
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
        <p className="pr-map-help">
          {!sites.length ? W.noSites : value.siteIds.length ? W.sitesHelp : W.sitesNoneHelp}
        </p>
        <div className="pr-map-checks">
          {sites.map((site) => (
            <Checkbox
              key={site.id}
              checked={value.siteIds.includes(site.id)}
              onChange={() => onChange({ ...value, siteIds: toggle(value.siteIds, site.id) })}
              label={site.name}
            />
          ))}
        </div>
        <div className="pr-map-chips">
          {gone.map((id) => (
            <Chip
              key={id}
              check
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
            <div className="pr-map-checks">
              {all.map((c) => (
                <Checkbox
                  key={c.name}
                  checked={(value.collections[id] ?? []).includes(c.name)}
                  onChange={() =>
                    onChange({
                      ...value,
                      collections: {
                        ...value.collections,
                        [id]: toggle(value.collections[id] ?? [], c.name),
                      },
                    })
                  }
                  label={c.label || c.name}
                />
              ))}
            </div>
          </div>
        );
      })}
      <div role="group" aria-label={W.libraryLabel} className="pr-map-scope">
        <p className="pr-map-label">{W.libraryLabel}</p>
        <p className="pr-map-help">{W.libraryHelp}</p>
        <div className="pr-map-checks">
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
      </div>
      <div className="pr-map-scope">
        <TagInput
          label={W.tagsField}
          value={tagsOf(value.tags)}
          onChange={(tags) => onChange({ ...value, tags: tags.join(", ") })}
          help={W.tagsHelp}
          placeholder={W.tagsPlaceholder}
        />
      </div>
      <p className="pr-map-summary" role="status">
        {scopeSummary(value)}
      </p>
    </>
  );
}
