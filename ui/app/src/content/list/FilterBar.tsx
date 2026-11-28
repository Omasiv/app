import { Button, Chip, CloseIcon, IconButton, Select, TextField } from "@pressroom/components";
import { useEffect, useMemo, useState } from "react";
import type { Collection, EntrySummary } from "@pressroom/bridge";
import { fieldValues, type EntryState, type Filters } from "./query";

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
}

type Open = "text" | "state" | "date" | "field" | null;

/** Active filters as chips, and dashed "+" pills that open the control for one more. */
export function FilterBar({ collection, rows, filters, onFilters }: FilterBarProps) {
  const fields = useMemo(() => filterableFields(collection), [collection]);
  const [open, setOpen] = useState<Open>(null);
  const [field, setField] = useState("");
  const [value, setValue] = useState("");
  const [fromDraft, setFromDraft] = useState(filters.from ?? "");
  const [toDraft, setToDraft] = useState(filters.to ?? "");
  useEffect(() => setFromDraft(filters.from ?? ""), [filters.from]);
  useEffect(() => setToDraft(filters.to ?? ""), [filters.to]);
  const values = useMemo(() => (field ? fieldValues(rows, field) : []), [rows, field]);
  const label = (name: string) => fields.find((f) => f.name === name)?.label || name;
  const set = (patch: Partial<Filters>) => onFilters({ ...filters, ...patch });
  const day = (key: "from" | "to") => (v: string) =>
    v === "" ? set({ [key]: undefined }) : DAY.test(v) ? set({ [key]: v }) : undefined;
  const toggle = (o: Exclude<Open, null>) => setOpen(open === o ? null : o);
  const chip = (key: string, text: string, onRemove: () => void) => (
    <span key={key} className="pr-fp pr-fp-set">
      {text}
      <IconButton label={`Remove filter ${text}`} onPress={onRemove}>
        <CloseIcon />
      </IconButton>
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
        <Chip expanded={open === "text"} onPress={() => toggle("text")}>
          + Text
        </Chip>
      )}
      <Chip expanded={open === "state"} onPress={() => toggle("state")}>
        + State
      </Chip>
      {!dateText && (
        <Chip expanded={open === "date"} onPress={() => toggle("date")}>
          + Date
        </Chip>
      )}
      {fields.length > 0 && (
        <Chip expanded={open === "field"} onPress={() => toggle("field")}>
          + Field
        </Chip>
      )}
      {open && (
        <div className="pr-fp-pop">
          {open === "text" && (
            <div className="pr-fp-text">
              <TextField
                label="Filter entries"
                hideLabel
                type="search"
                placeholder="Filter entries"
                input={{ autoFocus: true }}
                value={filters.text}
                onChange={(v) => set({ text: v })}
              />
            </div>
          )}
          {open === "state" && (
            <div className="pr-chips" role="group" aria-label="State">
              {STATES.map(({ state, label }) => {
                const on = filters.states.includes(state);
                return (
                  <Chip
                    key={state}
                    pressed={on}
                    onPress={() =>
                      set({
                        states: on
                          ? filters.states.filter((x) => x !== state)
                          : [...filters.states, state],
                      })
                    }
                  >
                    {label}
                  </Chip>
                );
              })}
            </div>
          )}
          {open === "date" && (
            <>
              <span className="pr-fp-date-wrap">
                <TextField
                  label="From"
                  hideLabel
                  size="small"
                  placeholder="From YYYY-MM-DD"
                  value={fromDraft}
                  onChange={(v) => {
                    setFromDraft(v);
                    day("from")(v);
                  }}
                />
              </span>
              <span className="pr-fp-date-wrap">
                <TextField
                  label="To"
                  hideLabel
                  size="small"
                  placeholder="To YYYY-MM-DD"
                  value={toDraft}
                  onChange={(v) => {
                    setToDraft(v);
                    day("to")(v);
                  }}
                />
              </span>
            </>
          )}
          {open === "field" && (
            <>
              <Select
                bare
                size="small"
                label="Filter field"
                value={field}
                onChange={(v) => {
                  setField(v);
                  setValue("");
                }}
                options={[
                  { value: "", label: "Field" },
                  ...fields.map((f) => ({ value: f.name, label: f.label || f.name })),
                ]}
              />
              {field && (
                <>
                  <Select
                    bare
                    size="small"
                    label="Filter value"
                    value={value}
                    onChange={setValue}
                    options={[
                      { value: "", label: "Value" },
                      ...values.map((v) => ({ value: v, label: v })),
                    ]}
                  />
                  <Button
                    size="small"
                    variant="primary"
                    disabled={!value}
                    onPress={() => {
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
                  </Button>
                </>
              )}
            </>
          )}
        </div>
      )}
    </div>
  );
}
