import { Button, Kbd, TextArea } from "@pressroom/components";
import {
  forwardRef,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Icon } from "./icons";

/** What the Reader can ask of the quote saver: save the selection (the Q key), or show a quote. */
export interface QuoteSaverHandle {
  /** Saves the current selection, if it sits in the article. False when there's none. */
  saveSelection(): boolean;
  /** Scrolls to a saved quote and flashes it. False when its text isn't on the page. */
  reveal(text: string): boolean;
}

type Picked = { x: number; y: number; text: string };

/**
 * Select text in children and a pill appears above it: Save quote, or Add a note first. Wraps the
 * article; the selection must sit wholly inside. Saved quotes (`quotes`) are marked in the text.
 */
export const QuoteSaver = forwardRef<
  QuoteSaverHandle,
  {
    children: ReactNode;
    /** Passages already saved for this page: marked in the text where they're found. */
    quotes?: string[];
    onSave(text: string, note?: string): Promise<void> | void;
  }
>(function QuoteSaver({ children, quotes = [], onSave }, ref) {
  const box = useRef<HTMLDivElement>(null);
  useQuoteMarks(box, quotes);
  const [at, setAt] = useState<Picked | null>(null);
  // Writing a note: the passage is kept here, since focusing the note box drops the selection.
  const [noting, setNoting] = useState<Picked | null>(null);
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);

  const selected = (): Picked | null => {
    const sel = document.getSelection();
    const el = box.current;
    const text = sel?.toString().replace(/\s+\n/g, "\n").trim() ?? "";
    if (!sel || sel.rangeCount === 0 || sel.isCollapsed || !text || !el) return null;
    const r = sel.getRangeAt(0);
    if (!el.contains(r.commonAncestorContainer)) return null;
    const rect = r.getBoundingClientRect();
    return { x: rect.left + rect.width / 2, y: rect.top, text };
  };

  useEffect(() => {
    const check = () => setAt(selected());
    document.addEventListener("selectionchange", check);
    window.addEventListener("resize", check);
    // The article scrolls inside its pane: follow the selection with it.
    document.addEventListener("scroll", check, true);
    return () => {
      document.removeEventListener("selectionchange", check);
      window.removeEventListener("resize", check);
      document.removeEventListener("scroll", check, true);
    };
  }, []);

  const save = async (text: string, withNote?: string) => {
    if (busy) return;
    setBusy(true);
    try {
      await onSave(text, withNote?.trim() || undefined);
      document.getSelection()?.removeAllRanges();
      setAt(null);
      setNoting(null);
      setNote("");
    } finally {
      setBusy(false);
    }
  };

  useImperativeHandle(ref, () => ({
    saveSelection() {
      const p = selected();
      if (!p) return false;
      void save(p.text);
      return true;
    },
    reveal(text) {
      const el = box.current;
      if (!el) return false;
      const r = findRanges(el, [text])[0];
      if (!r) return false;
      (r.startContainer.parentElement ?? el).scrollIntoView({
        block: "center",
        behavior: "smooth",
      });
      flash(r);
      return true;
    },
  }));

  return (
    <div ref={box} className="rd-quotebox">
      {children}
      {at && !noting && (
        <span
          className="rd-quotepill"
          role="toolbar"
          aria-label="Selected text"
          style={{ left: at.x, top: at.y }}
          // Keep the selection: a mousedown here would clear it before the click.
          onMouseDown={(e) => e.preventDefault()}
        >
          <Button icon={<Icon name="quote" />} disabled={busy} onPress={() => void save(at.text)}>
            Save quote
          </Button>
          <Button
            variant="ghost"
            icon={<Icon name="text" />}
            disabled={busy}
            aria-label="Save quote with a note"
            title="Add a note"
            onPress={() => setNoting(at)}
          >
            Note
          </Button>
        </span>
      )}
      {noting && (
        <form
          className="rd-quotenote"
          style={{ left: noting.x, top: noting.y }}
          aria-label="Note for this quote"
          onSubmit={(e) => {
            e.preventDefault();
            void save(noting.text, note);
          }}
        >
          <blockquote>{noting.text}</blockquote>
          <TextArea
            label="Note"
            rows={3}
            value={note}
            placeholder="What you thought of it"
            onChange={setNote}
            input={{
              autoFocus: true,
              onKeyDown: (e) => {
                if (e.key === "Escape") {
                  e.stopPropagation();
                  setNoting(null);
                  setNote("");
                } else if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) {
                  e.preventDefault();
                  void save(noting.text, note);
                }
              },
            }}
          />
          <div className="row">
            <Button
              size="small"
              onPress={() => {
                setNoting(null);
                setNote("");
              }}
            >
              Cancel
            </Button>
            <Button type="submit" variant="primary" size="small" disabled={busy}>
              Save quote <Kbd>⌘↵</Kbd>
            </Button>
          </div>
        </form>
      )}
    </div>
  );
});

