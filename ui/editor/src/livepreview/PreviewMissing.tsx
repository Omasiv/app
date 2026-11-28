import { useState } from "react";
import { Button } from "@pressroom/components";
import type { PreviewNeed } from "@pressroom/bridge";

export interface PreviewMissingProps {
  needs: PreviewNeed[];
  /** Puts the command on the clipboard. */
  onCopy(command: string): void;
  onOpenUrl(url: string): void;
  onCheckAgain(): void;
}

/** What the generator needs that is not there, and how to get it. Nothing is installed for the user. */
export function PreviewMissing({ needs, onCopy, onOpenUrl, onCheckAgain }: PreviewMissingProps) {
  const [copied, setCopied] = useState("");
  return (
    <div className="pe-live-missing">
      <p>
        The preview runs your site's own generator, and something it needs is missing. Nothing is
        installed for you.
      </p>
      <ul>
        {needs.map((n) => (
          <li key={n.name} aria-label={n.name}>
            <strong>{n.name}</strong>
            <code>{n.command}</code>
            <Button
              size="small"
              aria-label={`Copy command for ${n.name}`}
              onPress={() => {
                onCopy(n.command);
                setCopied(n.name);
              }}
            >
              Copy command
            </Button>
            <Button
              size="small"
              aria-label={`Open install page for ${n.name}`}
              onPress={() => onOpenUrl(n.url)}
            >
              Install page
            </Button>
          </li>
        ))}
      </ul>
      <Button onPress={onCheckAgain}>Check again</Button>
      {copied && <span role="status">Copied the command for {copied}.</span>}
    </div>
  );
}
