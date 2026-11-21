import { useEffect, useState } from "react";
import { errorText, type Bridge, type MediaItem } from "@pressroom/bridge";
import { mediaName } from "./mediaFacts";

/** The address to paste into a page: the public path when there is one, else the repository path. */
export const pathToCopy = (item: MediaItem) => item.url ?? item.path;

export function copyText(text: string): Promise<void> {
  return (
    navigator.clipboard?.writeText(text) ??
    Promise.reject(new Error("The clipboard is not available."))
  );
}

/** Whether a file can be removed from here: repository files and objects in a bucket. */
export const isRemovable = (i: MediaItem) =>
  i.exists && (i.source === "repo" || (i.source === "s3" && !!i.key && i.targets.length > 0));

/** Confirms removing files, saying which entries still use them. Repository files are removed with a commit to the publish branch; bucket objects are deleted for good. */
export function RemoveDialog({
  bridge,
  siteId,
  items,
  onCancel,
  onDone,
}: {
  bridge: Bridge;
  siteId: string;
  items: MediaItem[];
  onCancel(): void;
  onDone(): void;
}) {
  const removable = items.filter(isRemovable);
  const stored = removable.filter((i) => i.source === "s3");
  const skipped = items.length - removable.length;
  const used = removable.filter((i) => i.usage.length > 0);
  const entries = new Set(used.flatMap((i) => i.usage.map((u) => u.entry.path)));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !busy) onCancel();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onCancel, busy]);

  const remove = async () => {
    setBusy(true);
    setError("");
    try {
      const repo = removable.filter((i) => i.source === "repo");
      if (repo.length > 0)
        await bridge.deleteMedia(
          siteId,
          repo.map((i) => i.path),
        );
      const byTarget = new Map<string, string[]>();
      for (const i of stored)
        byTarget.set(i.targets[0]!, [...(byTarget.get(i.targets[0]!) ?? []), i.key!]);
      for (const [target, keys] of byTarget) await bridge.deleteStorageMedia(siteId, target, keys);
      onDone();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };

  return (
    <div className="md-scrim">
      <div className="pr-dialog md-dialog" role="alertdialog" aria-labelledby="md-rm-h">
        <h3 id="md-rm-h">
          Remove {removable.length} {removable.length === 1 ? "file" : "files"} from the site?
        </h3>
        <ul className="md-files" aria-label="Files to remove">
          {removable.map((i) => (
            <li key={i.id}>
              <span>{mediaName(i)}</span>
              <small>{i.usage.length > 0 ? `used in ${i.usage.length}` : "unused"}</small>
            </li>
          ))}
        </ul>
        {used.length > 0 && (
          <p className="md-note warn">
            {used.length === 1 ? "This file is" : `${used.length} of these files are`} still used in{" "}
            {entries.size} {entries.size === 1 ? "entry" : "entries"}. Their pictures will break
            until you change them.
          </p>
        )}
        {skipped > 0 && (
          <p className="md-hint">
            {skipped} {skipped === 1 ? "file is" : "files are"} not removable from here.
          </p>
        )}
        {removable.length > stored.length && (
          <p className="md-hint">
            Repository files are removed with a commit to the publish branch right away. They stay
            in the repository's history.
          </p>
        )}
        {stored.length > 0 && (
          <p className="md-note warn">
            {stored.length === 1
              ? "A file in object storage is"
              : `${stored.length} files in object storage are`}{" "}
            deleted for good. A bucket keeps no history to restore from.
          </p>
        )}
        {error && (
          <p role="alert" className="pr-error">
            {error}
          </p>
        )}
        <div className="md-dfoot">
          <button type="button" onClick={onCancel} disabled={busy}>
            Cancel
          </button>
          <button
            type="button"
            className="pr-danger"
            disabled={busy || removable.length === 0}
            onClick={() => void remove()}
          >
            {busy
              ? "Removing…"
              : `Remove ${removable.length === 1 ? "file" : `${removable.length} files`}`}
          </button>
        </div>
      </div>
    </div>
  );
}

/** What can be done with the picked files. */
export function SelectionBar({
  count,
  offline,
  onCopy,
  onRemove,
  onClear,
}: {
  count: number;
  offline: boolean;
  onCopy(): void;
  onRemove(): void;
  onClear(): void;
}) {
  return (
    <div className="md-hud" role="toolbar" aria-label="Selection">
      <b>{count} selected</b>
      <button type="button" onClick={onCopy}>
        Copy paths
      </button>
      <button
        type="button"
        className="d"
        disabled={offline}
        title={offline ? "You're offline. Removing comes back when you reconnect." : undefined}
        onClick={onRemove}
      >
        Remove
      </button>
      <button type="button" aria-label="Clear selection" onClick={onClear}>
        ✕
      </button>
    </div>
  );
}
