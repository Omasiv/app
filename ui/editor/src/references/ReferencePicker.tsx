import { useEffect, useRef, useState } from "react";
import { formatLink, formatQuote, type Reference, type ReferenceSource } from "./references";

export interface ReferencePickerProps {
  source: ReferenceSource;
  /** Markdown to insert at the cursor. */
  onInsert(markdown: string): void;
  onClose(): void;
}

const matches = (r: Reference, q: string) =>
  [r.title, r.site, r.note ?? "", r.url].some((s) => s.toLowerCase().includes(q));

/** Picks a saved item and inserts a link to it or a quote from it. */
export function ReferencePicker({ source, onInsert, onClose }: ReferencePickerProps) {
  const [items, setItems] = useState<Reference[] | null>(null);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [picked, setPicked] = useState<Reference | null>(null);
  const [copy, setCopy] = useState<{ text: string; highlights: string[] } | null>(null);
  const [quoting, setQuoting] = useState(false);
  const copyRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    let live = true;
    source.list().then(
      (l) => live && setItems(l),
      (e: unknown) => live && setError(e instanceof Error ? e.message : String(e)),
    );
    return () => {
      live = false;
    };
  }, [source]);

  const quote = async () => {
    if (!picked) return;
    setQuoting(true);
    setCopy(null);
    try {
      setCopy(await source.copy(picked.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const quoteSelection = () => {
    const el = copyRef.current;
    if (!el || !picked) return;
    const sel = el.value.slice(el.selectionStart, el.selectionEnd);
    if (sel.trim()) onInsert(formatQuote(sel, picked));
  };

  const q = query.trim().toLowerCase();
  const shown = (items ?? []).filter((r) => !q || matches(r, q));

  return (
    <div
      className="pe-refs"
      role="dialog"
      aria-label="Reference a saved item"
      onKeyDown={(e) => e.key === "Escape" && onClose()}
    >
      <div className="pe-refs-head">
        <input
          type="search"
          aria-label="Search saved items"
          placeholder="Search saved items"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          autoFocus
        />
        <button type="button" onClick={onClose}>
          Close
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
      {items === null && !error && <p>Loading…</p>}
      {items !== null && shown.length === 0 && <p>No saved items{q ? " match" : " yet"}.</p>}
      <ul className="pe-refs-list">
        {shown.map((r) => (
          <li key={r.id}>
            <button
              type="button"
              aria-pressed={picked?.id === r.id}
              onClick={() => {
                setPicked(r);
                setQuoting(false);
                setCopy(null);
              }}
            >
              <span>{r.title}</span> <small>{r.site}</small>
            </button>
          </li>
        ))}
      </ul>
      {picked && (
        <div className="pe-refs-actions">
          <button type="button" onClick={() => onInsert(formatLink(picked, false))}>
            Insert link
          </button>
          {picked.discussion && (
            <button type="button" onClick={() => onInsert(formatLink(picked, true))}>
              Link discussion
            </button>
          )}
          <button type="button" onClick={quote}>
            Quote
          </button>
        </div>
      )}
      {picked && quoting && copy === null && !error && <p>Loading the saved copy…</p>}
      {picked && quoting && copy && (
        <div className="pe-refs-quote">
          {copy.highlights.length > 0 && (
            <ul>
              {copy.highlights.map((h, i) => (
                <li key={i}>
                  <button
                    type="button"
                    aria-label={`Quote highlight: ${h}`}
                    onClick={() => onInsert(formatQuote(h, picked))}
                  >
                    “{h}”
                  </button>
                </li>
              ))}
            </ul>
          )}
          {copy.text ? (
            <>
              <textarea
                ref={copyRef}
                aria-label="Saved copy"
                readOnly
                value={copy.text}
                rows={12}
              />
              <button type="button" onClick={quoteSelection}>
                Quote selection
              </button>
            </>
          ) : (
            <p>No saved copy</p>
          )}
        </div>
      )}
    </div>
  );
}
