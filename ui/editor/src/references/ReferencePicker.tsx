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

const mac = typeof navigator !== "undefined" && /Mac|iPhone|iPad/.test(navigator.platform);
const MOD = mac ? "⌘" : "Ctrl";

const Kbd = ({ children }: { children: string }) => <kbd className="pe-refs-kbd">{children}</kbd>;

const Ic = ({ d }: { d: string }) => (
  <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
    <path d={d} />
  </svg>
);
const LINK =
  "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1";
const QUOTE = "M7 7h4v4c0 3-2 5-4 6M15 7h4v4c0 3-2 5-4 6";
const TALK = "M4 5h16v11H9l-5 4z";
const BACK = "M15 6l-6 6 6 6";

/**
 * Picks a saved item and inserts a link to it or a quote from it.
 *
 * Keys, in the list: ↑↓ move, Enter links, ⇧Enter links the discussion, Tab (or MOD+Enter) opens
 * the quote view. In the quote view: ↑↓ move through the highlights, Enter quotes one, MOD+Enter
 * quotes the text selected in the copy, Esc goes back. Esc in the list closes.
 */
export function ReferencePicker({ source, onInsert, onClose }: ReferencePickerProps) {
  const [items, setItems] = useState<Reference[] | null>(null);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  // The quote view's item and its saved copy (null while it loads).
  const [quoting, setQuoting] = useState<Reference | null>(null);
  const [copy, setCopy] = useState<{ text: string; highlights: string[] } | null>(null);
  const [hl, setHl] = useState(0);
  const copyRef = useRef<HTMLTextAreaElement>(null);
  const searchRef = useRef<HTMLInputElement>(null);
  const box = useRef<HTMLDivElement>(null);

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

  const q = query.trim().toLowerCase();
  const shown = (items ?? []).filter((r) => !q || matches(r, q));
  const current = shown[Math.min(active, shown.length - 1)] ?? null;

  const openQuote = async (r: Reference) => {
    setQuoting(r);
    setCopy(null);
    setHl(0);
    setError("");
    try {
      setCopy(await source.copy(r.id));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };
  const back = () => {
    setQuoting(null);
    setCopy(null);
    setError("");
    searchRef.current?.focus();
  };
  const quoteSelection = () => {
    const el = copyRef.current;
    if (!el || !quoting) return;
    const sel = el.value.slice(el.selectionStart, el.selectionEnd);
    if (sel.trim()) onInsert(formatQuote(sel, quoting));
  };

  // Focus stays on the search box in the list and on the panel in the quote view, so every key
  // lands here.
  useEffect(() => {
    if (quoting) box.current?.focus();
  }, [quoting]);

  const onKey = (e: React.KeyboardEvent) => {
    const inCopy = e.target === copyRef.current;
    const mod = e.metaKey || e.ctrlKey;
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      if (quoting) back();
      else onClose();
      return;
    }
    if (!quoting) {
      const n = shown.length;
      if ((e.key === "ArrowDown" || e.key === "ArrowUp") && n) {
        e.preventDefault();
        setActive((i) => (Math.min(i, n - 1) + (e.key === "ArrowDown" ? 1 : n - 1)) % n);
      } else if (e.key === "Enter" && current) {
        e.preventDefault();
        if (mod) void openQuote(current);
        else if (e.shiftKey && current.discussion) onInsert(formatLink(current, true));
        else onInsert(formatLink(current, false));
      } else if (e.key === "Tab" && !e.shiftKey && current && e.target === searchRef.current) {
        e.preventDefault();
        void openQuote(current);
      }
      return;
    }
    const hs = copy?.highlights ?? [];
    if (e.key === "Enter" && mod) {
      e.preventDefault();
      quoteSelection();
    } else if (inCopy) {
      return; // arrows and Enter move and select inside the copy
    } else if ((e.key === "ArrowDown" || e.key === "ArrowUp") && hs.length) {
      e.preventDefault();
      setHl((i) => (i + (e.key === "ArrowDown" ? 1 : hs.length - 1)) % hs.length);
    } else if (e.key === "Enter" && hs[hl] && quoting) {
      e.preventDefault();
      onInsert(formatQuote(hs[hl]!, quoting));
    } else if (e.key === "ArrowLeft") {
      e.preventDefault();
      back();
    }
  };

  return (
    <div
      className="pe-refs-backdrop"
      onMouseDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <div
        ref={box}
        className="pe-refs"
        role="dialog"
        aria-label="Reference a saved item"
        tabIndex={-1}
        onKeyDown={onKey}
      >
        {!quoting ? (
          <>
            <div className="pe-refs-head">
              <Ic d="M16 16l4 4M17.5 11a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0" />
              <input
                ref={searchRef}
                type="search"
                aria-label="Search saved items"
                placeholder="Search saved items"
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setActive(0);
                }}
                autoFocus
              />
              <button type="button" className="pe-refs-close" onClick={onClose}>
                Close
              </button>
            </div>
            {error && (
              <p className="pe-refs-note" role="alert">
                {error}
              </p>
            )}
            {items === null && !error && <p className="pe-refs-note">Loading…</p>}
            {items !== null && shown.length === 0 && (
              <p className="pe-refs-note">No saved items{q ? " match" : " yet"}.</p>
            )}
            <ul className="pe-refs-list" role="listbox" aria-label="Saved items">
              {shown.map((r, i) => (
                <li key={r.id}>
                  <button
                    type="button"
                    role="option"
                    aria-selected={r === current}
                    aria-pressed={r === current}
                    tabIndex={-1}
                    className="pe-refs-row"
                    data-active={r === current ? "" : undefined}
                    ref={(el) => {
                      if (r === current) el?.scrollIntoView?.({ block: "nearest" });
                    }}
                    onMouseMove={() => i !== active && setActive(i)}
                    onClick={() => {
                      setActive(i);
                      searchRef.current?.focus();
                    }}
                  >
                    <span>{r.title}</span> <small>{r.site}</small>
                  </button>
                </li>
              ))}
            </ul>
            {current && (
              <div className="pe-refs-actions">
                <button
                  type="button"
                  className="pe-refs-act primary"
                  aria-label="Insert link"
                  aria-keyshortcuts="Enter"
                  onClick={() => onInsert(formatLink(current, false))}
                >
                  <Ic d={LINK} />
                  <span>Insert link</span>
                  <Kbd>↵</Kbd>
                </button>
                {current.discussion && (
                  <button
                    type="button"
                    className="pe-refs-act"
                    aria-label="Link discussion"
                    aria-keyshortcuts="Shift+Enter"
                    onClick={() => onInsert(formatLink(current, true))}
                  >
                    <Ic d={TALK} />
                    <span>Link discussion</span>
                    <Kbd>⇧↵</Kbd>
                  </button>
                )}
                <button
                  type="button"
                  className="pe-refs-act"
                  aria-label="Quote"
                  aria-keyshortcuts="Tab"
                  onClick={() => void openQuote(current)}
                >
                  <Ic d={QUOTE} />
                  <span>Quote from it…</span>
                  <Kbd>Tab</Kbd>
                </button>
                <span className="pe-refs-hint">
                  <Kbd>↑↓</Kbd> move <Kbd>esc</Kbd> close
                </span>
              </div>
            )}
          </>
        ) : (
          <>
            <div className="pe-refs-head">
              <button
                type="button"
                className="pe-refs-back"
                aria-label="Back to saved items"
                onClick={back}
              >
                <Ic d={BACK} />
              </button>
              <div className="pe-refs-title">
                <span>{quoting.title}</span>
                <small>{quoting.site}</small>
              </div>
              <button type="button" className="pe-refs-close" onClick={onClose}>
                Close
              </button>
            </div>
            {error && (
              <p className="pe-refs-note" role="alert">
                {error}
              </p>
            )}
            {copy === null && !error && <p className="pe-refs-note">Loading the saved copy…</p>}
            {copy && (
              <div className="pe-refs-quote">
                {copy.highlights.length > 0 && (
                  <>
                    <h4>Highlights</h4>
                    <ul>
                      {copy.highlights.map((h, i) => (
                        <li key={i}>
                          <button
                            type="button"
                            tabIndex={-1}
                            data-active={i === hl ? "" : undefined}
                            aria-label={`Quote highlight: ${h}`}
                            ref={(el) => {
                              if (i === hl) el?.scrollIntoView?.({ block: "nearest" });
                            }}
                            onMouseMove={() => i !== hl && setHl(i)}
                            onClick={() => onInsert(formatQuote(h, quoting))}
                          >
                            “{h}”
                          </button>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
                {copy.text ? (
                  <>
                    <h4>Or select from the saved copy</h4>
                    <textarea
                      ref={copyRef}
                      aria-label="Saved copy"
                      readOnly
                      value={copy.text}
                      rows={10}
                    />
                  </>
                ) : (
                  <p className="pe-refs-note">No saved copy</p>
                )}
              </div>
            )}
            <div className="pe-refs-actions">
              {copy?.text && (
                <button
                  type="button"
                  className="pe-refs-act primary"
                  aria-label="Quote selection"
                  aria-keyshortcuts="Meta+Enter Control+Enter"
                  onClick={quoteSelection}
                >
                  <Ic d={QUOTE} />
                  <span>Quote selection</span>
                  <Kbd>{`${MOD}↵`}</Kbd>
                </button>
              )}
              <button
                type="button"
                className="pe-refs-act"
                onClick={() => onInsert(formatLink(quoting, false))}
              >
                <Ic d={LINK} />
                <span>Insert link</span>
              </button>
              <span className="pe-refs-hint">
                {(copy?.highlights.length ?? 0) > 0 && (
                  <>
                    <Kbd>↑↓</Kbd> <Kbd>↵</Kbd> quote{" "}
                  </>
                )}
                <Kbd>esc</Kbd> back
              </span>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
