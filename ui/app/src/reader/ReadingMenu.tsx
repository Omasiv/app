import { useEffect, useRef, useState } from "react";
import { READING_DEFAULTS, type ReadingPrefs } from "./readingPrefs";

/** The "Aa" button in the post's actions: text size, line length, font and when posts are marked read. */
export function ReadingMenu({
  prefs,
  onChange,
}: {
  prefs: ReadingPrefs;
  onChange(p: Partial<ReadingPrefs>): void;
}) {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const away = (e: MouseEvent) => !box.current?.contains(e.target as Node) && setOpen(false);
    const esc = (e: KeyboardEvent) => e.key === "Escape" && (e.stopPropagation(), setOpen(false));
    document.addEventListener("mousedown", away);
    document.addEventListener("keydown", esc, true);
    return () => {
      document.removeEventListener("mousedown", away);
      document.removeEventListener("keydown", esc, true);
    };
  }, [open]);
  const seg = <K extends keyof ReadingPrefs>(
    k: K,
    label: string,
    opts: { v: ReadingPrefs[K]; label: string }[],
  ) => (
    <div className="rd-rm-row">
      <span>{label}</span>
      <span className="pr-seg" role="radiogroup" aria-label={label}>
        {opts.map((o) => (
          <button
            key={String(o.v)}
            type="button"
            role="radio"
            aria-checked={prefs[k] === o.v}
            onClick={() => onChange({ [k]: o.v } as Partial<ReadingPrefs>)}
          >
            {o.label}
          </button>
        ))}
      </span>
    </div>
  );
  return (
    <div className="rd-rm" ref={box}>
      <button
        type="button"
        className="rd-fab"
        aria-label="Reading settings"
        title="Reading settings"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      >
        <span className="rd-aa" aria-hidden="true">
          Aa
        </span>
      </button>
      {open && (
        <div className="rd-rm-pop" role="dialog" aria-label="Reading settings">
          <div className="rd-rm-row">
            <span>Text size</span>
            <span className="rd-rm-size">
              <button
                type="button"
                aria-label="Smaller text"
                disabled={prefs.size <= 13}
                onClick={() => onChange({ size: prefs.size - 1 })}
              >
                A−
              </button>
              <output aria-label="Text size">{prefs.size}</output>
              <button
                type="button"
                aria-label="Larger text"
                disabled={prefs.size >= 26}
                onClick={() => onChange({ size: prefs.size + 1 })}
              >
                A+
              </button>
            </span>
          </div>
          {seg("width", "Line length", [
            { v: "narrow", label: "Narrow" },
            { v: "normal", label: "Normal" },
            { v: "wide", label: "Wide" },
          ])}
          {seg("font", "Font", [
            { v: "serif", label: "Serif" },
            { v: "sans", label: "Sans" },
          ])}
          {seg("markRead", "Mark read", [
            { v: "open", label: "When opened" },
            { v: "end", label: "At the end" },
          ])}
          <button
            type="button"
            className="rd-linkbtn"
            onClick={() => onChange({ ...READING_DEFAULTS })}
          >
            Reset
          </button>
        </div>
      )}
    </div>
  );
}
