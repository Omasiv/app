import { Notice } from "@pressroom/components";
import type { EntryRef, MediaItem, MediaTargetStatus, MediaVersion } from "@pressroom/bridge";
import { formatOf, formatSize, mediaName } from "./mediaFacts";

interface MediaDetailProps {
  item: MediaItem;
  targetStatuses?: MediaTargetStatus[];
  usageIncomplete?: boolean;
  onPreview?(item: MediaItem, version?: MediaVersion): void;
  onOpenEntry?(ref: EntryRef): void;
  /** Pixels, once the picture has loaded. Read from the image itself, so the list never has to open every file. */
  dimensions?: { width: number; height: number };
}

/** What is known about one file: its facts, where it is stored and which entries use it. */
export function MediaDetail({
  item,
  targetStatuses,
  usageIncomplete,
  onPreview,
  onOpenEntry,
  dimensions,
}: MediaDetailProps) {
  const path = item.path || item.key || "";
  const gaps =
    targetStatuses?.filter((status) => item.targets.includes(status.target) && !status.complete) ??
    [];
  return (
    <section aria-label="Media details" className="md-detail">
      <div className="md-kv">
        <span>Path</span>
        <span className="md-mono" title={path}>
          {path}
          <button
            type="button"
            className="md-link"
            onClick={() => void navigator.clipboard?.writeText(path)}
            aria-label={`Copy path of ${mediaName(item)}`}
          >
            Copy
          </button>
        </span>
        <span>Size</span>
        <span>{formatSize(item.size)}</span>
        <span>Format</span>
        <span>{formatOf(item)}</span>
        {item.modified && (
          <>
            <span>Modified</span>
            <span>
              <time dateTime={item.modified}>
                {new Date(item.modified).toLocaleDateString(undefined, { dateStyle: "medium" })}
              </time>
            </span>
          </>
        )}
        {dimensions && (
          <>
            <span>Dimensions</span>
            <span>
              {dimensions.width} × {dimensions.height} px
            </span>
          </>
        )}
        <span>Stored in</span>
        <span>{item.source === "s3" ? "Object storage" : "Repository"}</span>
      </div>
      {item.lfs && (
        <p className="md-hint">Git LFS {item.lfs === "pointer" ? "pointer" : "tracked path"}</p>
      )}
      {onPreview &&
        (item.source === "s3" ? (
          <button type="button" className="md-btn" onClick={() => onPreview(item)}>
            Preview asset
          </button>
        ) : (
          item.versions
            .filter((version) => !version.deleted)
            .map((version) => (
              <button
                type="button"
                className="md-btn"
                key={version.draft ?? version.rev}
                onClick={() => onPreview(item, version)}
              >
                {version.draft ? `Preview draft ${version.draft}` : "Preview published asset"}
              </button>
            ))
        ))}
      {gaps.map((status) => (
        <Notice key={status.target} kind="warn">
          Incomplete inventory ({status.reason})
        </Notice>
      ))}
      <h4 className="md-h">
        Used in <span className="md-chip">{item.usage.length}</span>
      </h4>
      {item.usage.length > 0 ? (
        <ul aria-label="References" className="md-use">
          {item.usage.map(({ entry, version }) => (
            <li key={JSON.stringify([entry, version])}>
              <button type="button" disabled={!onOpenEntry} onClick={() => onOpenEntry?.(entry)}>
                <span className="t">
                  {entry.path} ({version.draft ? "Draft" : "Published"})
                  <small>{entry.collection}</small>
                </span>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        !usageIncomplete && <p className="md-hint">No references found</p>
      )}
      {usageIncomplete && (
        <Notice kind="info">
          Some content could not be checked for references. Some uses may be missing.
        </Notice>
      )}
    </section>
  );
}
