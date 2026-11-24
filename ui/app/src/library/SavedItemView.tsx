import { useEffect, useRef, useState } from "react";
import { Preview } from "@pressroom/editor";
import { useCommands } from "@pressroom/commands";
import { errorText, type Bridge, type SavedItem } from "@pressroom/bridge";
import { CopyBadge, HnMarker, whenText } from "./badges";
import { asQuote, markText } from "./copyText";
import { libraryChanged } from "./changed";
import { Spinner } from "../loading";

export interface SavedItemViewProps {
  bridge: Bridge;
  item: SavedItem;
  onChange(item: SavedItem): void;
  onDeleted(): void;
  onOpenUrl(url: string): void;
}

/** One saved item: its links, note, highlights and saved copy. */
export function SavedItemView({
  bridge,
  item,
  onChange,
  onDeleted,
  onOpenUrl,
}: SavedItemViewProps) {
  const copyRef = useRef<HTMLDivElement>(null);
  const [selection, setSelection] = useState<{ text: string; x: number; y: number } | null>(null);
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

  // Tint the saved highlights in the rendered copy. Preview replaces its markup when the copy changes, so this runs again then.
  const hlKey = item.highlightList.map((h) => h.text).join("\u0000");
  useEffect(() => {
    const box = copyRef.current;
    if (!box) return;
    box
      .querySelectorAll("mark.lib-mark")
      .forEach((m) => m.replaceWith(...Array.from(m.childNodes)));
    box.normalize();
    for (const h of item.highlightList) markText(box, h.text);
  }, [item.copyText, hlKey]); // eslint-disable-line react-hooks/exhaustive-deps

  const readSelection = () => {
    const box = copyRef.current;
    const sel = window.getSelection();
    if (!box || !sel || sel.rangeCount === 0 || sel.isCollapsed) return setSelection(null);
    const range = sel.getRangeAt(0);
    const text = sel.toString().trim();
    if (!text || !box.contains(range.commonAncestorContainer)) return setSelection(null);
    const r = range.getBoundingClientRect();
    const b = box.getBoundingClientRect();
    setSelection({ text, x: Math.max(0, r.left - b.left), y: Math.max(0, r.top - b.top - 40) });
  };

  const addHighlight = () => {
    const text = selection?.text ?? window.getSelection()?.toString().trim() ?? "";
    if (!text) {
      setError("Select some text in the copy first.");
      return;
    }
    void run(async () => {
      const highlights = [...item.highlightList, { text, added: new Date().toISOString() }];
      onChange(await bridge.updateSaved(item.id, { highlights }));
      window.getSelection()?.removeAllRanges();
      setSelection(null);
    });
  };

  const copyAsQuote = () => {
    if (!selection) return;
    void navigator.clipboard
      ?.writeText(asQuote(selection.text, item.title, item.url))
      .catch(() => {});
    setSelection(null);
  };

  useCommands([
    {
      id: "library.highlight",
      title: "Add highlight",
      keys: "$mod+e",
      enabled: !!selection,
      run: addHighlight,
    },
  ]);

  const removeHighlight = (i: number) =>
    void run(async () =>
      onChange(
        await bridge.updateSaved(item.id, {
          highlights: item.highlightList.filter((_, j) => j !== i),
        }),
      ),
    );

  return (
    <article aria-labelledby="pr-saved-title" className="lib-item">
      <header className="lib-dh">
        <h2 id="pr-saved-title">{item.title}</h2>
        <p className="lib-meta">
          <span>{item.site || item.url}</span> <HnMarker item={item} />{" "}
          <span>· saved {whenText(item.saved)}</span> <CopyBadge copy={item.copy} />
        </p>
        <p className="lib-links">
          {!askHn && (
            <button type="button" className="lib-lk" onClick={() => onOpenUrl(item.url)}>
              Open article ↗
            </button>
          )}
          {item.discussion && (
            <button type="button" className="lib-lk hnl" onClick={() => onOpenUrl(item.discussion)}>
              Open HN discussion ↗
            </button>
          )}
          <span className="lib-url-text">
            {(item.discussion || item.url).replace(/^https?:\/\//, "")}
          </span>
        </p>
      </header>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}

      <section className="lib-sect">
        <h3>Note</h3>
        <textarea
          aria-label="Note"
          className="lib-ta"
          rows={2}
          value={note}
          placeholder="Why it caught your eye"
          onChange={(e) => setNote(e.target.value)}
          onBlur={saveNote}
        />
      </section>

      <section className="lib-sect">
        <h3>Highlights · {item.highlightList.length}</h3>
        {item.highlightList.length === 0 ? (
          <p className="pr-muted">
            {item.copy === "none"
              ? "Highlights come from the saved copy, so there are none to add yet."
              : "Select text in the copy to add one."}
          </p>
        ) : (
          <ul aria-label="Highlights" className="lib-hls">
            {item.highlightList.map((h, i) => (
              <li key={i} className="lib-hl">
                <q>“{h.text}”</q>
                {h.note && <p className="lib-hl-note">{h.note}</p>}
                <button
                  type="button"
                  className="lib-x"
                  disabled={busy}
                  onClick={() => removeHighlight(i)}
                  aria-label={`Remove highlight ${i + 1}`}
                >
                  ×
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="lib-sect">
        <div className="lib-copyhead">
          <h3>
            Saved copy <CopyBadge copy={item.copy} />
          </h3>
          {!pasting && (
            <span className="lib-ghosts">
              <button
                type="button"
                className="lib-ghost"
                disabled={busy || refetching}
                onClick={() => setPasting(true)}
              >
                Paste copy
              </button>
              <button
                type="button"
                className="lib-ghost"
                disabled={busy || refetching}
                onClick={() => void refetch()}
              >
                Refetch
              </button>
            </span>
          )}
        </div>
        {refetching && (
          <p role="status" className="lib-notice info">
            <Spinner />
            <span>
              <b>Fetching a fresh copy…</b> The current copy stays until the new one arrives.
            </span>
          </p>
        )}
        {refetchError && !refetching && (
          <p role="alert" className="lib-notice warn">
            <span>
              <b>Refetch failed:</b> {refetchError}
              {item.copy !== "none" && " Your earlier copy is kept."}
            </span>
            <button type="button" className="lib-btn" onClick={() => void refetch()}>
              Try again
            </button>
          </p>
        )}
        {item.copy === "pasted" && !pasting && (
          <p className="pr-muted">
            You pasted this copy. Refetch replaces it with the site's version.
          </p>
        )}
        {item.copy === "none" ? (
          <p className="lib-notice warn">
            <span>
              <b>No saved copy.</b>
              {item.copyError ? ` ${item.copyError}.` : ""} The link is saved, so you can still
              reference it. Paste the text yourself, or try again later.
            </span>
          </p>
        ) : (
          <>
            <div className="lib-copywrap">
              {selection && (
                <div
                  className="lib-hpop"
                  role="toolbar"
                  aria-label="Selection"
                  style={{ left: selection.x, top: selection.y }}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  <button type="button" className="go" disabled={busy} onClick={addHighlight}>
                    + Add highlight <kbd>⌘E</kbd>
                  </button>
                  <button type="button" onClick={copyAsQuote}>
                    Copy as quote
                  </button>
                </div>
              )}
              <div
                ref={copyRef}
                role="region"
                aria-label="Saved copy"
                className={`lib-copy${refetching ? " dim" : ""}`}
                onMouseUp={readSelection}
                onKeyUp={readSelection}
              >
                <Preview source={item.copyText} onLink={onOpenUrl} />
              </div>
            </div>
          </>
        )}

        {pasting ? (
          <div className="lib-paste">
            <label className="pr-field">
              <span>Pasted copy</span>
              <textarea
                value={pasted}
                onChange={(e) => setPasted(e.target.value)}
                rows={8}
                className="lib-ta mono"
                placeholder="Markdown or plain text both work."
              />
            </label>
            <div className="lib-row-btns end">
              <button
                type="button"
                className="lib-btn"
                onClick={() => setPasting(false)}
                disabled={busy}
              >
                Cancel
              </button>
              <button
                type="button"
                className="lib-btn primary"
                disabled={busy || !pasted.trim()}
                onClick={() =>
                  void run(async () => {
                    onChange(await bridge.updateSaved(item.id, { copyText: pasted }));
                    setPasting(false);
                    setPasted("");
                  })
                }
              >
                Save copy
              </button>
            </div>
          </div>
        ) : null}
      </section>

      <footer className="lib-dfoot">
        <button
          type="button"
          className="lib-btn danger"
          disabled={busy}
          onClick={() => setConfirmDelete(true)}
        >
          Delete
        </button>
      </footer>
      {confirmDelete && (
        <div className="lib-scrim">
          <div
            role="alertdialog"
            aria-labelledby="pr-del-saved"
            className="lib-dialog"
            onKeyDown={(e) => e.key === "Escape" && setConfirmDelete(false)}
          >
            <b id="pr-del-saved">Delete “{item.title}”?</b>
            <span className="pr-muted">
              This removes its note, highlights and saved copy from your library on every device.
              Posts that already link to it keep their links.
            </span>
            <div className="lib-row-btns end">
              <button
                type="button"
                className="lib-btn"
                autoFocus
                onClick={() => setConfirmDelete(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="lib-btn danger-fill"
                onClick={() => {
                  setConfirmDelete(false);
                  void run(async () => {
                    await bridge.deleteSaved(item.id);
                    libraryChanged();
                    onDeleted();
                  });
                }}
              >
                Delete
              </button>
            </div>
          </div>
        </div>
      )}
    </article>
  );
}
