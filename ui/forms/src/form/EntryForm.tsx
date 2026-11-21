import { useRef } from "react";
import type { Field, FieldIssue } from "@pressroom/bridge";
import { FieldControl, IssuesContext, issuesByField } from "../fields/fields";

export interface EntryFormProps {
  fields: Field[];
  values: Record<string, unknown>;
  /** Field names in file order, for showing keys the schema does not describe. */
  keys: string[];
  readOnly: boolean;
  onChange(values: Record<string, unknown>): void;
  /** Keys the app owns (e.g. the atproto link): never shown. */
  hidden?: string[];
  /** Rules the values break (validateEntry), shown under their fields. */
  issues?: FieldIssue[];
}

const isBody = (f: Field) => f.name === "body" && f.type === "markdown";

/** A form built from a collection's fields. The body is edited elsewhere. */
export function EntryForm({
  fields,
  values,
  keys,
  readOnly,
  onChange,
  hidden = [],
  issues,
}: EntryFormProps) {
  // A field may answer late (an image upload): merge into the values as they
  // are then, not as they were when it started, so other edits are kept.
  const latest = useRef(values);
  latest.current = values;
  const known = new Set(fields.map((f) => f.name));
  const other = keys.filter((k) => !known.has(k) && k !== "body" && !hidden.includes(k));
  return (
    <IssuesContext.Provider value={issuesByField(issues)}>
      <div className="pf-form">
        {fields
          .filter((f) => !isBody(f) && !hidden.includes(f.name))
          .map((f) => (
            <FieldControl
              key={f.name}
              field={f}
              value={values[f.name]}
              readOnly={readOnly}
              onChange={(v) => onChange({ ...latest.current, [f.name]: v })}
            />
          ))}
        {other.length > 0 && (
          <details className="pf-other">
            <summary>Other fields</summary>
            <dl>
              {other.map((k) => (
                <div key={k}>
                  <dt>{k}</dt>
                  <dd>
                    {typeof values[k] === "string"
                      ? (values[k] as string)
                      : JSON.stringify(values[k])}
                  </dd>
                </div>
              ))}
            </dl>
          </details>
        )}
      </div>
    </IssuesContext.Provider>
  );
}
