import { ChevronRightIcon, Divider, RowButton } from "@pressroom/components";
import type { ActivityItem } from "@pressroom/bridge";
import { timeAgo } from "../drafts";

const labels: Record<string, string> = {
  "site-added": "Added site",
  save: "Saved draft",
  publish: "Published",
  discard: "Discarded draft",
  sync: "Synced",
};

export interface ActivityCardProps {
  title: string;
  items: ActivityItem[];
  /** The site's name for an item, when the list spans sites; leave out inside one site. */
  siteName?(siteId: string): string;
  onOpen(item: ActivityItem): void;
}

/** What happened lately: one row per event, newest first. */
export function ActivityCard({ title, items, siteName, onOpen }: ActivityCardProps) {
  return (
    <section className="pr-activity-section" aria-label={title}>
      <Divider title={title} as="h2" />
      {items.length === 0 ? (
        <p className="pr-status">Nothing yet. Saves and publishes show up here.</p>
      ) : (
        <ul className="pr-activity">
          {items.map((item) => (
            <li key={item.id} data-kind={item.kind}>
              <RowButton onPress={() => onOpen(item)}>
                <b>{item.entry?.path ?? labels[item.kind] ?? item.kind}</b>
                <span className="pr-status pr-activity-kind">
                  {" "}
                  {labels[item.kind] ?? item.kind}
                  {siteName ? ` on ${siteName(item.siteId)}` : ""}
                </span>
                <time dateTime={item.at}>{timeAgo(item.at, Date.now())}</time>
                <ChevronRightIcon className="pr-activity-go" />
              </RowButton>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
