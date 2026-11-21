import { useState } from "react";

export interface PreviewFrameProps {
  url: string;
  /** Why this is not the entry's own page. */
  note?: string;
  onOpenBrowser(url: string): void;
}

/** The site's own page, served by its generator, in a frame. */
export function PreviewFrame({ url, note, onOpenBrowser }: PreviewFrameProps) {
  const [load, setLoad] = useState(0);
  return (
    <div className="pe-live">
      <div className="pe-toolbar">
        <button type="button" onClick={() => setLoad((n) => n + 1)}>
          Reload
        </button>
        <button type="button" onClick={() => onOpenBrowser(url)}>
          Open in browser
        </button>
      </div>
      {note && <p className="pe-live-note">{note}</p>}
      {/* The key makes a reload a new frame, which loads the page again. */}
      <iframe
        key={load}
        title="Live preview"
        src={url}
        className="pe-live-frame"
        sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
      />
    </div>
  );
}
