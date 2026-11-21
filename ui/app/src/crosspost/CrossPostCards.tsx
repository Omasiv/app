import { useCallback, useEffect, useState } from "react";
import { errorText, type Bridge, type CrossDest, type EntryRef } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { destinationFor } from "./destinations";
import { statusOf, summaryOf, type Status, type StatusExtra } from "./words";

export interface CrossPostCardsProps {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  /** The entry has unpublished changes: cross-posts use the published version. */
  draftInProgress: boolean;
  /** Changes whenever the entry or its skips change, to read the state again. */
  refreshKey?: string;
  /** Saves or clears this entry's skip for a destination. */
  onSkip(id: string, skipped: boolean): Promise<void> | void;
  /** Opens Settings > Services, to sign in again. */
  onOpenServices?(): void;
  /** A post was made: lists and counts refresh. */
  onChanged?(): void;
}

/** An entry's cross-posts: one card per destination with where it stands and the next step (ADR 0060). */
export function CrossPostCards({
  bridge,
  siteId,
  entryRef,
  draftInProgress,
  refreshKey = "",
  onSkip,
  onOpenServices,
  onChanged,
}: CrossPostCardsProps) {
  const online = useOnline();
  const [dests, setDests] = useState<CrossDest[] | null>(null);
  const [extras, setExtras] = useState<Record<string, StatusExtra>>({});
  const [posting, setPosting] = useState<CrossDest | null>(null);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = useCallback(async () => {
    try {
      const c = await bridge.getEntryCrosspost(siteId, entryRef);
      const list = c.destinations.filter((d) => d.state !== "off");
      const x: Record<string, StatusExtra> = {};
      await Promise.all(
        list
          .filter((d) => d.state === "ready" && !d.skipped)
          .map(async (d) => {
            const check = destinationFor(d.id, d.name).check;
            if (check) x[d.id] = await check(bridge, siteId, entryRef).catch(() => ({}));
          }),
      );
      setExtras(x);
      setDests(list);
    } catch {
      setDests(null);
    }
  }, [bridge, siteId, entryRef]);
  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  if (!dests?.length) return null;
  const rows = dests.map((d) => ({
    d,
    s: statusOf(d, { ...extras[d.id], linkUnsaved: d.linkUnsaved, draft: draftInProgress }),
  }));
  const blocked = !online
    ? "You're offline."
    : draftInProgress
      ? "Publish your changes first."
      : "";

  const run = async (d: CrossDest, s: Status, which: "action" | "secondary") => {
    const act = which === "action" ? s.action : s.secondary;
    if (!act) return;
    const desc = destinationFor(d.id, d.name);
    setError("");
    if (act.id === "open") {
      if (d.post) void bridge.openUrl(d.post.url).catch(() => {});
    } else if (act.id === "signin") {
      onOpenServices?.();
    } else if (act.id === "skip" || act.id === "unskip") {
      setBusy(d.id);
      try {
        await onSkip(d.id, act.id === "skip");
        await load();
      } catch (e) {
        setError(errorText(e));
      } finally {
        setBusy("");
      }
    } else if (act.id === "savelink") {
      setBusy(d.id);
      try {
        await desc.saveLink?.(bridge, siteId, entryRef);
        setNotice(`Saved the ${d.name} link to the entry.`);
        onChanged?.();
        await load();
      } catch (e) {
        setError(errorText(e));
      } finally {
        setBusy("");
      }
    } else {
      setPosting(d);
    }
  };

  if (posting) {
    const desc = destinationFor(posting.id, posting.name);
    return desc.Post({
      bridge,
      siteId,
      entryRef,
      onCancel: () => setPosting(null),
      onDone: (url) => {
        const d = posting;
        setPosting(null);
        setNotice(`Posted to ${d.id === "fediverse" ? "the fediverse" : d.name}: ${url}`);
        onChanged?.();
        void load();
      },
    });
  }

  return (
    <section className="xc-panel" aria-labelledby="xc-title">
      <header className="xc-head">
        <h2 id="xc-title">Cross-posts</h2>
        <span className="xc-sum">{summaryOf(rows.map((r) => r.s))}</span>
      </header>
      {!online && (
        <p className="xc-note" role="status">
          You&apos;re offline. Nothing is sent while offline.
        </p>
      )}
      {draftInProgress && (
        <p className="xc-note" role="status">
          You have unpublished changes. Cross-posts use the <strong>published</strong> version until
          you publish again.
        </p>
      )}
      {notice && (
        <p className="xc-note" role="status">
          {notice}
        </p>
      )}
      {error && (
        <p className="xc-note err" role="alert">
          {error}
        </p>
      )}
      <ul className="xc-list">
        {rows.map(({ d, s }) => {
          const desc = destinationFor(d.id, d.name);
          const sends = s.action && s.action.id !== "open" && s.action.id !== "signin";
          return (
            <li key={d.id} className={`xc-card ${s.tone}`} aria-label={d.name}>
              <span className="xc-ic" style={{ background: desc.color }} aria-hidden>
                {desc.mark}
              </span>
              <div className="xc-body">
                <div className="xc-line">
                  <strong>{d.name}</strong>
                  <span className={`xc-pill ${s.tone}`}>
                    {s.mark && <span aria-hidden>{s.mark} </span>}
                    {s.word}
                  </span>
                </div>
                <p className="xc-reason">{s.reason}</p>
                {d.post && (
                  <a
                    className="xc-link"
                    href={d.post.url}
                    rel="noreferrer noopener"
                    onClick={(ev) => {
                      ev.preventDefault();
                      void bridge.openUrl(d.post!.url).catch(() => {});
                    }}
                  >
                    {d.post.url}
                  </a>
                )}
              </div>
              <div className="xc-acts">
                {s.action && (
                  <button
                    type="button"
                    className="btn sm"
                    disabled={!!busy || (!!sends && !!blocked)}
                    title={sends && blocked ? blocked : undefined}
                    onClick={() => void run(d, s, "action")}
                  >
                    {s.action.label}
                  </button>
                )}
                {s.secondary && (
                  <button
                    type="button"
                    className="btn sm ghost"
                    disabled={!!busy}
                    onClick={() => void run(d, s, "secondary")}
                  >
                    {s.secondary.label}
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
