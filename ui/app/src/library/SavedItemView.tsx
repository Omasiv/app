import { ActionBar, Button, Dialog, IconButton, Kbd, Notice, toast } from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import { Preview } from "@pressroom/editor";
import { useCommands } from "@pressroom/commands";
import { errorText, type Bridge, type SavedItem } from "@pressroom/bridge";
import { CopyBadge, HnMarker, whenText } from "./badges";
import { asQuote, markText } from "./copyText";
import { libraryChanged } from "./changed";
import { Spinner } from "../loading";
import { Icon } from "../reader/icons";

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
  const [quoting, setQuoting] = useState(false);
  const [quote, setQuote] = useState("");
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
          <span>· saved {whenText(item.saved)}</span>
        </p>
        <p className="lib-links">
          {!askHn && (
            <IconButton label="Open article" onPress={() => onOpenUrl(item.url)}>
              <Icon name="open" />
            </IconButton>
          )}
          {item.discussion && (
            <IconButton
              label="Open the Hacker News discussion"
              onPress={() => onOpenUrl(item.discussion)}
            >
              <Icon name="comment" />
            </IconButton>
          )}
          <span className="lib-url-text">
            {(item.discussion || item.url).replace(/^https?:\/\//, "")}
          </span>
          <IconButton
            danger
            label="Delete this saved item"
            disabled={busy}
            onPress={() => setConfirmDelete(true)}
          >
            <Icon name="trash" />
          </IconButton>
        </p>
      </header>
      {error && <Notice kind="error">{error}</Notice>}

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
        <div className="lib-copyhead">
          <h3>Quotes · {item.highlightList.length}</h3>
          {!quoting && (
            <span className="lib-ghosts">
              <IconButton label="Add a quote by hand" onPress={() => setQuoting(true)}>
                <Icon name="plus" />
              </IconButton>
            </span>
          )}
        </div>
        {quoting && (
          <form
            className="lib-addq"
            onSubmit={(e) => {
              e.preventDefault();
              const text = quote.trim();
              if (!text) return;
              void run(async () => {
                const highlights = [
                  ...item.highlightList,
                  { text, added: new Date().toISOString() },
                ];
                onChange(await bridge.updateSaved(item.id, { highlights }));
                setQuote("");
                setQuoting(false);
              });
            }}
          >
            <textarea
              aria-label="New quote"
              className="lib-ta"
              rows={3}
              autoFocus
              value={quote}
              placeholder="Type or paste a quote"
              onChange={(e) => setQuote(e.target.value)}
            />
            <div className="lib-row-btns end">
              <Button
                disabled={busy}
                onPress={() => {
                  setQuoting(false);
                  setQuote("");
                }}
              >
                Cancel
              </Button>
              <Button variant="primary" type="submit" disabled={busy || !quote.trim()}>
                Add quote
              </Button>
            </div>
          </form>
        )}
        {item.highlightList.length === 0 ? (
          !quoting && (
            <p className="pr-muted">
              {item.copy === "none"
                ? "Add one by hand, or paste the copy first and select text in it."
                : "Select text in the copy below, or add one by hand."}
            </p>
          )
        ) : (
          <ul aria-label="Quotes" className="lib-hls">
            {item.highlightList.map((h, i) => (
              <li key={i} className="lib-hl">
                <q>“{h.text}”</q>
                {h.note && <p className="lib-hl-note">{h.note}</p>}
                <span className="lib-hl-acts">
                  <IconButton
                    size="small"
                    label={`Copy quote ${i + 1} with its source`}
                    onPress={() => {
                      void navigator.clipboard
                        ?.writeText(asQuote(h.text, item.title, item.url))
                        .catch(() => {});
                      toast({ title: "Quote copied" });
                    }}
                  >
                    <Icon name="copy" />
                  </IconButton>
                  <IconButton
                    size="small"
                    danger
                    label={`Remove quote ${i + 1}`}
                    disabled={busy}
                    onPress={() => removeHighlight(i)}
                  >
                    <Icon name="trash" />
                  </IconButton>
                </span>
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
              <IconButton
                label="Paste the copy yourself"
                disabled={busy || refetching}
                onPress={() => setPasting(true)}
              >
                <Icon name="paste" />
              </IconButton>
              <IconButton
                label="Fetch a fresh copy from the site"
                disabled={busy || refetching}
                onPress={() => void refetch()}
              >
                <Icon name="refresh" />
              </IconButton>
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
            <Button onPress={() => void refetch()}>Try again</Button>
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
                // Pressing a button keeps the text selected (no mousedown focus change).
                <div onMouseDown={(e) => e.preventDefault()}>
                  <ActionBar label="Selection" at={{ x: selection.x, y: selection.y }}>
                    <Button size="small" variant="primary" disabled={busy} onPress={addHighlight}>
                      + Add highlight <Kbd>⌘E</Kbd>
                    </Button>
                    <Button size="small" onPress={copyAsQuote}>
                      Copy as quote
                    </Button>
                  </ActionBar>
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
              <Button disabled={busy} onPress={() => setPasting(false)}>
                Cancel
              </Button>
              <Button
                variant="primary"
                disabled={busy || !pasted.trim()}
                onPress={() =>
                  void run(async () => {
                    onChange(await bridge.updateSaved(item.id, { copyText: pasted }));
                    setPasting(false);
                    setPasted("");
                  })
                }
              >
                Save copy
              </Button>
            </div>
          </div>
        ) : null}
      </section>

      {confirmDelete && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setConfirmDelete(false)}
          title={`Delete “${item.title}”?`}
          description="This removes its note, highlights and saved copy from your library on every device. Posts that already link to it keep their links."
          actions={
            <>
              <Button onPress={() => setConfirmDelete(false)}>Cancel</Button>
              <Button
                variant="danger"
                onPress={() => {
                  setConfirmDelete(false);
                  void run(async () => {
                    await bridge.deleteSaved(item.id);
                    libraryChanged();
                    onDeleted();
                  });
                }}
              >
                Delete
              </Button>
            </>
          }
        />
      )}
    </article>
  );
}
