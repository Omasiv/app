import { RowButton } from "@pressroom/components";

/**
 * The sync chip while changes wait on this device (ADR 0062), git-style: ↑N changes to push, then
 * the sync status. One click reviews and pushes them. Nothing while none wait.
 */
export function HeldPill({
  count,
  status,
  onOpen,
}: {
  count: number;
  status?: string;
  onOpen(): void;
}) {
  if (count === 0) return null;
  return (
    <RowButton
      aria-label={`Push changes (${count})`}
      title={`${count === 1 ? "1 change" : `${count} changes`} saved on this device, not on your site yet`}
      onPress={onOpen}
    >
      <span className="pr-held-pill">
        <span className="pr-held-up" aria-hidden="true">
          <svg viewBox="0 0 12 12" width="12" height="12">
            <path
              d="M6 10V2M2.5 5.5 6 2l3.5 3.5"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.6"
            />
          </svg>
        </span>
        <span className="pr-held-text">
          <b>
            {count} {count === 1 ? "change" : "changes"} to push
          </b>
          {status && (
            <span className="pr-held-st">
              Drafts {status.charAt(0).toLowerCase() + status.slice(1)}
            </span>
          )}
        </span>
        <span className="pr-held-go" aria-hidden="true">
          Push
        </span>
      </span>
    </RowButton>
  );
}
