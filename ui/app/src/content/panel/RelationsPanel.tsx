import { useEffect, useState } from "react";
import type { Bridge, EntryRef, Field, Option } from "@pressroom/bridge";

export interface RelationsPanelProps {
  bridge: Bridge;
  siteId: string;
  /** The collection's fields; relation and ref fields (and lists of them) are shown. */
  fields: Field[];
  /** The values in the form, so unsaved choices show. */
  values: Record<string, unknown>;
  onOpen(ref: EntryRef): void;
}

interface Row {
  field: Field;
  kind: "relation" | "ref";
  values: string[];
}

const asList = (v: unknown): string[] =>
  Array.isArray(v)
    ? v.filter((x): x is string => typeof x === "string" && x !== "")
    : typeof v === "string" && v !== ""
      ? [v]
      : [];

function rowsOf(fields: Field[], values: Record<string, unknown>): Row[] {
  const out: Row[] = [];
  for (const f of fields) {
    const kind = f.type === "list" ? f.of : f.type;
    if (kind === "relation" || kind === "ref")
      out.push({ field: f, kind, values: asList(values[f.name]) });
  }
  return out;
}

const optionsKey = (r: Row) =>
  r.kind === "relation"
    ? `rel:${r.field.to ?? ""}`
    : `ref:${r.field.file ?? ""}:${r.field.key ?? ""}`;

/** The entries and data records this entry points to, with ones that no longer exist marked. */
export function RelationsPanel({ bridge, siteId, fields, values, onOpen }: RelationsPanelProps) {
  const rows = rowsOf(fields, values);
  const needed = [...new Set(rows.map(optionsKey))].join("|");
  const [options, setOptions] = useState<Record<string, Option[]>>({});
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    setError("");
    const wanted = new Map(rows.map((r) => [optionsKey(r), r]));
    Promise.all(
      [...wanted].map(
        async ([key, r]) =>
          [
            key,
            r.kind === "relation"
              ? await bridge.relationOptions(siteId, r.field.to ?? "")
              : await bridge.dataRefOptions(siteId, r.field.file ?? "", r.field.key),
          ] as const,
      ),
    ).then(
      (all) => live && setOptions(Object.fromEntries(all)),
      (e) => live && setError(e instanceof Error ? e.message : String(e)),
    );
    return () => {
      live = false;
    };
    // `needed` stands for the set of option lists the rows use.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, needed]);

  if (rows.length === 0)
    return <p className="pr-status">This collection has no relation fields.</p>;
  return (
    <div className="pr-relations">
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {rows.map((r) => {
        const known = options[optionsKey(r)];
        return (
          <section key={r.field.name} aria-label={r.field.label || r.field.name}>
            <h3>{r.field.label || r.field.name}</h3>
            {r.values.length === 0 ? (
              <p className="pr-status">None chosen</p>
            ) : (
              <ul>
                {r.values.map((v) => {
                  const hit = known?.find((o) => o.value === v);
                  const missing = !!known && !hit;
                  return (
                    <li key={v}>
                      {r.kind === "relation" && !missing ? (
                        <button
                          type="button"
                          aria-label={`Open ${hit?.label ?? v}`}
                          onClick={() => onOpen({ collection: r.field.to ?? "", path: v })}
                        >
                          {hit?.label ?? v}
                        </button>
                      ) : (
                        <span>{hit?.label ?? v}</span>
                      )}
                      {missing && <span className="pr-seg-count"> Not found</span>}
                      <span className="pr-path"> {v}</span>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
        );
      })}
    </div>
  );
}
