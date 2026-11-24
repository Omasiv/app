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
 * Save a link to the Library from anywhere (⌘⇧L or the palette): a small popover, with the link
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

  if (!open) return null;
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
    <div className="qs-scrim" onMouseDown={(e) => e.target === e.currentTarget && close()}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="qs-title"
        className="qs"
        noValidate
        onKeyDown={(e) => e.key === "Escape" && close()}
        onSubmit={(e) => {
          e.preventDefault();
          if (!busy && !done) void save();
        }}
      >
        <div className="qs-h">
          <Icon name="star" />
          <b id="qs-title">Save to Library</b>
          <kbd>⌘⇧L</kbd>
        </div>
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
          <p className="ctl-msg warn">
            <Icon name="warn" />
            Already saved{savedOn ? ` on ${savedOn}` : ""}. This updates it.
          </p>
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
        {error && (
          <p role="alert" className="ctl-msg err">
            <Icon name="warn" />
            {error}
          </p>
        )}
        {done && (
          <p role="status" className="ctl-msg ok">
            <Icon name="check" />
            {done}
          </p>
        )}
        <div className="qs-f">
          <span className="ctl-muted grow">esc to close</span>
          <button type="button" className="ctl-btn" onClick={close}>
            Cancel
          </button>
          {busy ? (
            <button type="button" className="ctl-cta off" disabled>
              <Spinner />
              Saving…
            </button>
          ) : (
            <button type="submit" className="ctl-cta" disabled={!url.trim() || !!done}>
              {existing ? "Update" : "Save"} <kbd>↵</kbd>
            </button>
          )}
        </div>
      </form>
    </div>
  );
}
