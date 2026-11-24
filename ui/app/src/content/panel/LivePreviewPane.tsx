import { Notice } from "@pressroom/components";
import { useCallback, useEffect, useState } from "react";
import { LivePreview } from "@pressroom/editor";
import type { Bridge, EntryRef, PreviewPage, PreviewStatus } from "@pressroom/bridge";

export interface LivePreviewEdit {
  /** Entry.base as opened. */
  base: string;
  fields: Record<string, unknown>;
  body: string;
}

export interface LivePreviewPaneProps {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  /** The entry as the editor has it, saved or not; written into the preview as it changes. */
  edit: LivePreviewEdit;
}

const POLL_MS = 1000;
const SEND_MS = 500;
const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** The site's own page for this entry, from its generator running on this computer (ADR 0031). */
export function LivePreviewPane({ bridge, siteId, entryRef, edit }: LivePreviewPaneProps) {
  const [status, setStatus] = useState<PreviewStatus | null>(null);
  const [page, setPage] = useState<PreviewPage | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const refresh = useCallback(async () => {
    try {
      setStatus(await bridge.previewStatus(siteId));
    } catch (e) {
      setError(message(e));
    }
  }, [bridge, siteId]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  // Starting takes a while: ask again until it is ready or has failed.
  useEffect(() => {
    if (status?.state !== "starting") return;
    const t = setTimeout(() => void refresh(), POLL_MS);
    return () => clearTimeout(t);
  }, [status, refresh]);

  const ready = status?.state === "ready";
  useEffect(() => {
    if (!ready) return;
    let live = true;
    setPage(null);
    bridge.previewPage(siteId, entryRef).then(
      (p) => live && setPage(p),
      (e) => live && setError(message(e)),
    );
    return () => {
      live = false;
    };
  }, [ready, bridge, siteId, entryRef.path]);

  // The generator's own watcher rebuilds when the entry's file changes.
  useEffect(() => {
    if (!ready) return;
    const t = setTimeout(() => {
      void bridge
        .updatePreview(siteId, {
          ref: entryRef,
          base: edit.base,
          fields: edit.fields,
          body: edit.body,
        })
        .catch(() => {});
    }, SEND_MS);
    return () => clearTimeout(t);
  }, [ready, bridge, siteId, entryRef, edit.base, edit.fields, edit.body]);

  const start = async () => {
    setError("");
    try {
      await bridge.startPreview(siteId);
    } catch (e) {
      setError(message(e));
    }
    await refresh();
  };

  if (!status)
    return error ? (
      <Notice kind="error">{error}</Notice>
    ) : (
      <p role="status" className="pr-status">
        Checking the preview…
      </p>
    );
  return (
    <LivePreview
      status={status}
      page={page}
      busy={busy}
      error={error}
      onStart={() => void start()}
      onCheckAgain={() => void start()}
      onCopy={(command) => void navigator.clipboard?.writeText(command).catch(() => {})}
      onOpenUrl={(url) => void bridge.openUrl(url).catch(() => {})}
      onOpenBrowser={(url) => void bridge.openUrl(url).catch(() => {})}
      onGetComplete={() => {
        // The core starts the server again afterwards, so it reads the files that arrived.
        setBusy(true);
        setError("");
        bridge
          .getCompleteSite(siteId)
          .then(setStatus, (e) => setError(message(e)))
          .finally(() => setBusy(false));
      }}
      onStop={() => {
        setError("");
        bridge.stopPreview(siteId).then(refresh, (e) => setError(message(e)));
      }}
      onRestart={() => {
        setBusy(true);
        setError("");
        bridge
          .restartPreview(siteId)
          .then(refresh, (e) => setError(message(e)))
          .finally(() => setBusy(false));
      }}
    />
  );
}
