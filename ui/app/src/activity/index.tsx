import type { ActivityItem, CloneProgress as CloneStatus, SiteStats } from "@pressroom/bridge";

const activityLabels: Record<string, string> = {
  "site-added": "Added site",
  save: "Saved draft",
  publish: "Published",
  discard: "Discarded draft",
  sync: "Synced",
};
export const cloneLabels: Record<string, string> = {
  validating: "Validating repository",
  cloning: "Cloning repository",
  checking: "Checking repository",
  registering: "Adding site",
  completed: "Site added",
  failed: "Could not add site",
  cancelled: "Adding site cancelled",
};

export function ActivityRow({
  item,
  onOpen,
}: {
  item: ActivityItem;
  onOpen?(item: ActivityItem): void;
}) {
  const label = activityLabels[item.kind] ?? item.kind;
  return (
    <li>
      <time dateTime={item.at}>{item.at}</time>{" "}
      {onOpen ? (
        <button type="button" onClick={() => onOpen(item)}>
          {label}
        </button>
      ) : (
        <span>{label}</span>
      )}
      {item.entry && <> {item.entry.path}</>}
      {item.files && item.files > 1 ? <> · {item.files} files</> : null}
    </li>
  );
}
export function SiteCard({ item, onOpen }: { item: SiteStats; onOpen(siteId: string): void }) {
  return (
    <article>
      <button type="button" onClick={() => onOpen(item.site.id)}>
        {item.site.name}
      </button>
      {item.overview ? (
        <p>
          {item.overview.draftCount} drafts · {item.overview.conflictCount} conflicts
        </p>
      ) : (
        <p>{item.unavailable || "Counts unavailable"}</p>
      )}
    </article>
  );
}
export function CloneProgress({ progress }: { progress: CloneStatus }) {
  const active = ["validating", "cloning", "checking", "registering"].includes(progress.phase);
  return (
    <span role={progress.phase === "failed" ? "alert" : "status"}>
      {active && <span aria-hidden="true">◌ </span>}
      {cloneLabels[progress.phase] ?? progress.phase}
    </span>
  );
}
export { globalSearchSources } from "./SearchSources";
export type { SearchNavigation } from "./SearchSources";