const norm = (s: string) => s.replace(/\s+/g, " ").trim().toLowerCase();

type HLRegistry = Map<string, unknown>;
const registry = () =>
  (globalThis.CSS as { highlights?: HLRegistry } | undefined)?.highlights ?? null;
const HighlightOf = () =>
  (globalThis as { Highlight?: new (...r: Range[]) => unknown }).Highlight ?? null;

/**
 * Where each quote sits in the text under el, whitespace and case matched loosely (a selection
 * across paragraphs comes back with newlines). Buttons and the pill don't count as text.
 */
function findRanges(el: HTMLElement, quotes: string[]): Range[] {
  const wanted = quotes.map(norm).filter((q) => q.length > 2);
  if (wanted.length === 0) return [];
  let flat = "";
  const from: { n: Text; i: number }[] = [];
  const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let n = walk.nextNode() as Text | null; n; n = walk.nextNode() as Text | null) {
    if (n.parentElement?.closest("button, .rd-quotepill, .rd-quotenote")) continue;
    const t = n.data;
    for (let i = 0; i < t.length; i++) {
      const ws = /\s/.test(t[i]!);
      if (ws && (flat === "" || flat.endsWith(" "))) continue;
      flat += ws ? " " : t[i]!.toLowerCase();
      from.push({ n, i });
    }
  }
  const ranges: Range[] = [];
  for (const q of wanted) {
    for (let at = flat.indexOf(q); at >= 0; at = flat.indexOf(q, at + q.length)) {
      const a = from[at]!;
      const b = from[at + q.length - 1]!;
      const r = document.createRange();
      r.setStart(a.n, a.i);
      r.setEnd(b.n, b.i + 1);
      ranges.push(r);
    }
  }
  return ranges;
}

function flash(r: Range) {
  const reg = registry();
  const HL = HighlightOf();
  if (!reg || !HL) return;
  reg.set("rd-quote-flash", new HL(r));
  setTimeout(() => reg.delete("rd-quote-flash"), 1600);
}

/**
 * Marks each quote in the text under box with the CSS Custom Highlight API: no DOM is changed, so
 * the article's markup stays as the preview rendered it. Runs again when the content changes.
 */
function useQuoteMarks(box: React.RefObject<HTMLDivElement | null>, quotes: string[]) {
  const key = quotes.join("\u0000");
  useEffect(() => {
    const el = box.current;
    const reg = registry();
    const HL = HighlightOf();
    if (!el || !reg || !HL) return;
    const mark = () => {
      const ranges = findRanges(el, quotes);
      if (ranges.length === 0) reg.delete("rd-quote");
      else reg.set("rd-quote", new HL(...ranges));
    };
    mark();
    const mo = new MutationObserver(mark);
    mo.observe(el, { childList: true, subtree: true, characterData: true });
    return () => {
      mo.disconnect();
      reg.delete("rd-quote");
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [box, key]);
}
