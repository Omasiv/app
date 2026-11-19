import type { EntryLinks, EntryRef, Link } from "@pressroom/bridge";

export interface LinksPanelProps {
  /** null while loading (or after an error). */
  links: EntryLinks | null;
  error?: string;
  /** Opens an entry; line is the body line to reveal there, when known. */
  onOpen(ref: EntryRef, line?: number): void;
  /** Moves the editor to a body line of this entry. */
  onReveal(line: number): void;
}

const note = (l: Link): string => (l.status === "ok" ? "" : l.status === "unchecked" ? "Not checked yet" : l.detail || l.status);
const label = (l: Link): string => l.text || l.url;

/** What the entry links to, and which entries link to it. */
export function LinksPanel({ links, error, onOpen, onReveal }: LinksPanelProps) {
  if (error) return <p role="alert" className="pr-error">{error}</p>;
  if (!links) return <p role="status" className="pr-status">Loading links…</p>;
  return (
    <div className="pr-links-panel">
      <section aria-label="Links in this entry">
        <h3>Links in this entry</h3>
        {links.outgoing.length === 0 ? <p className="pr-muted">No links in this entry</p> : (
          <ul>
            {links.outgoing.map((l) => (
              <li key={`${l.bodyLine}:${l.col}`} data-status={l.status}>
                {l.target
                  ? <button type="button" aria-label={`Open ${label(l)}`} onClick={() => onOpen(l.target!)}>{label(l)}</button>
                  : <span>{label(l)}</span>}
                {l.text && <span className="pr-path">{l.url}</span>}
                {note(l) && <span className={l.status === "unchecked" ? "pr-muted" : "pr-badge pr-badge-danger"}>{note(l)}</span>}
                <button type="button" onClick={() => onReveal(l.bodyLine)}>Line {l.bodyLine}</button>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section aria-label="Linked from">
        <h3>Linked from</h3>
        {links.incoming.length === 0 ? <p className="pr-muted">No other entry links here</p> : (
          <ul>
            {links.incoming.map((l) => (
              <li key={`${l.ref.path}:${l.bodyLine}:${l.col}`}>
                <button type="button" onClick={() => onOpen(l.ref, l.bodyLine)}>{l.title}</button>
                {l.text && <span className="pr-muted">“{l.text}”</span>}
                <span className="pr-muted">Line {l.bodyLine}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
      <p className="pr-muted">From the published version; unpublished edits are not counted.</p>
    </div>
  );
}
