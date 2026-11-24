import { createContext, useContext, useId, useState } from "react";
import type { Field, FieldIssue } from "@pressroom/bridge";
import { FieldError } from "./FieldError";
import { ImageField } from "../media/media";
import { DataRefField, RelationField } from "./choices";

export interface FieldProps {
  field: Field;
  value: unknown;
  readOnly: boolean;
  onChange(value: unknown): void;
  /** Where the field is: "title", or "seo.description" inside an object. Defaults to its name. */
  path?: string;
  /** The id of the message under the field, when it has one. */
  errorId?: string;
}

/** What is wrong with each field, by field path (set by EntryForm from its `issues`). */
export const IssuesContext = createContext<Record<string, string[]>>({});

/** Groups issues by the field they are about. */
export const issuesByField = (issues: FieldIssue[] = []): Record<string, string[]> => {
  const out: Record<string, string[]> = {};
  for (const i of issues) (out[i.field] ??= []).push(i.message);
  return out;
};

/** Values already used per field name (tags, categories, authors), most used first. */
export const SuggestionsContext = createContext<Record<string, string[]>>({});

/** The used spelling of t, if a suggestion matches it ignoring case. */
const spelled = (t: string, used: string[]) =>
  used.find((u) => u.toLowerCase() === t.toLowerCase()) ?? t;

const ISO_DATE = /^\d{4}-\d{2}-\d{2}$/;
const label = (f: Field) => f.label || f.name;
const text = (v: unknown) =>
  v === undefined || v === null ? "" : typeof v === "string" ? v : JSON.stringify(v);

function Label({ id, field }: { id: string; field: Field }) {
  return (
    <label htmlFor={id}>
      {label(field)}
      {field.required && (
        <span className="pf-req" aria-hidden="true">
          {" "}
          *
        </span>
      )}
    </label>
  );
}

/** One field, by its type, with what is wrong with its value under it. */
export function FieldControl(props: FieldProps) {
  const errId = useId();
  const messages = useContext(IssuesContext)[props.path ?? props.field.name] ?? [];
  if (messages.length === 0) return <Control {...props} />;
  return (
    <div className="pf-has-error" data-invalid="true" data-field={props.path ?? props.field.name}>
      <Control {...props} errorId={errId} />
      <FieldError id={errId} messages={messages} />
    </div>
  );
}

function Control({ field, value, readOnly, onChange, path, errorId }: FieldProps) {
  const id = useId();
  const common = {
    id,
    disabled: readOnly,
    "aria-required": field.required || undefined,
    "aria-invalid": errorId ? true : undefined,
    "aria-describedby": errorId,
  };
  switch (field.type) {
    case "boolean":
      return (
        <div className="pf-field pf-check">
          <input
            type="checkbox"
            {...common}
            checked={value === true}
            onChange={(e) => onChange(e.target.checked)}
          />
          <Label id={id} field={field} />
        </div>
      );
    case "text":
    case "markdown":
      return (
        <div className="pf-field">
          <Label id={id} field={field} />
          <textarea
            {...common}
            rows={4}
            value={text(value)}
            onChange={(e) => onChange(e.target.value)}
          />
        </div>
      );
    case "number":
      return (
        <div className="pf-field">
          <Label id={id} field={field} />
          <input
            type="number"
            {...common}
            value={typeof value === "number" ? String(value) : text(value)}
            onChange={(e) => onChange(e.target.value === "" ? undefined : Number(e.target.value))}
          />
        </div>
      );
    case "date": {
      // A date input only when the stored text is ISO; anything else stays as written.
      const iso =
        value === undefined || value === "" || (typeof value === "string" && ISO_DATE.test(value));
      return (
        <div className="pf-field">
          <Label id={id} field={field} />
          <input
            type={iso ? "date" : "text"}
            {...common}
            value={text(value)}
            onChange={(e) => onChange(e.target.value === "" ? undefined : e.target.value)}
          />
        </div>
      );
    }
    case "select":
      return (
        <div className="pf-field">
          <Label id={id} field={field} />
          <select
            {...common}
            value={text(value)}
            onChange={(e) => onChange(e.target.value === "" ? undefined : e.target.value)}
          >
            <option value="">—</option>
            {(field.options ?? []).map((o) => (
              <option key={o} value={o}>
                {o}
              </option>
            ))}
            {typeof value === "string" &&
              value !== "" &&
              !(field.options ?? []).includes(value) && <option value={value}>{value}</option>}
          </select>
        </div>
      );
    case "relation":
      return <RelationField field={field} value={value} readOnly={readOnly} onChange={onChange} />;
    case "ref":
      return <DataRefField field={field} value={value} readOnly={readOnly} onChange={onChange} />;
    case "list":
      if (field.of === "relation")
        return (
          <RelationField field={field} value={value} readOnly={readOnly} onChange={onChange} />
        );
      if (field.of === "ref")
        return <DataRefField field={field} value={value} readOnly={readOnly} onChange={onChange} />;
      return field.of === "object" ? (
        <ObjectList field={field} value={value} readOnly={readOnly} onChange={onChange} />
      ) : (
        <Tags field={field} value={value} readOnly={readOnly} onChange={onChange} />
      );
    case "object":
      return (
        <fieldset className="pf-group" disabled={readOnly}>
          <legend>{label(field)}</legend>
          <SubFields
            fields={field.fields ?? []}
            value={value}
            readOnly={readOnly}
            onChange={onChange}
            prefix={`${path ?? field.name}.`}
          />
        </fieldset>
      );
    case "image":
      return <ImageField field={field} value={value} readOnly={readOnly} onChange={onChange} />;
    case "raw":
      return (
        <div className="pf-field">
          <span className="pf-label">{label(field)}</span>
          <pre className="pf-raw">{JSON.stringify(value, null, 2) ?? ""}</pre>
          <span className="pf-hint">Edit this in the file.</span>
        </div>
      );
    default: // string, datetime
      return (
        <TextField
          field={field}
          value={value}
          readOnly={readOnly}
          onChange={onChange}
          errorId={errorId}
        />
      );
  }
}

