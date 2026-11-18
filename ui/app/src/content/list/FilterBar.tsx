import { useMemo, useState } from "react";
import type { Collection, EntrySummary } from "@pressroom/bridge";
import { fieldValues, type EntryState, type Filters, type SortKey } from "./query";

const STATES: Array<{ state: EntryState; label: string }> = [
  { state: "published", label: "Published" },
  { state: "draft", label: "Draft" },
  { state: "new", label: "New" },
];
const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** The fields a list can be filtered by: scalars and lists of scalars. */
export function filterableFields(c: Collection) {
  return c.fields.filter((f) => ["string", "select", "boolean", "number", "date", "list"].includes(f.type) && !(f.type === "list" && ["object", "markdown", "raw"].includes(f.of ?? "")));
}

export interface FilterBarProps {
  collection: Collection;
  rows: EntrySummary[];
  filters: Filters;
  sort: SortKey;
  onFilters(f: Filters): void;
  onSort(s: SortKey): void;
}

/** Search box, state chips, field and date filters, and the sort. */
export function FilterBar({ collection, rows, filters, sort, onFilters, onSort }: FilterBarProps) {
  const fields = useMemo(() => filterableFields(collection), [collection]);
  const [field, setField] = useState("");
  const [value, setValue] = useState("");
  const values = useMemo(() => (field ? fieldValues(rows, field) : []), [rows, field]);
  const label = (name: string) => fields.find((f) => f.name === name)?.label || name;
  const set = (patch: Partial<Filters>) => onFilters({ ...filters, ...patch });
  const day = (key: "from" | "to") => (v: string) => (v === "" ? set({ [key]: undefined }) : DAY.test(v) ? set({ [key]: v }) : undefined);

  return (
    <div className="pr-filterbar">
      <label className="pr-field">
        <span>Filter entries</span>
        <input type="search" value={filters.text} onChange={(e) => set({ text: e.target.value })} />
      </label>
      <div className="pr-chips" role="group" aria-label="State">
        {STATES.map(({ state, label }) => {
          const on = filters.states.includes(state);
          return (
            <button key={state} type="button" aria-pressed={on} onClick={() => set({ states: on ? filters.states.filter((s) => s !== state) : [...filters.states, state] })}>
              {label}
            </button>
          );
        })}
      </div>
      {filters.fields.map((f) => {
        const text = `${label(f.name)}: ${f.value}`;
        return (
          <span key={`${f.name}:${f.value}`} className="pr-chip">
            {text}
            <button type="button" aria-label={`Remove filter ${text}`} onClick={() => set({ fields: filters.fields.filter((x) => x !== f) })}>×</button>
          </span>
        );
      })}
      {fields.length > 0 && (
        <span className="pr-addfilter">
          <select aria-label="Filter field" value={field} onChange={(e) => { setField(e.target.value); setValue(""); }}>
            <option value="">+ Field</option>
            {fields.map((f) => <option key={f.name} value={f.name}>{f.label || f.name}</option>)}
          </select>
          {field && (
            <>
              <select aria-label="Filter value" value={value} onChange={(e) => setValue(e.target.value)}>
                <option value="">Value</option>
                {values.map((v) => <option key={v} value={v}>{v}</option>)}
              </select>
              <button
                type="button" disabled={!value}
                onClick={() => {
                  set({ fields: [...filters.fields.filter((x) => !(x.name === field && x.value === value)), { name: field, value }] });
                  setField("");
                  setValue("");
                }}
              >
                Add filter
              </button>
            </>
          )}
        </span>
      )}
      <label className="pr-field"><span>From</span><input type="text" placeholder="YYYY-MM-DD" defaultValue={filters.from ?? ""} onChange={(e) => day("from")(e.target.value)} /></label>
      <label className="pr-field"><span>To</span><input type="text" placeholder="YYYY-MM-DD" defaultValue={filters.to ?? ""} onChange={(e) => day("to")(e.target.value)} /></label>
      <label className="pr-field">
        <span>Sort by</span>
        <select value={sort} onChange={(e) => onSort(e.target.value as SortKey)}>
          <option value="date">Date</option>
          <option value="title">Title</option>
          <option value="state">State</option>
        </select>
      </label>
    </div>
  );
}
