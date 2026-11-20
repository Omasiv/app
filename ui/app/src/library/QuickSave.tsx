import { useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type SavedItemSummary } from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import { explain } from "../sync";

const looksLikeLink = (s: string) => /^https?:\/\/\S+\.\S+/i.test(s.trim());
const sameLink = (a: string, b: string) => a.trim().replace(/\/$/, "") === b.trim().replace(/\/$/, "");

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
      id: "library.quick-save", title: "Save link to Library…", keys: "$mod+Shift+l",
      run: () => {
        setOpen(true);
        setUrl("");
        setNote("");
        setError("");
        setDone("");
        void navigator.clipboard?.readText?.().then((t) => looksLikeLink(t) && setUrl(t.trim()), () => {});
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
      setError("That doesn't look like a link. Links start with https://");
      return;
    }
    setBusy(true);
    setError("");
    try {
      if (!(await bridge.getLibrary()).set) await bridge.createLibrary();
      const item = await bridge.saveItem({ url: url.trim(), note: note.trim() || undefined });
      setDone(`${existing ? "Updated" : "Saved"} “${item.title}”.`);
      setTimeout(close, 900);
    } catch (e) {
      setError(explain(e, "Saving a link") || errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="lib-scrim qs-scrim" onMouseDown={(e) => e.target === e.currentTarget && close()}>
      <form
        role="dialog" aria-label="Save link to Library" className="lib-dialog qs" noValidate
        onKeyDown={(e) => e.key === "Escape" && close()} onSubmit={(e) => { e.preventDefault(); if (!busy && !done) void save(); }}
      >
        <b>Save link to Library</b>
        <label className="qs-f">
          <span className="lib-vh">Link</span>
          <input ref={input} type="url" value={url} onChange={(e) => { setUrl(e.target.value); setError(""); }} placeholder="https://" spellCheck={false} aria-invalid={!!error} />
        </label>
        <label className="qs-f">
          <span className="lib-vh">Note (optional)</span>
          <input value={note} onChange={(e) => setNote(e.target.value)} placeholder="Note (optional)" />
        </label>
        {existing && <p className="pr-muted qs-hint">Already saved, this updates it.</p>}
        {error && <p role="alert" className="lib-msg err">{error}</p>}
        {done && <p role="status" className="lib-msg ok">{done}</p>}
        <div className="lib-row-btns end">
          <button type="button" className="lib-btn" onClick={close}>Cancel</button>
          <button type="submit" className="lib-btn primary" disabled={busy || !url.trim() || !!done}>{busy ? "Saving…" : existing ? "Update" : "Save"}</button>
        </div>
      </form>
    </div>
  );
}
