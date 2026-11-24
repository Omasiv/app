import { Button, Dialog } from "@pressroom/components";
import { useCallback, useEffect, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { ConflictDialog } from "../content/ConflictDialog";
import { PublishReview } from "../content/PublishReview";
import { explain } from "../sync/offline";
import {
  conflictOf,
  errorText,
  type Bridge,
  type DraftRef,
  type DraftSummary,
  type EntryRef,
} from "@pressroom/bridge";

const message = errorText;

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
  /** Open a single file's draft (DraftSummary.file). */
  onOpenFile?(name: string): void;
  /** Called after a publish or discard here. */
  onChanged?(): void;
  /** Changes after each background sync: the list re-fetches in place, open dialogs stay. */
  generation?: number;
  now?: () => number;
}

/** The site's unpublished drafts, newest first. */
export function Drafts({
  bridge,
  siteId,
  onOpen,
  onOpenFile,
  onChanged,
  generation = 0,
  now = Date.now,
}: DraftsProps) {
  const [drafts, setDrafts] = useState<DraftSummary[] | null>(null);
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState("");
  const [discarding, setDiscarding] = useState<DraftRef | null>(null);
  const [resolving, setResolving] = useState<DraftRef | null>(null);
  // The draft whose publish review is open.
  const [reviewing, setReviewing] = useState<DraftRef | null>(null);
  const [reload, setReload] = useState(0);
  useEffect(() => {
    let live = true;
    bridge.listDrafts(siteId).then(
      (d) => live && setDrafts(d),
      (e) => live && setError(message(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, reload, generation]);

  const act = useCallback(
    async (d: DraftRef, fn: () => Promise<unknown>, file?: string, needs = "This") => {
      setBusy(d.name);
      setError("");
      setNote("");
      setDiscarding(null);
      try {
        await fn();
        onChanged?.();
      } catch (e) {
        // A file's draft is resolved on its own screen, which knows the file.
        if (conflictOf(e)?.kind === "path" && file && onOpenFile) onOpenFile(file);
        else if (conflictOf(e)?.kind === "path") setResolving(d);
        else setError(explain(e, needs));
      } finally {
        setBusy("");
        setReload((n) => n + 1);
      }
    },
    [onChanged, onOpenFile],
  );

  return (
    <section aria-label="Drafts">
      <PageHeader title="Drafts" />
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {note && (
        <p role="status" className="pr-status">
          {note}
        </p>
      )}
      {drafts && drafts.length === 0 && (
        <p className="pr-empty">No drafts. Edits you save appear here until they are published.</p>
      )}
      {drafts && drafts.length > 0 && (
        <ul className="pr-entries pr-drafts-list" aria-label="Drafts">
          {drafts.map((d) => {
            const inner = (
              <>
                <span className="pr-entry-title">{d.title}</span>
                {d.action === "create" && <span className="pr-badge">New</span>}
                {d.action === "delete" && <span className="pr-badge pr-badge-danger">Delete</span>}
                {d.action === "move" && <span className="pr-badge">Move</span>}
                {d.blocked ? (
                  <span className="pr-badge pr-badge-danger">{`Can't sync: ${d.blocked}`}</span>
                ) : d.pending ? (
                  <span className="pr-muted">Not synced yet</span>
                ) : null}
                <span className="pr-entry-date">
                  {d.collection || (d.file ? "Site file" : "Other file")}
                </span>
                <span className="pr-entry-date">{timeAgo(d.updatedAt, now())}</span>
              </>
            );
            return (
              <li key={d.draft.name} className="pr-draft-row">
                {d.collection ? (
                  <button type="button" onClick={() => onOpen(d.draft.entry)}>
                    {inner}
                  </button>
                ) : d.file && onOpenFile ? (
                  <button type="button" onClick={() => onOpenFile(d.file!)}>
                    {inner}
                  </button>
                ) : (
                  <div className="pr-entry-static">{inner}</div>
                )}
                <span className="pr-row-actions">
                  <button
                    type="button"
                    disabled={!!busy}
                    onClick={() =>
                      d.collection
                        ? setReviewing(d.draft)
                        : void act(
                            d.draft,
                            async () => {
                              const r = await bridge.publish(siteId, d.draft);
                              if (r.queued) setNote("Will publish when you're back online.");
                            },
                            d.file,
                            "Publishing",
                          )
                    }
                  >
                    Publish
                  </button>
                  <button type="button" disabled={!!busy} onClick={() => setDiscarding(d.draft)}>
                    Discard
                  </button>
                </span>
              </li>
            );
          })}
        </ul>
      )}
      {discarding && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setDiscarding(null)}
          title={`Discard the draft ${discarding.name}?`}
          description="Its changes are deleted for every device."
          actions={
            <>
              <Button onPress={() => setDiscarding(null)}>Cancel</Button>
              <Button
                variant="danger"
                onPress={() =>
                  void act(
                    discarding,
                    () => bridge.discardDraft(siteId, discarding),
                    undefined,
                    "Discarding a draft that is on your host",
                  )
                }
              >
                Discard
              </Button>
            </>
          }
        />
      )}
      {reviewing && (
        <PublishReview
          bridge={bridge}
          siteId={siteId}
          draft={reviewing}
          onClose={() => {
            setReviewing(null);
            setReload((n) => n + 1);
          }}
          onOpenEntry={(r) => onOpen(r)}
          onPublished={() => onChanged?.()}
          onQueued={() => onChanged?.()}
          onConflict={() => setResolving(reviewing)}
        />
      )}
      {resolving && (
        <ConflictDialog
          bridge={bridge}
          siteId={siteId}
          draft={resolving}
          onCancel={() => setResolving(null)}
          onResolved={() => {
            setResolving(null);
            onChanged?.();
            setReload((n) => n + 1);
          }}
        />
      )}
    </section>
  );
}
