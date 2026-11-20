import { useRef, useState } from "react";
import { errorText, type Bridge, type SavedItem } from "@pressroom/bridge";
import { CopyBadge, HnMarker, whenText } from "./badges";

export interface SavedItemViewProps {
  bridge: Bridge;
  item: SavedItem;
  onChange(item: SavedItem): void;
  onDeleted(): void;
  onOpenUrl(url: string): void;
}

/** One saved item: its links, note, highlights and saved copy. */
export function SavedItemView({ bridge, item, onChange, onDeleted, onOpenUrl }: SavedItemViewProps) {
  const copyRef = useRef<HTMLTextAreaElement>(null);
  const [pasting, setPasting] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [pasted, setPasted] = useState("");
  const [note, setNote] = useState(item.note);
  const [busy, setBusy] = useState(false);
  const [refetching, setRefetching] = useState(false);
  const [refetchError, setRefetchError] = useState("");
  const [error, setError] = useState("");
  // An Ask HN post is its own discussion: there is no separate article to open.
  const askHn = !!item.discussion && item.discussion === item.url;

  const run = async (fn: () => Promise<void>) => {
    setError("");
    setBusy(true);
    try {
      await fn();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  const refetch = async () => {
    setRefetchError("");
    setRefetching(true);
    try {
      onChange(await bridge.refetchCopy(item.id));
    } catch (e) {
      setRefetchError(errorText(e));
    } finally {
      setRefetching(false);
    }
  };

  const saveNote = () => {
    if (note.trim() === item.note) return;
    void run(async () => onChange(await bridge.updateSaved(item.id, { note: note.trim() })));
  };

  const addHighlight = () => {
    const el = copyRef.current;
    if (!el) return;
    const text = el.value.slice(el.selectionStart, el.selectionEnd).trim();
    if (!text) {
      setError("Select some text in the copy first.");
      return;
    }
    void run(async () => {
      const highlights = [...item.highlightList, { text, added: new Date().toISOString() }];
      onChange(await bridge.updateSaved(item.id, { highlights }));
    });
  };

  const removeHighlight = (i: number) =>
    void run(async () => onChange(await bridge.updateSaved(item.id, { highlights: item.highlightList.filter((_, j) => j !== i) })));

  return (
    <article aria-labelledby="pr-saved-title" className="lib-item">
      <header className="lib-dh">
        <h2 id="pr-saved-title">{item.title}</h2>
        <p className="lib-meta">
          <span>{item.site || item.url}</span> <HnMarker item={item} /> <span>· saved {whenText(item.saved)}</span> <CopyBadge copy={item.copy} />
        </p>
        <p className="lib-links">
          {!askHn && <button type="button" className="lib-lk" onClick={() => onOpenUrl(item.url)}>Open article ↗</button>}
          {item.discussion && <button type="button" className="lib-lk hnl" onClick={() => onOpenUrl(item.discussion)}>Open HN discussion ↗</button>}
        </p>
      </header>
      {error && <p role="alert" className="pr-error">{error}</p>}

      <section className="lib-sect">
        <h3>Note</h3>
        <textarea aria-label="Note" className="lib-ta" rows={2} value={note} placeholder="Why it caught your eye" onChange={(e) => setNote(e.target.value)} onBlur={saveNote} />
      </section>

      <section className="lib-sect">
        <h3>Highlights · {item.highlightList.length}</h3>
        {item.highlightList.length === 0 ? (
          <p className="pr-muted">{item.copy === "none" ? "Highlights come from the saved copy, so there are none to add yet." : "Select text in the copy to add one."}</p>
        ) : (
          <ul aria-label="Highlights" className="lib-hls">
            {item.highlightList.map((h, i) => (
              <li key={i} className="lib-hl">
                <q>“{h.text}”</q>
                <button type="button" disabled={busy} onClick={() => removeHighlight(i)} aria-label={`Remove highlight ${i + 1}`}>Remove</button>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="lib-sect">
        <h3>Saved copy <CopyBadge copy={item.copy} /></h3>
        {refetching && (
          <p role="status" className="lib-notice info"><span className="lib-spin" aria-hidden="true" /><span><b>Fetching a fresh copy…</b> The current copy stays until the new one arrives.</span></p>
        )}
        {refetchError && !refetching && (
          <p role="alert" className="lib-notice warn">
            <span><b>Refetch failed:</b> {refetchError}{item.copy !== "none" && " Your earlier copy is kept."}</span>
            <button type="button" className="lib-btn" onClick={() => void refetch()}>Try again</button>
          </p>
        )}
        {item.copy === "pasted" && !pasting && <p className="pr-muted">You pasted this copy. Refetch replaces it with the site's version.</p>}
        {item.copy === "none" ? (
          <p className="lib-notice warn">
            <span><b>No saved copy.</b>{item.copyError ? ` ${item.copyError}.` : ""} The link is saved, so you can still reference it. Paste the text yourself, or try again later.</span>
          </p>
        ) : (
          <>
            <textarea ref={copyRef} aria-label="Saved copy" readOnly value={item.copyText} rows={16} className={`lib-copy${refetching ? " dim" : ""}`} />
            <div className="lib-row-btns"><button type="button" className="lib-btn" disabled={busy} onClick={addHighlight}>Add highlight</button></div>
          </>
        )}

        {pasting ? (
          <div className="lib-paste">
            <label className="pr-field">
              <span>Pasted copy</span>
              <textarea value={pasted} onChange={(e) => setPasted(e.target.value)} rows={8} className="lib-ta mono" placeholder="Markdown or plain text both work." />
            </label>
            <div className="lib-row-btns end">
              <button type="button" className="lib-btn" onClick={() => setPasting(false)} disabled={busy}>Cancel</button>
              <button
                type="button" className="lib-btn primary" disabled={busy || !pasted.trim()}
                onClick={() => void run(async () => {
                  onChange(await bridge.updateSaved(item.id, { copyText: pasted }));
                  setPasting(false);
                  setPasted("");
                })}
              >
                Save copy
              </button>
            </div>
          </div>
        ) : (
          <div className="lib-row-btns">
            <button type="button" className="lib-btn" disabled={busy || refetching} onClick={() => setPasting(true)}>Paste copy</button>
            <button type="button" className="lib-btn" disabled={busy || refetching} onClick={() => void refetch()}>Refetch</button>
          </div>
        )}
      </section>

      <footer className="lib-dfoot">
        <button type="button" className="lib-btn danger" disabled={busy} onClick={() => setConfirmDelete(true)}>Delete</button>
      </footer>
      {confirmDelete && (
        <div className="lib-scrim">
          <div role="alertdialog" aria-labelledby="pr-del-saved" className="lib-dialog" onKeyDown={(e) => e.key === "Escape" && setConfirmDelete(false)}>
            <b id="pr-del-saved">Delete “{item.title}”?</b>
            <span className="pr-muted">This removes its note, highlights and saved copy from your library on every device. Posts that already link to it keep their links.</span>
            <div className="lib-row-btns end">
              <button type="button" className="lib-btn" autoFocus onClick={() => setConfirmDelete(false)}>Cancel</button>
              <button type="button" className="lib-btn danger-fill" onClick={() => {
                setConfirmDelete(false);
                void run(async () => {
                  await bridge.deleteSaved(item.id);
                  onDeleted();
                });
              }}>Delete</button>
            </div>
          </div>
        </div>
      )}
    </article>
  );
}
