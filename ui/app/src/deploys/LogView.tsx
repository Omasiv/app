import { Fragment, useMemo } from "react";
import { highlightLine } from "./logSyntax";

/** A build log with syntax highlighting: colours the tool wrote, plus errors, warnings, commands, paths and URLs. */
export function LogView({ lines, truncatedNote, onOpenUrl }: { lines: string[]; truncatedNote?: string; onOpenUrl?(url: string): void }) {
  const parsed = useMemo(() => lines.map(highlightLine), [lines]);
  return (
    <pre className="pr-deploy-log lg" aria-label="Build log" tabIndex={0}>
      {truncatedNote && <span className="lg-note">{truncatedNote}{"\n"}</span>}
      {parsed.map((l, i) => (
        <Fragment key={i}>
          <span className={`lg-line${l.tone ? ` lg-${l.tone}` : ""}`}>
            {l.pieces.length === 0 ? " " : l.pieces.map((p, j) => {
              const cls = p.kinds.map((k) => `lg-${k}`).join(" ");
              if (p.kinds.includes("url") && onOpenUrl) return <a key={j} href={p.text} className={cls} onClick={(e) => { e.preventDefault(); onOpenUrl(p.text); }}>{p.text}</a>;
              return cls ? <span key={j} className={cls}>{p.text}</span> : <Fragment key={j}>{p.text}</Fragment>;
            })}
          </span>
          {"\n"}
        </Fragment>
      ))}
    </pre>
  );
}
