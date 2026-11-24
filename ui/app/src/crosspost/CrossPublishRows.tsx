import { Button } from "@pressroom/components";
import { useEffect, useState } from "react";
import type { Bridge, CrossCount, CrossPreview } from "@pressroom/bridge";
import { destinationFor } from "./destinations";
import { ruleWord } from "./words";

export interface CrossPublishRowsProps {
  bridge: Bridge;
  previews: CrossPreview[];
  /** Text edited for this entry, by destination id. */
  edits: Record<string, string>;
  /** Ask me destinations ticked for this publish. */
  asks: string[];
  onEdit(id: string, text: string | null): void;
  onAsk(id: string, ask: boolean): void;
  onSkip(id: string, skipped: boolean): void;
  onSignIn?(): void;
}

/** What publishing will send, per destination: the text, its count, what to look at, skip or edit (ADR 0060). */
export function CrossPublishRows(props: CrossPublishRowsProps) {
  if (!props.previews.length) return null;
  return (
    <section className="xp-rows" aria-label="Cross-posts for this entry">
      <h3 className="xp-title">Cross-post this entry</h3>
      <p className="xp-sub">The entry publishes first. Then these are sent.</p>
      {props.previews.map((p) => (
        <Row key={p.dest} p={p} {...props} />
      ))}
    </section>
  );
}

function Row({
  p,
  bridge,
  edits,
  asks,
  onEdit,
  onAsk,
  onSkip,
  onSignIn,
}: CrossPublishRowsProps & { p: CrossPreview }) {
  const desc = destinationFor(p.dest, p.name);
  const edited = edits[p.dest];
  const [editing, setEditing] = useState(edited !== undefined);
  const [count, setCount] = useState<CrossCount | null>(null);
  const always = p.mode === "auto";
  const on = always ? !p.skipped : asks.includes(p.dest);

  useEffect(() => {
    if (edited === undefined) {
      setCount(null);
      return;
    }
    let live = true;
    bridge.countCrosspostText(p.dest, edited).then(
      (c) => live && setCount(c),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, p.dest, edited]);

  const shown = edited ?? p.text;
  const n = edited !== undefined ? (count?.count ?? edited.length) : p.count;
  const limit = edited !== undefined ? (count?.limit ?? p.limit) : p.limit;
  const over = limit > 0 && n > limit ? n - limit : 0;

  return (
    <div className={`xp-row${on ? "" : " off"}`} role="group" aria-label={p.name}>
      <div className="xp-head">
        <span className="xc-ic" style={{ background: desc.color }} aria-hidden>
          {desc.mark}
        </span>
        <strong>{p.name}</strong>
        <span className="xc-pill">{ruleWord(p.mode)}</span>
        <label className="xp-on">
          <input
            type="checkbox"
            role="switch"
            aria-label={`Post to ${p.name}`}
            aria-checked={on}
            checked={on}
            onChange={(e) =>
              always ? onSkip(p.dest, !e.target.checked) : onAsk(p.dest, e.target.checked)
            }
          />
          {always ? "Post" : "Post after publishing"}
        </label>
      </div>
      {p.whole ? (
        <p className="xp-text">
          The whole article, <em>{p.text}</em>, as a draft on {p.name}.
        </p>
      ) : editing ? (
        <textarea
          className="xp-edit"
          aria-label={`Text for ${p.name}`}
          value={shown}
          rows={4}
          onChange={(e) => onEdit(p.dest, e.target.value)}
        />
      ) : (
        <p className="xp-text">{p.text}</p>
      )}
      {!p.whole && (
        <div className="xp-meta">
          <span className={over ? "err" : ""}>{limit ? `${n} / ${limit}` : `${n}`}</span>
          {!!p.images && (
            <span className="xp-images">
              {p.images === 1 ? "1 image attached" : `${p.images} images attached`}
            </span>
          )}
          {editing ? (
            <Button
              variant="ghost"
              size="small"
              onPress={() => {
                setEditing(false);
                onEdit(p.dest, null);
              }}
            >
              Use the collection&apos;s text
            </Button>
          ) : (
            <Button variant="ghost" size="small" onPress={() => setEditing(true)}>
              Edit for this entry
            </Button>
          )}
        </div>
      )}
      {on && over > 0 && (
        <p className="xp-warn err" role="alert">
          ✕ {over} over the limit. Edit for this entry, or skip {p.name}.
        </p>
      )}
      {on && p.blocked === "signedout" && (
        <p className="xp-warn" role="status">
          ! Signed out.{" "}
          {onSignIn && (
            <Button size="small" onPress={onSignIn}>
              Sign in
            </Button>
          )}{" "}
          Sign in, or skip; your entry still publishes.
        </p>
      )}
      {on &&
        p.warnings.map((w) => (
          <p key={w} className="xp-warn" role="status">
            ! {w}
          </p>
        ))}
      {!on && p.skipped && <p className="xp-warn">Skipped for this entry.</p>}
    </div>
  );
}
