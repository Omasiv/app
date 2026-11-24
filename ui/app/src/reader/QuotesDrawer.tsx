import { Button } from "@pressroom/components";
import { useState } from "react";
import type { Highlight } from "@pressroom/bridge";
import { whenText } from "../library/badges";
import { Icon } from "./icons";

/** The quotes saved from the page being read: click one to find it in the text, or remove it. */
export function QuotesDrawer({
  quotes,
  onReveal,
  onRemove,
  onClose,
}: {
  quotes: Highlight[];
  /** False when the quote's text isn't on the page (the post changed, or it came from the copy). */
  onReveal(text: string): boolean;
  onRemove(h: Highlight): Promise<void> | void;
  onClose(): void;
}) {
  const [missing, setMissing] = useState<string | null>(null);
  return (
    <aside className="rd-qdrawer" aria-label="Your quotes">
      <header>
        <b>
          {quotes.length} {quotes.length === 1 ? "quote" : "quotes"}
        </b>
        <button type="button" className="rd-fab" aria-label="Close quotes" onClick={onClose}>
          <Icon name="close" />
        </button>
      </header>
      {quotes.length === 0 ? (
        <p className="ctl-muted">Select text in the post and choose Save quote.</p>
      ) : (
        <ol>
          {quotes.map((h) => (
            <li key={`${h.added}:${h.text}`}>
              <button
                type="button"
                className="rd-q"
                onClick={() => setMissing(onReveal(h.text) ? null : h.text)}
              >
                <span className="rd-q-text">{h.text}</span>
                {h.note && <span className="rd-q-note">{h.note}</span>}
              </button>
              <div className="rd-q-meta">
                <span>{h.added ? whenText(h.added) : ""}</span>
                {missing === h.text && <span>Not in this version of the page</span>}
                <Button
                  variant="link"
                  aria-label={`Remove quote: ${h.text.slice(0, 40)}`}
                  onPress={() => void onRemove(h)}
                >
                  Remove
                </Button>
              </div>
            </li>
          ))}
        </ol>
      )}
    </aside>
  );
}
