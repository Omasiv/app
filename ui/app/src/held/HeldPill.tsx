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
    <button
      type="button"
      className="pr-held-pill"
      aria-label={`Push changes (${count})`}
      title={`${count === 1 ? "1 change" : `${count} changes`} saved on this device, not on your site yet`}
      onClick={onOpen}
    >
      <span className="pr-held-up">
        <svg viewBox="0 0 12 12" width="11" height="11" aria-hidden="true">
          <path
            d="M6 10V2M2.5 5.5 6 2l3.5 3.5"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
          />
        </svg>
        {count}
      </span>
      {status && <span className="pr-held-st">{status}</span>}
    </button>
  );
}
