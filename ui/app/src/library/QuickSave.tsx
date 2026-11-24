import { Button, Dialog, Kbd, Notice } from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type SavedItemSummary } from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import { explain } from "../sync";
import { Icon } from "../reader/icons";
import { libraryChanged } from "./changed";
import { Spinner } from "../loading";

const looksLikeLink = (s: string) => /^https?:\/\/\S+\.\S+/i.test(s.trim());
const sameLink = (a: string, b: string) =>
  a.trim().replace(/\/$/, "") === b.trim().replace(/\/$/, "");

/**
 * Save a link to the Library from anywhere (⌘⇧L or the palette): a small dialog, with the link
 * from the clipboard filled in when there is one. Saves a link already saved as an update.
 * Starts the library on this device if there is none, so there is nothing to set up first.
 */
export function QuickSave({ bridge }: { bridge: Bridge }) {
  const [open, setOpen] = useState(false);
  const [url, setUrl] = useState("");
  const [note, setNote] = useState("");
  const [saved, setSaved] = useState<SavedItemSummary[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState("");
  const input = useRef<HTMLInputElement>(null);

  useCommands([
    {
      id: "library.quick-save",
      title: "Save link to Library…",
      keys: "$mod+Shift+l",
      run: () => {
        setOpen(true);
        setUrl("");
        setNote("");
        setError("");
        setDone("");
        void bridge.listSaved().then(setSaved, () => setSaved([]));
      },
    },
  ]);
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
      setDone(existing ? `Updated “${item.title}”.` : "Saved. Fetching a copy in the background.");
      setTimeout(close, 900);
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
      <form
        className="qs"
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          if (!busy && !done) void save();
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
            onChange={(e) => setNote(e.target.value)}
            placeholder="Why it caught your eye (optional)"
            aria-label="Note"
          />
        </div>
        {error && <Notice kind="error">{error}</Notice>}
        {done && <Notice kind="success">{done}</Notice>}
        <div className="qs-f">
          <Button onPress={close}>Cancel</Button>
          <Button variant="primary" type="submit" disabled={busy || !url.trim() || !!done}>
            {busy ? (
              <>
                <Spinner />
                Saving…
              </>
            ) : (
              <>
                {existing ? "Update" : "Save"} <Kbd>↵</Kbd>
              </>
            )}
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
