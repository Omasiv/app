import { Fragment, forwardRef, useMemo } from "react";
import { highlightLine } from "./logSyntax";

export interface LogViewProps {
  lines: string[];
  /** The number of the first line shown (earlier lines were cut off). */
  firstLine?: number;
  /** Show line numbers in a gutter. */
  numbered?: boolean;
  /** Wrap long lines (the default) or scroll sideways. */
  wrap?: boolean;
  /** "… 141 earlier lines", shown above the first line. */
  truncatedNote?: string;
  label?: string;
  /** Smaller, for a panel beside other things. */
  compact?: boolean;
  onOpenUrl?(url: string): void;
}

/** A build log with syntax highlighting: colours the tool wrote, errors, warnings, commands, paths and URLs. */
export const LogView = forwardRef<HTMLDivElement, LogViewProps>(function LogView(
  {
    lines,
    firstLine = 1,
    numbered,
    wrap = true,
    truncatedNote,
    label = "Build log",
    compact,
    onOpenUrl,
  },
  ref,
) {
  const parsed = useMemo(() => lines.map(highlightLine), [lines]);
  let firstErr = true;
  return (
    <div
      ref={ref}
      className={`lg lg-log${wrap ? "" : " lg-nowrap"}${numbered ? " lg-num-on" : ""}${compact ? " lg-compact" : ""}`}
      role="log"
      tabIndex={0}
      aria-label={label}
    >
      {truncatedNote && <div className="lg-row lg-note">{truncatedNote}</div>}
      {parsed.map((l, i) => {
        const marker =
          l.tone === "err" && firstErr ? ((firstErr = false), { "data-first-error": "" }) : {};
        return (
          <div
            key={i}
            className={`lg-row${l.tone ? ` lg-${l.tone}` : ""}`}
            data-n={numbered ? firstLine + i : undefined}
            {...marker}
          >
            {l.pieces.length === 0
              ? " "
              : l.pieces.map((p, j) => {
                  const cls = p.kinds.map((k) => `lg-${k}`).join(" ");
                  if (p.kinds.includes("url") && onOpenUrl)
                    return (
                      <a
                        key={j}
                        href={p.text}
                        className={cls}
                        onClick={(e) => {
                          e.preventDefault();
                          onOpenUrl(p.text);
                        }}
                      >
                        {p.text}
                      </a>
                    );
                  return cls ? (
                    <span key={j} className={cls}>
                      {p.text}
                    </span>
                  ) : (
                    <Fragment key={j}>{p.text}</Fragment>
                  );
                })}
          </div>
        );
      })}
    </div>
  );
});
