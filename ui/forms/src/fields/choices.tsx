import { createContext, useContext, useId } from "react";
import type { Field, Option } from "@pressroom/bridge";

/** The choices relation and ref fields offer: relations by target collection, refs by choiceKey(file, key). */
export interface Choices {
  relation?: Record<string, Option[]>;
  ref?: Record<string, Option[]>;
}
export const ChoicesContext = createContext<Choices>({});

/** The key a ref field's choices are found under. */
export const choiceKey = (file: string, key = "") => `${file}#${key}`;

interface ChoiceProps {
  field: Field;
  value: unknown;
  readOnly: boolean;
  onChange(value: unknown): void;
}

const label = (f: Field) => f.label || f.name;
const isList = (f: Field) => f.type === "list";
const kindOf = (f: Field) => (isList(f) ? f.of : f.type);

function optionsFor(f: Field, c: Choices): Option[] {
  return kindOf(f) === "relation"
    ? (c.relation?.[f.to ?? ""] ?? [])
    : (c.ref?.[choiceKey(f.file ?? "", f.key)] ?? []);
}

/** A relation field: pick an entry of another collection. Stores its repository path. */
export function RelationField(props: ChoiceProps) {
  return <ChoiceField {...props} />;
}

/** A ref field: pick a record of a data file. Stores its key. */
export function DataRefField(props: ChoiceProps) {
  return <ChoiceField {...props} />;
}

/** A single choice is a select; a list is chips plus a select of what is left. */
function ChoiceField({ field, value, readOnly, onChange }: ChoiceProps) {
  const id = useId();
  const options = optionsFor(field, useContext(ChoicesContext));
  const name = (v: string) => options.find((o) => o.value === v)?.label ?? `${v} (missing)`;
  if (!isList(field)) {
    const current = typeof value === "string" ? value : "";
    return (
      <div className="pf-field">
        <label htmlFor={id}>
          {label(field)}
          {field.required && (
            <span className="pf-req" aria-hidden="true">
              {" "}
              *
            </span>
          )}
        </label>
        <select
          id={id}
          disabled={readOnly}
          aria-required={field.required || undefined}
          value={current}
          onChange={(e) => onChange(e.target.value === "" ? undefined : e.target.value)}
        >
          <option value="">—</option>
          {options.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
          {current !== "" && !options.some((o) => o.value === current) && (
            <option value={current}>{name(current)}</option>
          )}
        </select>
        {options.length === 0 && <span className="pf-hint">No choices yet</span>}
      </div>
    );
  }
  const items = Array.isArray(value) ? value.filter((x): x is string => typeof x === "string") : [];
  const left = options.filter((o) => !items.includes(o.value));
  return (
    <fieldset className="pf-group" disabled={readOnly}>
      <legend>{label(field)}</legend>
      <ul className="pf-tags">
        {items.map((v, i) => (
          <li
            key={`${i}-${v}`}
            data-missing={options.some((o) => o.value === v) ? undefined : "true"}
          >
            {name(v)}
            <button
              type="button"
              disabled={readOnly}
              aria-label={`Remove ${name(v)}`}
              onClick={() => onChange(items.filter((_, j) => j !== i))}
            >
              ×
            </button>
          </li>
        ))}
      </ul>
      <label htmlFor={id} className="pf-visually-hidden">
        Add to {label(field)}
      </label>
      <select
        id={id}
        disabled={readOnly}
        value=""
        onChange={(e) => e.target.value && onChange([...items, e.target.value])}
      >
        <option value="">Add…</option>
        {left.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {options.length === 0 && <span className="pf-hint">No choices yet</span>}
    </fieldset>
  );
}
