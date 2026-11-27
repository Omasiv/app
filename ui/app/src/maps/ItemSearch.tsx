import { RowButton, TextField } from "@pressroom/components";
import { useState } from "react";
import { filterCandidates, type MapCandidate } from "./mapOps";
import { MAP_WORDS as W } from "./words";

/** Most results shown at once; the search narrows the rest. */
const SHOWN = 50;

/** A search over candidates; a candidate already on the map is shown but cannot be picked. */
export function ItemSearch({
  items,
  busy,
  onPick,
}: {
  items: MapCandidate[];
  busy: boolean;
  onPick(candidate: MapCandidate): void;
}) {
  const [query, setQuery] = useState("");
  const shown = filterCandidates(items, query).slice(0, SHOWN);
  return (
    <div className="pr-map-search">
      <TextField label={W.searchField} value={query} onChange={setQuery} help={W.searchHelp} />
      {shown.length === 0 ? (
        <p className="pr-map-help">{W.noResults}</p>
      ) : (
        <ul className="pr-map-results">
          {shown.map((c) => (
            <li key={c.key}>
              <RowButton disabled={busy || c.onMap} onPress={() => onPick(c)}>
                <span className="pr-map-result">
                  <strong>{c.title}</strong>
                  <span>{c.onMap ? W.onMap : c.detail}</span>
                </span>
              </RowButton>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
