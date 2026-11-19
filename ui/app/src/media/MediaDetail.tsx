import type { MediaItem, MediaTargetStatus, MediaVersion } from "@pressroom/bridge";

interface MediaDetailProps {
  item: MediaItem;
  targetStatuses?: MediaTargetStatus[];
  usageIncomplete?: boolean;
  onPreview?(item: MediaItem, version?: MediaVersion): void;
}

export function MediaDetail({ item, targetStatuses, usageIncomplete, onPreview }: MediaDetailProps) {
  return (
    <section aria-label="Media details">
      <h2>{item.path || item.key}</h2>
      <p>{item.source === "s3" ? "Object storage" : "Repository"}</p>
      {onPreview && (item.source === "s3" ? (
        <button type="button" onClick={() => onPreview(item)}>Preview asset</button>
      ) : item.versions.filter((version) => !version.deleted).map((version) => (
        <button type="button" key={version.draft ?? version.rev} onClick={() => onPreview(item, version)}>
          {version.draft ? `Preview draft ${version.draft}` : "Preview published asset"}
        </button>
      )))}
      {item.lfs && <p>Git LFS {item.lfs === "pointer" ? "pointer" : "tracked path"}</p>}
      <p>{item.size === null ? "Size unknown" : `${item.size.toLocaleString()} bytes`}</p>
      {targetStatuses?.filter((status) => item.targets.includes(status.target) && !status.complete).map((status) => (
        <p key={status.target}>Incomplete inventory ({status.reason})</p>
      ))}
      {usageIncomplete && <p>Some content could not be checked for references.</p>}
      {item.usage.length > 0 ? (
        <ul aria-label="References">
          {item.usage.map(({ entry, version }) => (
            <li key={JSON.stringify([entry, version])}>{entry.path} ({version.draft ? "Draft" : "Published"})</li>
          ))}
        </ul>
      ) : !usageIncomplete && <p>No references found</p>}
    </section>
  );
}
