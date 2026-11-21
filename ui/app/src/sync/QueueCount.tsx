export interface QueueCountProps {
  count: number;
  /** The last sync failed for want of a connection. */
  offline?: boolean;
}

/** A small badge: how many things wait for the host, or that the device is offline. */
export function QueueCount({ count, offline }: QueueCountProps) {
  if (offline)
    return (
      <span className="pr-badge pr-badge-queue" aria-label="Offline">
        Offline
      </span>
    );
  if (count <= 0) return null;
  return (
    <span className="pr-badge pr-badge-queue" aria-label={`${count} waiting to sync`}>
      {count > 99 ? "99+" : count}
    </span>
  );
}
