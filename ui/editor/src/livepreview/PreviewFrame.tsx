import { useState, type ReactNode } from "react";
import { IconButton } from "@omasiv/components";
import { ExternalLink, Power, RefreshCw, RotateCcw, type LucideIcon } from "lucide-react";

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

const Ic = ({ icon: I }: { icon: LucideIcon }) => (
  <I size={15} strokeWidth={1.8} aria-hidden="true" />
);
const RELOAD = RefreshCw;
const RESTART = RotateCcw;
const STOP = Power;
const OPEN = ExternalLink;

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
    <IconButton label={label} disabled={disabled} onPress={onClick}>
      {children}
    </IconButton>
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
          <Ic icon={RELOAD} />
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
              <Ic icon={RESTART} />
            </span>
          </Btn>
        )}
        {onStop && (
          <Btn label="Stop server" disabled={restarting} onClick={onStop}>
            <Ic icon={STOP} />
          </Btn>
        )}
        <Btn label="Open in browser" onClick={() => onOpenBrowser(url)}>
          <Ic icon={OPEN} />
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
