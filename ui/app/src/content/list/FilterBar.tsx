import { useMemo, useState } from "react";
import type { Collection, EntrySummary } from "@pressroom/bridge";
import { fieldValues, type EntryState, type Filters } from "./query";
import { CROSS_FILTERS, type CrossFilter } from "./CrossCell";

const STATES: Array<{ state: EntryState; label: string }> = [
  { state: "published", label: "Published" },
  { state: "draft", label: "Draft" },
  { state: "new", label: "New" },
];
const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** The fields a list can be filtered by: scalars and lists of scalars. */
export function filterableFields(c: Collection) {
  return c.fields.filter(
    (f) =>
      ["string", "select", "boolean", "number", "date", "list"].includes(f.type) &&
      !(f.type === "list" && ["object", "markdown", "raw"].includes(f.of ?? "")),
  );
}

export interface FilterBarProps {
  collection: Collection;
  rows: EntrySummary[];
  filters: Filters;
  onFilters(f: Filters): void;
  /** The cross-post filter; absent when the site cross-posts nowhere. */
  cross?: { value: CrossFilter; onChange(v: CrossFilter): void };
}

type Open = "text" | "state" | "date" | "field" | "cross" | null;

/** Active filters as chips, and dashed "+" pills that open the control for one more. */
export function FilterBar({ collection, rows, filters, onFilters, cross }: FilterBarProps) {
  const fields = useMemo(() => filterableFields(collection), [collection]);
  const [open, setOpen] = useState<Open>(null);
  const [field, setField] = useState("");
  const [value, setValue] = useState("");
  const values = useMemo(() => (field ? fieldValues(rows, field) : []), [rows, field]);
  const label = (name: string) => fields.find((f) => f.name === name)?.label || name;
  const set = (patch: Partial<Filters>) => onFilters({ ...filters, ...patch });
  const day = (key: "from" | "to") => (v: string) =>
    v === "" ? set({ [key]: undefined }) : DAY.test(v) ? set({ [key]: v }) : undefined;
  const toggle = (o: Exclude<Open, null>) => setOpen(open === o ? null : o);
  const chip = (key: string, text: string, onRemove: () => void) => (
    <span key={key} className="pr-fp pr-fp-set">
      {text}
      <button type="button" aria-label={`Remove filter ${text}`} onClick={onRemove}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M6 6l12 12M18 6L6 18" />
        </svg>
      </button>
    </span>
  );
  const stateNames = STATES.filter((x) => filters.states.includes(x.state)).map((x) => x.label);
  const dateText =
    filters.from && filters.to
      ? `${filters.from} to ${filters.to}`
      : filters.from
        ? `from ${filters.from}`
        : filters.to
          ? `until ${filters.to}`
          : "";

  return (
    <div className="pr-filterbar" aria-label="Filters">
      {cross?.value &&
        chip(
          "cross",
          `Cross-post is ${CROSS_FILTERS.find((f) => f.id === cross.value)?.label ?? ""}`,
          () => cross.onChange(""),
        )}
      {filters.text && chip("text", `Text: ${filters.text}`, () => set({ text: "" }))}
      {stateNames.length > 0 &&
        chip("state", `State is ${stateNames.join(" or ")}`, () => set({ states: [] }))}
      {filters.fields.map((f) =>
        chip(`${f.name}:${f.value}`, `${label(f.name)}: ${f.value}`, () =>
          set({ fields: filters.fields.filter((x) => x !== f) }),
        ),
      )}
      {dateText && chip("date", `Date ${dateText}`, () => set({ from: undefined, to: undefined }))}
      {!filters.text && (
        <button
          type="button"
          className="pr-fp pr-fp-add"
          aria-expanded={open === "text"}
          onClick={() => toggle("text")}
        >
          + Text
        </button>
      )}
      <button
        type="button"
        className="pr-fp pr-fp-add"
        aria-expanded={open === "state"}
        onClick={() => toggle("state")}
      >
        + State
      </button>
      {!dateText && (
        <button
          type="button"
          className="pr-fp pr-fp-add"
          aria-expanded={open === "date"}
          onClick={() => toggle("date")}
        >
          + Date
        </button>
      )}
      {cross && !cross.value && (
        <button
          type="button"
          className="pr-fp pr-fp-add"
          aria-expanded={open === "cross"}
          onClick={() => toggle("cross")}
        >
          + Cross-post
        </button>
      )}
      {fields.length > 0 && (
        <button
          type="button"
          className="pr-fp pr-fp-add"
          aria-expanded={open === "field"}
          onClick={() => toggle("field")}
        >
          + Field
        </button>
      )}
      {open && (
        <div className="pr-fp-pop">
          {open === "text" && (
            <input
              type="search"
              className="pr-fp pr-fp-text"
              aria-label="Filter entries"
              placeholder="Filter entries"
              autoFocus
              value={filters.text}
              onChange={(e) => set({ text: e.target.value })}
            />
          )}
          {open === "state" && (
            <div className="pr-chips" role="group" aria-label="State">
              {STATES.map(({ state, label }) => {
                const on = filters.states.includes(state);
                return (
                  <button
                    key={state}
                    type="button"
                    className={`pr-fp${on ? " pr-fp-set" : ""}`}
                    aria-pressed={on}
                    onClick={() =>
                      set({
                        states: on
                          ? filters.states.filter((x) => x !== state)
                          : [...filters.states, state],
                      })
                    }
                  >
                    {label}
                  </button>
                );
              })}
            </div>
          )}
          {open === "cross" && cross && (
            <div className="pr-chips" role="group" aria-label="Cross-post">
              {CROSS_FILTERS.filter((f) => f.id).map((f) => (
                <button
                  key={f.id}
                  type="button"
                  className={`pr-fp${cross.value === f.id ? " pr-fp-set" : ""}`}
                  aria-pressed={cross.value === f.id}
                  onClick={() => {
                    cross.onChange(cross.value === f.id ? "" : f.id);
                    setOpen(null);
                  }}
                >
                  {f.label}
                </button>
              ))}
            </div>
          )}
          {open === "date" && (
            <>
              <input
                type="text"
                className="pr-fp pr-fp-date"
                aria-label="From"
                placeholder="From YYYY-MM-DD"
                defaultValue={filters.from ?? ""}
                onChange={(e) => day("from")(e.target.value)}
              />
              <input
                type="text"
                className="pr-fp pr-fp-date"
                aria-label="To"
                placeholder="To YYYY-MM-DD"
                defaultValue={filters.to ?? ""}
                onChange={(e) => day("to")(e.target.value)}
              />
            </>
          )}
          {open === "field" && (
            <>
              <select
                className="pr-fp"
                aria-label="Filter field"
                value={field}
                onChange={(e) => {
                  setField(e.target.value);
                  setValue("");
                }}
              >
                <option value="">Field</option>
                {fields.map((f) => (
                  <option key={f.name} value={f.name}>
                    {f.label || f.name}
                  </option>
                ))}
              </select>
              {field && (
                <>
                  <select
                    className="pr-fp"
                    aria-label="Filter value"
                    value={value}
                    onChange={(e) => setValue(e.target.value)}
                  >
                    <option value="">Value</option>
                    {values.map((v) => (
                      <option key={v} value={v}>
                        {v}
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    className="pr-fp"
                    disabled={!value}
                    onClick={() => {
                      set({
                        fields: [
                          ...filters.fields.filter((x) => !(x.name === field && x.value === value)),
                          { name: field, value },
                        ],
                      });
                      setField("");
                      setValue("");
                      setOpen(null);
                    }}
                  >
                    Add filter
                  </button>
                </>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}
