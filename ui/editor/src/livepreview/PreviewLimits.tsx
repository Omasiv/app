import { useState } from "react";
import type { PreviewLimit } from "@pressroom/bridge";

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
  if (limits.length === 0 && !error) return null;
  const fetchable = limits.filter((l) => l.fetchable);
  const files = fetchable.reduce((n, l) => n + (l.count ?? 0), 0);
  return (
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
        <button type="button" disabled={busy} onClick={() => setAsking(true)}>
          {busy ? "Getting the files…" : "Get the complete site"}
        </button>
      )}
      {asking && (
        <div>
          <p>
            This downloads {files} {files === 1 ? "file" : "files"} from your host and keeps{" "}
            {files === 1 ? "it" : "them"} on this device.
          </p>
          <button
            type="button"
            onClick={() => {
              setAsking(false);
              onGetComplete();
            }}
          >
            Download
          </button>
          <button type="button" onClick={() => setAsking(false)}>
            Cancel
          </button>
        </div>
      )}
    </div>
  );
}
