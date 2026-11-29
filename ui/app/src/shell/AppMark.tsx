/**
 * The app mark at its small size: the brand pack's `mark-small` (brand/svg/mark), whose heavier
 * strokes hold up below 40 px. The paths are the pack's; the colours are the theme's (ring `--text`,
 * lines `--muted`, accent line `--accent`), which match the pack's light and dark versions, so one
 * drawing follows the scheme. Use the full mark from the pack at 40 px and above.
 */
export function AppMark({ size = 20 }: { size?: number }) {
  const line = {
    fill: "none",
    strokeWidth: 62,
    strokeLinecap: "round",
  } as const;
  return (
    <svg
      className="pr-app-mark"
      width={size}
      height={(size * 451) / 526}
      viewBox="0 0 526 451"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M420 195 A198 198 0 1 0 197 420"
        fill="none"
        stroke="var(--text)"
        strokeWidth={70}
        strokeLinecap="round"
      />
      <path d="M262 262 H488 M262 410 H440" {...line} stroke="var(--muted)" />
      <path d="M262 336 H500" {...line} stroke="var(--accent)" />
    </svg>
  );
}
