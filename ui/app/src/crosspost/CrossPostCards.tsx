import { Button } from "@omasiv/components";
import { serviceTabFor, type ServiceTab } from "../settings/settingsTabs";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { errorText, type Bridge, type CrossDest, type EntryRef } from "@omasiv/bridge";
import { useOnline } from "../sync";
import { destinationFor } from "./destinations";
import { statusOf, summaryOf, type Status, type StatusExtra } from "./words";
import { Skeleton } from "../loading";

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
  onOpenServices?(tab: ServiceTab): void;
  /** A post was made: lists and counts refresh. */
  onChanged?(): void;
  /** Leave out the panel's own heading (a dialog titles it already). */
  untitled?: boolean;
  /** More about a destination's post, shown in its card (the fediverse's replies). */
  detail?(d: CrossDest): ReactNode;
}

/** A post's address, short: its host and last part ("bsky.app/…/3n2x46evknsbs"). */
function shortUrl(u: string): string {
  try {
    const x = new URL(u);
    const parts = x.pathname.split("/").filter(Boolean);
    const last = parts[parts.length - 1] ?? "";
    return parts.length > 1 ? `${x.host}/…/${last}` : `${x.host}${x.pathname}`;
  } catch {
    return u;
  }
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
  untitled,
  detail,
}: CrossPostCardsProps) {
  const online = useOnline();
  const [dests, setDests] = useState<CrossDest[] | null>(null);
  const [extras, setExtras] = useState<Record<string, StatusExtra>>({});
  const [posting, setPosting] = useState<CrossDest | null>(null);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  // The destination whose link is being removed: its card asks first.
  const [unlinking, setUnlinking] = useState("");

  const [loadError, setLoadError] = useState("");
  const load = useCallback(async () => {
    setLoadError("");
    try {
      const c = await bridge.getEntryCrosspost(siteId, entryRef);
      const list = c.destinations.filter((d) => d.state !== "off");
      // The cards show at once; the checks (some ask a server) fill in after.
      setDests(list);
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
    } catch (e) {
      setLoadError(errorText(e));
    }
  }, [bridge, siteId, entryRef]);
  useEffect(() => {
    void load();
  }, [load, refreshKey]);

  if (loadError && !dests)
    return (
      <div className="xc-panel">
        <p className="xc-note err" role="alert">
          Couldn&apos;t read this entry&apos;s cross-posts: {loadError}
        </p>
        <Button size="small" onPress={() => void load()}>
          Try again
        </Button>
      </div>
    );
  if (!dests)
    return (
      <ul className="xc-list xc-skel" aria-busy="true" aria-label="Loading cross-posts">
        {[0, 1].map((i) => (
          <li key={i} className="xc-card">
            <Skeleton className="xc-ic" />
            <div className="xc-body">
              <Skeleton w="30%" h={12} />
              <Skeleton w="70%" />
            </div>
          </li>
        ))}
      </ul>
    );
  if (!dests.length)
    return <p className="xc-note">No cross-post destinations are set up for this collection.</p>;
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
      onOpenServices?.(serviceTabFor(d.id));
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

  const unlink = async (d: CrossDest) => {
    setBusy(d.id);
    setError("");
    try {
      await bridge.unlinkCrosspost(siteId, entryRef, d.id);
      setUnlinking("");
      setNotice(
        `Removed the ${d.name} link. The entry can be posted there again; the change goes out with your next push.`,
      );
      onChanged?.();
      await load();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy("");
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
        {untitled ? null : <h2 id="xc-title">Cross-posts</h2>}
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
                {s.reason && <p className="xc-reason">{s.reason}</p>}
                {d.post && (
                  <a
                    className="xc-link"
                    href={d.post.url}
                    title={d.post.url}
                    rel="noreferrer noopener"
                    onClick={(ev) => {
                      ev.preventDefault();
                      void bridge.openUrl(d.post!.url).catch(() => {});
                    }}
                  >
                    {shortUrl(d.post.url)}
                  </a>
                )}
                {d.post && detail?.(d)}
                {unlinking === d.id && (
                  <div className="xc-confirm" role="group" aria-label={`Remove the ${d.name} link`}>
                    <p>
                      Remove the link to this post from the entry? The post itself stays on{" "}
                      {d.id === "fediverse" ? "the fediverse" : d.name}; delete it there if you
                      haven&apos;t. The entry can then be posted again.
                    </p>
                    <div className="xc-confirm-acts">
                      <Button
                        variant="danger"
                        size="small"
                        disabled={!!busy}
                        onPress={() => void unlink(d)}
                      >
                        Remove link
                      </Button>
                      <Button
                        variant="ghost"
                        size="small"
                        disabled={!!busy}
                        onPress={() => setUnlinking("")}
                      >
                        Keep it
                      </Button>
                    </div>
                  </div>
                )}
              </div>
              <div className="xc-acts">
                {s.action && (
                  <Button
                    size="small"
                    disabled={!!busy || (!!sends && !!blocked)}
                    title={sends && blocked ? blocked : undefined}
                    onPress={() => void run(d, s, "action")}
                  >
                    {s.action.label}
                  </Button>
                )}
                {d.post && unlinking !== d.id && (
                  <Button
                    variant="ghost"
                    size="small"
                    disabled={!!busy || draftInProgress}
                    aria-label={`Remove the ${d.name} link`}
                    title={
                      draftInProgress
                        ? "Publish or discard your changes first"
                        : "Forget this post, e.g. after deleting it"
                    }
                    onPress={() => setUnlinking(d.id)}
                  >
                    Remove link
                  </Button>
                )}
                {s.secondary && (
                  <Button
                    variant="ghost"
                    size="small"
                    disabled={!!busy}
                    onPress={() => void run(d, s, "secondary")}
                  >
                    {s.secondary.label}
                  </Button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
