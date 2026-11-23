import type { DraftCheck, DraftIssue, EntryRef } from "@pressroom/bridge";

export interface FixFirstListProps {
  /** null while the check runs (or after it failed). */
  check: DraftCheck | null;
  error?: string;
  /** Opens an entry, at a body line when the issue has one. */
  onOpen(ref: EntryRef, line?: number): void;
}

const WHAT: Record<DraftIssue["check"], string> = {
  link: "link",
  description: "description",
  relation: "relation",
  validation: "fields",
};

/** What to fix in the entries a draft changes, before publishing it. */
export function FixFirstList({ check, error, onOpen }: FixFirstListProps) {
  if (error)
    return (
      <p role="alert" className="pr-error">
        {error}
      </p>
    );
  if (!check)
    return (
      <p role="status" className="pr-status pr-checking">
        <span className="pr-checking-spin" aria-hidden="true" /> Checking the entries…
      </p>
    );
  if (check.issues.length === 0) {
    return (
      <p role="status" className="pr-status">
        Nothing to fix in {check.entries} {check.entries === 1 ? "entry" : "entries"}.
      </p>
    );
  }
  const byEntry = new Map<string, DraftIssue[]>();
  for (const i of check.issues) byEntry.set(i.ref.path, [...(byEntry.get(i.ref.path) ?? []), i]);
  const n = check.issues.length;
  return (
    <div className="pr-fix-first">
      <p>
        {n} {n === 1 ? "thing" : "things"} to fix before publishing
      </p>
      {[...byEntry.values()].map((issues) => (
        <div key={issues[0].ref.path} role="group" aria-label={issues[0].title}>
          <h3>{issues[0].title}</h3>
          <ul>
            {issues.map((i, k) => (
              <li key={`${i.check}-${i.line ?? 0}-${k}`}>
                {i.url && <code>{i.url}</code>}
                <span>{i.detail}</span>
                <button
                  type="button"
                  aria-label={
                    i.line
                      ? `Open ${i.title} at line ${i.line}`
                      : `Open ${i.title} to fix the ${WHAT[i.check]}`
                  }
                  onClick={() => onOpen(i.ref, i.line)}
                >
                  {i.line ? `Line ${i.line}` : "Open"}
                </button>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}
