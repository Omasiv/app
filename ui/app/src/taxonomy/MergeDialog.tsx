import { useId } from "react";
import type { TermCount } from "@pressroom/bridge";

interface MergeDialogProps {
  terms: TermCount[];
  sources: string[];
  target: string;
  base: string;
  mode: "rename" | "merge";
  incomplete?: boolean;
  busy?: boolean;
  error?: string;
  onConfirm(edit: { sources: string[]; target: string; base: string }): void;
}

export function MergeDialog({
  terms,
  sources,
  target,
  base,
  mode,
  incomplete,
  busy,
  error,
  onConfirm,
}: MergeDialogProps) {
  const title = useId();
  const affected = terms.filter((term) => sources.includes(term.value));
  const paths = new Set(affected.flatMap((term) => term.entries));
  const blocked = new Set(affected.flatMap((term) => term.blocked));
  const destinationExists = terms.some((term) => term.value === target);
  const valid =
    !!base &&
    !!target.trim() &&
    !sources.includes(target) &&
    sources.length > 0 &&
    affected.length === sources.length &&
    (mode === "merge" ? destinationExists : !destinationExists && sources.length === 1);
  const action = mode === "merge" ? "Merge terms" : "Rename term";
  return (
    <section aria-labelledby={title} className="pr-merge">
      <h2 id={title}>{action}</h2>
      <p className="pr-merge-line">
        <b>{sources.join(", ")}</b> → <b>{target}</b>
      </p>
      <p>
        {paths.size} affected {paths.size === 1 ? "entry" : "entries"}
      </p>
      {blocked.size > 0 && (
        <p className="pr-merge-warn">{blocked.size} affected entries are blocked.</p>
      )}
      {incomplete && <p className="pr-merge-warn">The published term scan is incomplete.</p>}
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      <button
        type="button"
        className="pr-primary"
        disabled={!valid || !!incomplete || !!busy || blocked.size > 0}
        onClick={() => onConfirm({ sources, target, base })}
      >
        {action}
      </button>
    </section>
  );
}
