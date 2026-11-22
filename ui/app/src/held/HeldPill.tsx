/** The site's "Push changes (N)" pill; nothing while no change is waiting. */
export function HeldPill({ count, onOpen }: { count: number; onOpen(): void }) {
  if (count === 0) return null;
  return (
    <button
      type="button"
      className="pr-pill-btn pr-held-pill"
      title="Changes saved on this device that aren't on your site yet"
      onClick={onOpen}
    >
      Push changes ({count})
    </button>
  );
}
