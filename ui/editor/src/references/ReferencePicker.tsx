import { useEffect, useRef, useState } from "react";
import {
  Button,
  Dialog,
  IconButton,
  Kbd,
  PickerNavigation,
  RowButton,
  SearchPill,
  TextArea,
} from "@pressroom/components";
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
  };
  const quoteSelection = () => {
    const el = copyRef.current;
    if (!el || !quoting) return;
    const sel = el.value.slice(el.selectionStart, el.selectionEnd);
    if (sel.trim()) onInsert(formatQuote(sel, quoting));
  };

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title="Reference a saved item"
      titleHidden
      padding="none"
      width={600}
      placement="top"
      maxHeight="70vh"
    >
      <PickerNavigation
        className="pe-refs-content"
        mode={quoting ? "detail" : "list"}
        count={quoting ? (copy?.highlights.length ?? 0) : shown.length}
        active={quoting ? hl : active}
        onActiveChange={quoting ? setHl : setActive}
        searchRef={searchRef}
        copyRef={copyRef}
        onBack={quoting ? back : onClose}
        onActivate={(kind) => {
          if (kind === "selection") quoteSelection();
          else if (quoting) {
            const highlight = copy?.highlights[hl];
            if (highlight) onInsert(formatQuote(highlight, quoting));
          } else if (current) {
            if (kind === "detail") void openQuote(current);
            else onInsert(formatLink(current, kind === "alternate" && !!current.discussion));
          }
        }}
      >
        {!quoting ? (
          <>
            <div className="pe-refs-head">
              <SearchPill
                inputRef={searchRef}
                label="Search saved items"
                placeholder="Search saved items"
                value={query}
                autoFocus
                onClear={() => setQuery("")}
                onChange={(v) => {
                  setQuery(v);
                  setActive(0);
                }}
              />
              <Button size="small" onPress={onClose}>
                Close
              </Button>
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
                  <RowButton
                    appearance="reference"
                    type="button"
                    role="option"
                    aria-selected={r === current}
                    active={r === current}
                    tabIndex={-1}
                    buttonRef={(el) => {
                      if (r === current) el?.scrollIntoView?.({ block: "nearest" });
                    }}
                    onMouseMove={() => i !== active && setActive(i)}
                    onPress={() => {
                      setActive(i);
                      searchRef.current?.focus();
                    }}
                  >
                    <span>{r.title}</span> <small>{r.site}</small>
                  </RowButton>
                </li>
              ))}
            </ul>
            {current && (
              <div className="pe-refs-actions">
                <Button
                  variant="primary"
                  icon={<Ic d={LINK} />}
                  aria-label="Insert link"
                  aria-keyshortcuts="Enter"
                  onPress={() => onInsert(formatLink(current, false))}
                >
                  Insert link <Kbd>↵</Kbd>
                </Button>
                {current.discussion && (
                  <Button
                    icon={<Ic d={TALK} />}
                    aria-label="Link discussion"
                    aria-keyshortcuts="Shift+Enter"
                    onPress={() => onInsert(formatLink(current, true))}
                  >
                    Link discussion <Kbd>⇧↵</Kbd>
                  </Button>
                )}
                <Button
                  icon={<Ic d={QUOTE} />}
                  aria-label="Quote"
                  aria-keyshortcuts="Tab"
                  onPress={() => void openQuote(current)}
                >
                  Quote from it… <Kbd>Tab</Kbd>
                </Button>
                <span className="pe-refs-hint">
                  <Kbd>↑↓</Kbd> move <Kbd>esc</Kbd> close
                </span>
              </div>
            )}
          </>
        ) : (
          <>
            <div className="pe-refs-head">
              <IconButton label="Back to saved items" onPress={back}>
                <Ic d={BACK} />
              </IconButton>
              <div className="pe-refs-title">
                <span>{quoting.title}</span>
                <small>{quoting.site}</small>
              </div>
              <Button size="small" onPress={onClose}>
                Close
              </Button>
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
                          <RowButton
                            appearance="reference"
                            type="button"
                            tabIndex={-1}
                            active={i === hl}
                            aria-label={`Quote highlight: ${h}`}
                            buttonRef={(el) => {
                              if (i === hl) el?.scrollIntoView?.({ block: "nearest" });
                            }}
                            onMouseMove={() => i !== hl && setHl(i)}
                            onPress={() => onInsert(formatQuote(h, quoting))}
                          >
                            “{h}”
                          </RowButton>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
                {copy.text ? (
                  <>
                    <h4>Or select from the saved copy</h4>
                    <TextArea
                      label="Saved copy"
                      readOnly
                      value={copy.text}
                      rows={10}
                      inputRef={copyRef}
                    />
                  </>
                ) : (
                  <p className="pe-refs-note">No saved copy</p>
                )}
              </div>
            )}
            <div className="pe-refs-actions">
              {copy?.text && (
                <Button
                  variant="primary"
                  icon={<Ic d={QUOTE} />}
                  aria-label="Quote selection"
                  aria-keyshortcuts="Meta+Enter Control+Enter"
                  onPress={quoteSelection}
                >
                  Quote selection <Kbd>{`${MOD}↵`}</Kbd>
                </Button>
              )}
              <Button icon={<Ic d={LINK} />} onPress={() => onInsert(formatLink(quoting, false))}>
                Insert link
              </Button>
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
      </PickerNavigation>
    </Dialog>
  );
}
