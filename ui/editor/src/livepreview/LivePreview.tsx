import type { PreviewPage, PreviewStatus } from "@pressroom/bridge";
import { PreviewFrame } from "./PreviewFrame";
import { PreviewLimits } from "./PreviewLimits";
import { PreviewMissing } from "./PreviewMissing";

export interface LivePreviewProps {
  status: PreviewStatus;
  /** Where to point the frame (previewPage); null until known. */
  page: PreviewPage | null;
  busy?: boolean;
  error?: string;
  onStart(): void;
  onCheckAgain(): void;
  onCopy(command: string): void;
  onOpenUrl(url: string): void;
  onOpenBrowser(url: string): void;
  onGetComplete(): void;
  /** Restarts the site's server. */
  onRestart?(): void;
  /** Stops the site's server. */
  onStop?(): void;
}

/** The live preview in whatever state the generator is in. */
export function LivePreview({
  status,
  page,
  busy,
  error,
  onStart,
  onCheckAgain,
  onCopy,
  onOpenUrl,
  onOpenBrowser,
  onGetComplete,
  onRestart,
  onStop,
}: LivePreviewProps) {
  switch (status.state) {
    case "unavailable":
      return (
        <p className="pe-live-note">{status.message || "The live preview isn't available here."}</p>
      );
    case "missing":
      return (
        <PreviewMissing
          needs={status.needs}
          onCopy={onCopy}
          onOpenUrl={onOpenUrl}
          onCheckAgain={onCheckAgain}
        />
      );
    case "starting":
      return <p role="status">Starting the preview…</p>;
    case "failed":
      return (
        <div className="pe-live-failed">
          <p>{status.message || "The preview could not start."}</p>
          {status.log && <pre>{status.log}</pre>}
          <button type="button" onClick={onStart}>
            Try again
          </button>
        </div>
      );
    case "ready":
      return (
        <div>
          {page ? (
            <PreviewFrame
              url={page.url}
              note={page.note}
              onOpenBrowser={onOpenBrowser}
              onRestart={onRestart}
              onStop={onStop}
              restarting={busy}
            />
          ) : (
            <p role="status">Loading the page…</p>
          )}
          <PreviewLimits
            limits={status.limits}
            busy={busy}
            error={error}
            onGetComplete={onGetComplete}
          />
        </div>
      );
    default:
      return (
        <button type="button" onClick={onStart}>
          Start preview
        </button>
      );
  }
}
