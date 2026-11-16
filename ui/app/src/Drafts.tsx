import { useEffect, useState } from "react";
import { PageHeader } from "./PageHeader";
import type { Bridge, DraftSummary, EntryRef } from "@pressroom/bridge";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** "3 minutes ago"; "" for a time that cannot be read. */
export function timeAgo(iso: string, now: number): string {
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "";
  const s = Math.max(0, Math.round((now - t) / 1000));
  const unit = (n: number, w: string) => `${n} ${w}${n === 1 ? "" : "s"} ago`;
  if (s < 60) return "just now";
  if (s < 3600) return unit(Math.floor(s / 60), "minute");
  if (s < 86400) return unit(Math.floor(s / 3600), "hour");
  return unit(Math.floor(s / 86400), "day");
}

export interface DraftsProps {
  bridge: Bridge;
  siteId: string;
  onOpen(ref: EntryRef): void;
  now?: () => number;
}

/** The site's unpublished drafts, newest first. */
export function Drafts({ bridge, siteId, onOpen, now = Date.now }: DraftsProps) {
  const [drafts, setDrafts] = useState<DraftSummary[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    bridge.listDrafts(siteId).then((d) => live && setDrafts(d), (e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge, siteId]);

  return (
    <section aria-label="Drafts">
      <PageHeader title="Drafts" />
      {error && <p role="alert" className="pr-error">{error}</p>}
      {drafts && drafts.length === 0 && <p className="pr-empty">No drafts. Edits you save appear here until they are published.</p>}
      {drafts && drafts.length > 0 && (
        <ul className="pr-entries" aria-label="Drafts">
          {drafts.map((d) => {
            const inner = (
              <>
                <span className="pr-entry-title">{d.title}</span>
                {d.new && <span className="pr-badge">New</span>}
                <span className="pr-entry-date">{d.collection || "Other file"}</span>
                <span className="pr-entry-date">{timeAgo(d.updatedAt, now())}</span>
              </>
            );
            return (
              <li key={d.draft.name}>
                {d.collection ? (
                  <button type="button" onClick={() => onOpen(d.draft.entry)}>{inner}</button>
                ) : (
                  <div className="pr-entry-static">{inner}</div>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
