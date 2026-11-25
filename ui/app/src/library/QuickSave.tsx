import { Button, Dialog, Kbd, Notice } from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type SavedItem, type SavedItemSummary } from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import { explain } from "../sync";
import { Icon } from "../reader/icons";
import { libraryChanged, OPEN_QUICK_SAVE } from "./changed";
import { CopyBadge } from "./badges";
import { Spinner } from "../loading";

const looksLikeLink = (s: string) => /^https?:\/\/\S+\.\S+/i.test(s.trim());
const sameLink = (a: string, b: string) =>
  a.trim().replace(/\/$/, "") === b.trim().replace(/\/$/, "");

/**
 * Save a link to the Library from anywhere (⌘⇧L or the palette): a small dialog, with the link
 * from the clipboard filled in when there is one. Saves a link already saved as an update.
 * Starts the library on this device if there is none, so there is nothing to set up first.
 */
export function QuickSave({
  bridge,
  onOpen,
}: {
  bridge: Bridge;
  /** Show a saved item in the Library. */
  onOpen?(id: string): void;
}) {
  const [open, setOpen] = useState(false);
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [saved, setSaved] = useState<SavedItemSummary[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState<SavedItem | null>(null);
  const [updated, setUpdated] = useState(false);
  const input = useRef<HTMLInputElement>(null);

  const start = () => {
    setOpen(true);
    setUrl("");
    setNote("");
    setError("");
    setDone(null);
    void bridge.listSaved().then(setSaved, () => setSaved([]));
  };
  useCommands([
    {
      id: "library.quick-save",
      title: "Save link to Library…",
      keys: "$mod+Shift+l",
      run: start,
    },
  ]);
  useEffect(() => {
    window.addEventListener(OPEN_QUICK_SAVE, start);
    return () => window.removeEventListener(OPEN_QUICK_SAVE, start);
  }, [bridge]); // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (open) input.current?.focus();
  }, [open]);

  const existing = looksLikeLink(url) ? saved.find((x) => sameLink(x.url, url)) : undefined;
  useEffect(() => {
    if (existing && !note) setNote(existing.note);
  }, [existing?.id]); // eslint-disable-line react-hooks/exhaustive-deps

  const close = () => setOpen(false);
  const save = async () => {
    if (!looksLikeLink(url)) {
      setError("That isn't a link. Paste an address that starts with http:// or https://.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (!(await bridge.getLibrary()).set) await bridge.createLibrary();
      const item = await bridge.saveItem({ url: url.trim(), note: note.trim() || undefined });
      libraryChanged();
      setUpdated(!!existing);
      setDone(item);
    } catch (e) {
      setError(explain(e, "Saving a link") || errorText(e));
    } finally {
      setBusy(false);
    }
  };

  const savedOn = existing?.saved
    ? new Date(existing.saved).toLocaleDateString(undefined, { day: "numeric", month: "short" })
    : "";
  return (
    // The library Dialog: a scrim, Escape and a click outside close it, and focus comes back.
    <Dialog
      open={open}
      onOpenChange={(o) => !o && close()}
      title="Save to Library"
      description={
        <>
          From anywhere with <Kbd>⌘⇧L</Kbd>
        </>
      }
    >
      {done ? (
        <div className="qs">
          <div className="qs-done" role="status">
            <span className="qs-ok" aria-hidden>
              <Icon name="check" />
            </span>
            <div className="qs-done-text">
              <strong>{updated ? "Updated" : "Saved"}</strong>
              <span className="qs-done-title">{done.title}</span>
              <span className="qs-done-meta">
                {done.site || done.url}
                <CopyBadge copy={done.copy} />
                {done.copy === "fetched" && <span>Saved copy ready to read and highlight</span>}
              </span>
              {done.copy === "none" && (
                <span className="qs-done-meta">
                  {done.copyError ? `No copy: ${done.copyError}. ` : "No copy could be fetched. "}
                  The link is saved; you can paste the text later.
                </span>
              )}
            </div>
          </div>
          <div className="qs-f">
            <Button onPress={start}>Save another</Button>
            {onOpen && (
              <Button
                onPress={() => {
                  onOpen(done.id);
                  close();
                }}
              >
                Open in Library
              </Button>
            )}
            <Button variant="primary" onPress={close}>
              Done
            </Button>
          </div>
        </div>
      ) : (
        <form
          className="qs"
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            if (!busy) void save();
          }}
        >
          <div>
            <span className="ctl-flab">Link</span>
            <label className={`ctl-field${error ? " err" : ""}`}>
              <Icon name="link" />
              <input
                ref={input}
                type="url"
                value={url}
                disabled={busy}
                onChange={(e) => {
                  setUrl(e.target.value);
                  setError("");
                }}
                placeholder="Paste a link"
                spellCheck={false}
                aria-label="Link"
                aria-invalid={!!error}
              />
            </label>
          </div>
          {existing && (
            <Notice kind="warn">
              Already saved{savedOn ? ` on ${savedOn}` : ""}. This updates it.
            </Notice>
          )}
          <div>
            <span className="ctl-flab">Note</span>
            <textarea
              className="ctl-ta"
              rows={2}
              value={note}
              disabled={busy}
              onChange={(e) => setNote(e.target.value)}
              placeholder="Why it caught your eye (optional)"
              aria-label="Note"
            />
          </div>
          {error && <Notice kind="error">{error}</Notice>}
          {busy && (
            <p className="qs-progress" role="status">
              <Spinner />
              <span>
                <b>Saving the link and fetching a copy…</b> This can take a few seconds. You can
                keep working; it finishes here.
              </span>
            </p>
          )}
          <div className="qs-f">
            <Button onPress={close}>Cancel</Button>
            <Button variant="primary" type="submit" disabled={busy || !url.trim()}>
              {existing ? "Update" : "Save"} <Kbd>↵</Kbd>
            </Button>
          </div>
        </form>
      )}
    </Dialog>
  );
}
