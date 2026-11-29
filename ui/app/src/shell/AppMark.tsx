/** The app mark (ring and five lines, the third in the accent), drawn in the theme's colours so it
 * follows light and dark. */
export function AppMark({ size = 20 }: { size?: number }) {
  const line = {
    fill: "none",
    stroke: "var(--muted)",
    strokeWidth: 41,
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
        strokeWidth={49}
        strokeLinecap="round"
      />
      <path d="M248.5 248.5 H506.5" {...line} />
      <path d="M248.5 294.5 H469.5" {...line} />
      <path d="M248.5 339.5 H498.5" {...line} stroke="var(--accent)" />
      <path d="M248.5 384.5 H394.5" {...line} />
      <path d="M248.5 430.5 H486.5" {...line} />
    </svg>
  );
}
