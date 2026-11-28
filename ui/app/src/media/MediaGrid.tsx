import type { ReactNode } from "react";
import type { MediaItem, MediaVersion } from "@pressroom/bridge";
import { RowButton } from "@pressroom/components";

interface MediaGridProps {
  items: MediaItem[];
  renderThumbnail?(item: MediaItem): ReactNode;
  unavailable?(item: MediaItem): boolean;
  onSelect(item: MediaItem): void;
}

export function MediaGrid({ items, renderThumbnail, unavailable, onSelect }: MediaGridProps) {
  return (
    <ul className="pr-media-grid" aria-label="Media assets">
      {items.map((item) => (
        <li key={item.id}>
          <RowButton
            appearance="tile"
            vertical
            disabled={unavailable?.(item)}
            onPress={() => onSelect(item)}
          >
            {renderThumbnail?.(item)}
            <span>{(item.path || item.key || item.id).split("/").at(-1)}</span>
          </RowButton>
        </li>
      ))}
    </ul>
  );
}

interface MediaChoice {
  id: string;
  url: string;
  alt: string | null;
  version?: MediaVersion;
}

interface PickFromMediaProps {
  items: MediaItem[];
  entryPath: string;
  draft?: string;
  onPick(choice: MediaChoice): void;
}

export function relativeReference(entryPath: string, assetPath: string): string {
  const directory = entryPath.split("/").slice(0, -1);
  const asset = assetPath.split("/");
  let common = 0;
  while (common < directory.length && directory[common] === asset[common]) common++;
  return (
    "../".repeat(directory.length - common) + asset.slice(common).map(encodeURIComponent).join("/")
  );
}

export function PickFromMedia({ items, entryPath, draft, onPick }: PickFromMediaProps) {
  const versionFor = (item: MediaItem) =>
    item.versions.find((version) => version.draft && version.draft === draft) ??
    item.versions.find((version) => !version.draft);
  const unavailable = (item: MediaItem) =>
    item.source === "repo" ? !versionFor(item) || !!versionFor(item)?.deleted : !item.url;
  return (
    <MediaGrid
      items={items.filter((item) => item.kind === "image")}
      unavailable={unavailable}
      onSelect={(item) =>
        onPick({
          id: item.id,
          url: item.url ?? relativeReference(entryPath, item.path),
          alt: (versionFor(item)?.metadata ?? item.metadata).alt,
          version: versionFor(item),
        })
      }
    />
  );
}
