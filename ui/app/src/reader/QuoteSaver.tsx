import { useEffect, useRef, useState, type ReactNode } from "react";
import { Icon } from "./icons";

/**
 * Select text in children and a "Save quote" pill appears above it. Wraps the article; the
 * selection must sit wholly inside. onSave gets the quote's plain text.
 */
export function QuoteSaver({
  children,
  quotes = [],
  onSave,
}: {
  children: ReactNode;
  /** Passages already saved for this page: marked in the text where they're found. */
  quotes?: string[];
  onSave(text: string): Promise<void> | void;
}) {
  const box = useRef<HTMLDivElement>(null);
  useQuoteMarks(box, quotes);
  const [at, setAt] = useState<{ x: number; y: number; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const check = () => {
      const sel = document.getSelection();
      const el = box.current;
      const text = sel?.toString().replace(/\s+\n/g, "\n").trim() ?? "";
      if (!sel || sel.rangeCount === 0 || sel.isCollapsed || !text || !el) return setAt(null);
      const r = sel.getRangeAt(0);
      if (!el.contains(r.commonAncestorContainer)) return setAt(null);
      const rect = r.getBoundingClientRect();
      setAt({ x: rect.left + rect.width / 2, y: rect.top, text });
    };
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

  const save = async () => {
    if (!at || busy) return;
    setBusy(true);
    try {
      await onSave(at.text);
      document.getSelection()?.removeAllRanges();
      setAt(null);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div ref={box} className="rd-quotebox">
      {children}
      {at && (
        <button
          type="button"
          className="rd-quotepill"
          style={{ left: at.x, top: at.y }}
          disabled={busy}
          // Keep the selection: a mousedown here would clear it before the click.
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => void save()}
        >
          <Icon name="quote" /> Save quote
        </button>
      )}
    </div>
  );
}

const norm = (s: string) => s.replace(/\s+/g, " ").trim().toLowerCase();

/**
 * Marks each quote in the text under box with the CSS Custom Highlight API: no DOM is changed, so
 * the article's markup stays as the preview rendered it. Whitespace is matched loosely (a selection
 * across paragraphs comes back with newlines). Runs again when the content changes.
 */
function useQuoteMarks(box: React.RefObject<HTMLDivElement | null>, quotes: string[]) {
  const key = quotes.join("\u0000");
  useEffect(() => {
    const el = box.current;
    const reg = (globalThis.CSS as { highlights?: Map<string, unknown> } | undefined)?.highlights;
    const HL = (globalThis as { Highlight?: new (...r: Range[]) => unknown }).Highlight;
    if (!el || !reg || !HL) return;
    const wanted = quotes.map(norm).filter((q) => q.length > 2);
    const mark = () => {
      if (wanted.length === 0) return void reg.delete("rd-quote");
      // The text, whitespace collapsed, with where each character came from.
      let flat = "";
      const from: { n: Text; i: number }[] = [];
      const walk = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
      for (let n = walk.nextNode() as Text | null; n; n = walk.nextNode() as Text | null) {
        if (n.parentElement?.closest("button, .rd-quotepill")) continue;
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
      reg.set("rd-quote", new HL(...ranges));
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