function SubFields({
  fields,
  value,
  readOnly,
  onChange,
  prefix = "",
}: {
  fields: Field[];
  value: unknown;
  readOnly: boolean;
  onChange(v: unknown): void;
  prefix?: string;
}) {
  const obj =
    value && typeof value === "object" && !Array.isArray(value)
      ? (value as Record<string, unknown>)
      : {};
  return (
    <>
      {fields.map((f) => (
        <FieldControl
          key={f.name}
          field={f}
          value={obj[f.name]}
          readOnly={readOnly}
          path={`${prefix}${f.name}`}
          onChange={(v) => onChange({ ...obj, [f.name]: v })}
        />
      ))}
    </>
  );
}

function TextField({ field, value, readOnly, onChange, errorId }: FieldProps) {
  const id = useId();
  const used = useContext(SuggestionsContext)[field.name] ?? [];
  const listId = `${id}-used`;
  return (
    <div className="pf-field">
      <Label id={id} field={field} />
      <input
        type="text"
        id={id}
        disabled={readOnly}
        aria-required={field.required || undefined}
        aria-invalid={errorId ? true : undefined}
        aria-describedby={errorId}
        value={text(value)}
        list={used.length && field.type === "string" ? listId : undefined}
        onChange={(e) =>
          onChange(e.target.value === "" && value === undefined ? undefined : e.target.value)
        }
      />
      {used.length > 0 && field.type === "string" && (
        <datalist id={listId}>
          {used.map((u) => (
            <option key={u} value={u} />
          ))}
        </datalist>
      )}
    </div>
  );
}

function Tags({ field, value, readOnly, onChange }: FieldProps) {
  const id = useId();
  const [draft, setDraft] = useState("");
  const items = Array.isArray(value) ? value : [];
  const all = useContext(SuggestionsContext)[field.name];
  const used = field.of === "number" || !all ? [] : all;
  const have = new Set(items.map((x) => text(x).toLowerCase()));
  const offered = used.filter((u) => !have.has(u.toLowerCase()));
  const listId = `${id}-used`;
  const add = () => {
    const t = draft.trim();
    if (!t) return;
    onChange([...items, field.of === "number" ? Number(t) : spelled(t, used)]);
    setDraft("");
  };
  return (
    <fieldset className="pf-group" disabled={readOnly}>
      <legend>{label(field)}</legend>
      <ul className="pf-tags">
        {items.map((t, i) => (
          <li key={`${i}-${text(t)}`}>
            {text(t)}
            <button
              type="button"
              disabled={readOnly}
              aria-label={`Remove ${text(t)}`}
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
      <input
        id={id}
        type="text"
        value={draft}
        placeholder="Add…"
        disabled={readOnly}
        list={offered.length ? listId : undefined}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            add();
          }
        }}
      />
      {offered.length > 0 && (
        <datalist id={listId}>
          {offered.map((u) => (
            <option key={u} value={u} />
          ))}
        </datalist>
      )}
    </fieldset>
  );
}

function ObjectList({ field, value, readOnly, onChange }: FieldProps) {
  const items = Array.isArray(value) ? value : [];
  return (
    <fieldset className="pf-group" disabled={readOnly}>
      <legend>{label(field)}</legend>
      {items.map((item, i) => (
        <fieldset key={i} className="pf-item">
          <legend>{`${label(field)} ${i + 1}`}</legend>
          <SubFields
            fields={field.fields ?? []}
            value={item}
            readOnly={readOnly}
            onChange={(v) => onChange(items.map((x, j) => (j === i ? v : x)))}
          />
          <button
            type="button"
            disabled={readOnly}
            onClick={() => onChange(items.filter((_, j) => j !== i))}
          >
            Remove item {i + 1}
          </button>
        </fieldset>
      ))}
      <button type="button" disabled={readOnly} onClick={() => onChange([...items, {}])}>
        Add {label(field)} item
      </button>
    </fieldset>
  );
}
