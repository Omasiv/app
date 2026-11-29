import { useEffect, useState } from "react";
import { Button, ExpandPill } from "@omasiv/components";
import type { PreviewLimit } from "@omasiv/bridge";

export interface PreviewLimitsProps {
  limits: PreviewLimit[];
  /** Fetching is under way. */
  busy?: boolean;
  error?: string;
  /** The user agreed to fetch the files the clone left out. */
  onGetComplete(): void;
}

/** What the preview lacks, in plain words; the user decides whether to fetch the complete site. */
export function PreviewLimits({ limits, busy, error, onGetComplete }: PreviewLimitsProps) {
  const [asking, setAsking] = useState(false);
  const [open, setOpen] = useState(false);
  // A failure to fetch opens the pill, so it is not missed.
  useEffect(() => {
    if (error) setOpen(true);
  }, [error]);
  if (limits.length === 0 && !error) return null;
  const fetchable = limits.filter((l) => l.fetchable);
  const files = fetchable.reduce((n, l) => n + (l.count ?? 0), 0);
  const summary =
    limits.length === 0 ? "Preview problem" : `Missing from the preview (${limits.length})`;
  return (
    <div className="pe-live-pill">
      <ExpandPill
        label={summary}
        pinned={open}
        onPinnedChange={setOpen}
        summary={
          <>
            <span className="pe-live-pill-dot" aria-hidden="true" />
            {summary}
          </>
        }
      >
        <div className="pe-live-limits">
          <ul>
            {limits.map((l) => (
              <li key={l.kind}>
                {l.text}
                {l.paths && l.paths.length > 0 && (
                  <ul className="pe-live-paths">
                    {l.paths.map((p) => (
                      <li key={p}>
                        <code>{p}</code>
                      </li>
                    ))}
                  </ul>
                )}
              </li>
            ))}
          </ul>
          {error && <p role="alert">{error}</p>}
          {fetchable.length > 0 && !asking && (
            <Button disabled={busy} onPress={() => setAsking(true)}>
              {busy ? "Getting the files…" : "Get the complete site"}
            </Button>
          )}
          {asking && (
            <div>
              <p>
                This downloads {files} {files === 1 ? "file" : "files"} from your host and keeps{" "}
                {files === 1 ? "it" : "them"} on this device.
              </p>
              <Button
                onPress={() => {
                  setAsking(false);
                  onGetComplete();
                }}
              >
                Download
              </Button>{" "}
              <Button onPress={() => setAsking(false)}>Cancel</Button>
            </div>
          )}
        </div>
      </ExpandPill>
    </div>
  );
}
