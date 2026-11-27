import { Button, Dialog, Notice } from "@pressroom/components";
import type { Bridge, MapScope, SiteSummary } from "@pressroom/bridge";
import { useEffect, useState } from "react";
import { ScopePicker } from "./ScopePicker";
import { draftOf, scopeOf, type ScopeDraft } from "./scopeDraft";
import { MAP_WORDS as W } from "./words";

export interface ScopeDialogProps {
  bridge: Bridge;
  sites: SiteSummary[];
  /** The map's scope now; the form starts from it on each open. */
  scope: MapScope;
  /** The name a seed node shows; the key when the node is not on the map. */
  titleOf(key: string): string;
  open: boolean;
  /** The map changed elsewhere: the form stays, and the dialog offers a reload. */
  stale: boolean;
  onClose(): void;
  /** Saves the scope. Resolves "" when the core took it, else why it did not. */
  onSave(scope: MapScope): Promise<string>;
  onReload(): void;
}

/** Edits what a map's discovery scans. Saving refreshes the map from the new scope. */
export function ScopeDialog({
  bridge,
  sites,
  scope,
  titleOf,
  open,
  stale,
  onClose,
  onSave,
  onReload,
}: ScopeDialogProps) {
  const [draft, setDraft] = useState<ScopeDraft>(() => draftOf(scope));
  const [seeds, setSeeds] = useState<string[]>(scope.seeds);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  // Each open starts from the map's scope as it is now.
  useEffect(() => {
    if (!open) return;
    setDraft(draftOf(scope));
    setSeeds(scope.seeds);
    setError("");
    setBusy(false);
    // Only opening resets the form; a refresh of the map must not wipe what is being edited.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  // The failure that caused the reload is the stale notice's to show, not this error's.
  const reload = () => {
    setError("");
    onReload();
  };

  const save = async () => {
    setBusy(true);
    setError("");
    const failure = await onSave(scopeOf(draft, seeds));
    if (failure === "") {
      setBusy(false);
      onClose();
      return;
    }
    // A stale map shows its own notice; anything else is shown here, and the form stays.
    setError(failure);
    setBusy(false);
  };

  return (
    <Dialog
      open={open}
      onOpenChange={(o) => !o && onClose()}
      title={W.scopeTitle}
      description={W.scopeDescription}
      width={560}
      actions={
        <>
          <Button onPress={onClose}>{W.cancel}</Button>
          <Button variant="primary" disabled={busy} onPress={() => void save()}>
            {W.saveScope}
          </Button>
        </>
      }
    >
      {open && (
        <form
          className="pr-map-form"
          onSubmit={(e) => {
            e.preventDefault();
            if (!busy) void save();
          }}
        >
          {stale ? (
            <Notice kind="warn">
              {W.staleMap} <Button onPress={reload}>{W.reloadMap}</Button>
            </Notice>
          ) : (
            error && <Notice kind="error">{error}</Notice>
          )}
          <ScopePicker bridge={bridge} sites={sites} value={draft} onChange={setDraft} />
          <div role="group" aria-label={W.seedsLabel} className="pr-map-scope">
            <p className="pr-map-label">{W.seedsLabel}</p>
            <p className="pr-map-help">{seeds.length ? W.seedsHelp : W.noSeeds}</p>
            {seeds.length > 0 && (
              <ul className="pr-map-seeds">
                {seeds.map((key) => {
                  const name = titleOf(key);
                  return (
                    <li key={key}>
                      <span>{name}</span>
                      <Button
                        size="small"
                        onPress={() => setSeeds((all) => all.filter((k) => k !== key))}
                      >
                        {W.removeSeed(name)}
                      </Button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>
        </form>
      )}
    </Dialog>
  );
}
