import { Button, Dialog, Notice, TextField } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type EntryRef,
  type EntrySummary,
  type Link,
} from "@pressroom/bridge";

export type PointChoice = { to: EntryRef } | { heading: string };

export interface PointToProps {
  bridge: Bridge;
  siteId: string;
  link: Link;
  onPick(choice: PointChoice): void;
  onCancel(): void;
}

const MAX_SHOWN = 50;

/** Chooses where a broken link should point: an entry, or a heading of the entry it already points into. */
export function PointTo({ bridge, siteId, link, onPick, onCancel }: PointToProps) {
  const headingMode = link.status === "anchor" && !!link.target;
  const [entries, setEntries] = useState<EntrySummary[]>([]);
  const [headings, setHeadings] = useState<string[]>([]);
  const [filter, setFilter] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let live = true;
    const load = async () => {
      if (headingMode)
        return {
          headings: await bridge.entryHeadings(siteId, link.target!),
          entries: [] as EntrySummary[],
        };
      const schema = await bridge.getSchema(siteId);
      const lists = await Promise.all(
        schema.collections.map((c) => bridge.listEntries(siteId, c.name)),
      );
      return {
        headings: [] as string[],
        entries: lists.flatMap((l, i) =>
          l.entries.map((e) => ({
            ...e,
            ref: { ...e.ref, collection: schema.collections[i].name },
          })),
        ),
      };
    };
    load().then(
      (r) => {
        if (!live) return;
        setHeadings(r.headings);
        setEntries(r.entries);
        setLoading(false);
      },
      (e) => {
        if (!live) return;
        setError(errorText(e));
        setLoading(false);
      },
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, link, headingMode]);

  const q = filter.trim().toLowerCase();
  const shownEntries = entries.filter(
    (e) => !q || `${e.title} ${e.ref.path}`.toLowerCase().includes(q),
  );
  const shownHeadings = headings.filter((h) => !q || h.toLowerCase().includes(q));
  return (
    <Dialog
      open
      width={520}
      onOpenChange={(o) => !o && onCancel()}
      title={headingMode ? "Point to a heading" : "Point to an entry"}
      description={
        headingMode
          ? `Which heading should ${link.url} point to?`
          : `Where should ${link.url} point to?`
      }
      actions={<Button onPress={onCancel}>Cancel</Button>}
    >
      <TextField
        label={headingMode ? "Find a heading" : "Find an entry"}
        value={filter}
        onChange={setFilter}
        input={{ autoFocus: true }}
      />
      {error && <Notice kind="error">{error}</Notice>}
      {!loading && !error && (headingMode ? shownHeadings.length : shownEntries.length) === 0 && (
        <p className="pr-muted">Nothing matches.</p>
      )}
      <ul className="pr-entries">
        {headingMode
          ? shownHeadings.map((h) => (
              <li key={h}>
                <button type="button" onClick={() => onPick({ heading: h })}>{`#${h}`}</button>
              </li>
            ))
          : shownEntries.slice(0, MAX_SHOWN).map((e) => (
              <li key={`${e.ref.collection}:${e.ref.path}`}>
                <button type="button" onClick={() => onPick({ to: e.ref })}>
                  {e.title} <span className="pr-muted">{e.ref.path}</span>
                </button>
              </li>
            ))}
      </ul>
    </Dialog>
  );
}
