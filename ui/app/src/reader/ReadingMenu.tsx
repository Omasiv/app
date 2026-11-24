import { Button, Fab, Popover, Segmented } from "@pressroom/components";
import { useState } from "react";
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
  const seg = <K extends keyof ReadingPrefs>(
    k: K,
    label: string,
    opts: { v: ReadingPrefs[K]; label: string }[],
  ) => (
    <div className="rd-rm-row">
      <span>{label}</span>
      <Segmented
        compact
        label={label}
        value={String(prefs[k])}
        onChange={(v) => {
          const o = opts.find((x) => String(x.v) === v);
          if (o) onChange({ [k]: o.v } as Partial<ReadingPrefs>);
        }}
        options={opts.map((o) => ({ value: String(o.v), label: o.label }))}
      />
    </div>
  );
  return (
    // A click elsewhere or Escape closes it (the library Popover).
    <Popover
      open={open}
      onOpenChange={setOpen}
      trigger={
        <Fab label="Reading settings" aria-expanded={open} aria-haspopup="dialog">
          <span className="rd-aa" aria-hidden="true">
            Aa
          </span>
        </Fab>
      }
    >
      <div className="rd-rm-pop" role="dialog" aria-label="Reading settings">
        <div className="rd-rm-row">
          <span>Text size</span>
          <span className="rd-rm-size">
            <Button
              disabled={prefs.size <= 13}
              aria-label="Smaller text"
              onPress={() => onChange({ size: prefs.size - 1 })}
            >
              A−
            </Button>
            <output aria-label="Text size">{prefs.size}</output>
            <Button
              disabled={prefs.size >= 26}
              aria-label="Larger text"
              onPress={() => onChange({ size: prefs.size + 1 })}
            >
              A+
            </Button>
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
        <Button variant="link" onPress={() => onChange({ ...READING_DEFAULTS })}>
          Reset
        </Button>
      </div>
    </Popover>
  );
}
