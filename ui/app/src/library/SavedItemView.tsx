import { useRef, useState } from "react";
import { errorText, type Bridge, type SavedItem } from "@pressroom/bridge";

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
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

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
    <article aria-labelledby="pr-saved-title" className="pr-saved">
      <h2 id="pr-saved-title">{item.title}</h2>
      <p className="pr-row">
        <button type="button" className="pr-link" onClick={() => onOpenUrl(item.url)}>{item.site || item.url}</button>
        {item.discussion && <button type="button" className="pr-link" onClick={() => onOpenUrl(item.discussion)}>Discussion</button>}
      </p>
      {item.note && <p className="pr-muted">{item.note}</p>}
      {error && <p role="alert" className="pr-error">{error}</p>}

      {item.highlightList.length > 0 && (
        <>
          <h3>Highlights</h3>
          <ul aria-label="Highlights">
            {item.highlightList.map((h, i) => (
              <li key={i}>
                <span>“{h.text}”</span>{" "}
                <button type="button" disabled={busy} onClick={() => removeHighlight(i)} aria-label={`Remove highlight ${i + 1}`}>Remove</button>
              </li>
            ))}
          </ul>
        </>
      )}

      <h3>Saved copy</h3>
      {item.copy === "none" ? (
        <p className="pr-muted">No saved copy{item.copyError ? `: ${item.copyError}` : "."}</p>
      ) : (
        <>
          <textarea ref={copyRef} aria-label="Saved copy" readOnly value={item.copyText} rows={16} className="pr-copy" />
          <button type="button" disabled={busy} onClick={addHighlight}>Add highlight</button>
        </>
      )}

      {pasting ? (
        <div className="pr-card">
          <label className="pr-field">
            <span>Pasted copy</span>
            <textarea value={pasted} onChange={(e) => setPasted(e.target.value)} rows={8} />
          </label>
          <div className="pr-row">
            <button type="button" onClick={() => setPasting(false)} disabled={busy}>Cancel</button>
            <button
              type="button" className="pr-primary" disabled={busy || !pasted.trim()}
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
        <div className="pr-row">
          <button type="button" disabled={busy} onClick={() => setPasting(true)}>Paste copy</button>
          <button type="button" disabled={busy} onClick={() => void run(async () => onChange(await bridge.refetchCopy(item.id)))}>Refetch</button>
          <button
            type="button" className="pr-danger" disabled={busy}
            onClick={() => setConfirmDelete(true)}
          >
            Delete
          </button>
        </div>
      )}
      {confirmDelete && (
        <div role="alertdialog" aria-labelledby="pr-del-saved" className="pr-dialog" onKeyDown={(e) => e.key === "Escape" && setConfirmDelete(false)}>
          <p id="pr-del-saved">Delete “{item.title}” from your library?</p>
          <button type="button" autoFocus onClick={() => setConfirmDelete(false)}>Cancel</button>
          <button type="button" className="pr-danger" onClick={() => {
            setConfirmDelete(false);
            void run(async () => {
              await bridge.deleteSaved(item.id);
              onDeleted();
            });
          }}>Delete</button>
        </div>
      )}
    </article>
  );
}
