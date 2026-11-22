import { useState, type ReactNode } from "react";

export interface PreviewFrameProps {
  url: string;
  /** Why this is not the entry's own page. */
  note?: string;
  onOpenBrowser(url: string): void;
  /** Stops the site's server and starts it again; omitted = no button. */
  onRestart?(): void;
  restarting?: boolean;
  /** Stops the site's server; omitted = no button. */
  onStop?(): void;
}

const Ic = ({ d }: { d: string }) => (
  <svg
    viewBox="0 0 24 24"
    width="15"
    height="15"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.8"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d={d} />
  </svg>
);
const RELOAD = "M20 12a8 8 0 1 1-2.3-5.7M20 4v5h-5";
// Restart: an arrow coming round anticlockwise; Stop: the power symbol.
const RESTART = "M4 12a8 8 0 1 0 2.3-5.7M4 4v5h5";
const STOP = "M12 3v8M6.3 6.3a8 8 0 1 0 11.4 0";
const OPEN = "M14 4h6v6M20 4l-9 9M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5";

function Btn({
  label,
  onClick,
  disabled,
  children,
}: {
  label: string;
  onClick(): void;
  disabled?: boolean;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      className="pe-live-ic"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
    >
      {children}
    </button>
  );
}

/** The site's own page, served by its generator, in a frame with a small browser bar. */
export function PreviewFrame({
  url,
  note,
  onOpenBrowser,
  onRestart,
  restarting,
  onStop,
}: PreviewFrameProps) {
  const [load, setLoad] = useState(0);
  let where = url;
  try {
    const u = new URL(url);
    where = u.pathname + u.search;
  } catch {
    /* keep it as it is */
  }
  return (
    <div className="pe-live">
      <div className="pe-live-bar" role="toolbar" aria-label="Page">
        <Btn label="Reload" onClick={() => setLoad((n) => n + 1)}>
          <Ic d={RELOAD} />
        </Btn>
        <span className="pe-live-url" title={url}>
          {where}
        </span>
        {onRestart && (
          <Btn
            label={restarting ? "Restarting…" : "Restart server"}
            disabled={restarting}
            onClick={onRestart}
          >
            <span className={`pe-live-glyph${restarting ? " pe-live-spin" : ""}`}>
              <Ic d={RESTART} />
            </span>
          </Btn>
        )}
        {onStop && (
          <Btn label="Stop server" disabled={restarting} onClick={onStop}>
            <Ic d={STOP} />
          </Btn>
        )}
        <Btn label="Open in browser" onClick={() => onOpenBrowser(url)}>
          <Ic d={OPEN} />
        </Btn>
      </div>
      {note && <p className="pe-live-note">{note}</p>}
      <div className="pe-live-viewport">
        {/* The key makes a reload a new frame, which loads the page again. */}
        <iframe
          key={load}
          title="Live preview"
          src={url}
          className="pe-live-frame"
          sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
        />
      </div>
    </div>
  );
}
