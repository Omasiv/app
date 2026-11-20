/** The 16 px stroke icons of the side navigation, from the design canvas. Decorative: the label goes next to them. */
const PATHS = {
  home: <><path d="M3 11l9-7 9 7" /><path d="M5 10v10h14V10" /></>,
  library: <path d="M6 3h12v18l-6-4-6 4z" />,
  overview: <path d="M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z" />,
  doc: <><path d="M14 3H6v18h12V7z" /><path d="M14 3v4h4" /></>,
  folder: <path d="M3 6h6l2 2h10v11H3z" />,
  media: <><rect x="3" y="4" width="18" height="16" rx="2" /><circle cx="9" cy="10" r="2" /><path d="M21 17l-5-5-9 8" /></>,
  drafts: <path d="M4 20h4L19 9l-4-4L4 16z" />,
  health: <path d="M3 12h4l3-7 4 14 3-7h4" />,
  tag: <><path d="M3 3h8l10 10-8 8L3 11z" /><circle cx="7.5" cy="7.5" r="1.5" /></>,
  settings: <><circle cx="12" cy="12" r="3" /><path d="M12 2v3M12 19v3M4.2 4.2l2.1 2.1M17.7 17.7l2.1 2.1M2 12h3M19 12h3M4.2 19.8l2.1-2.1M17.7 6.3l2.1-2.1" /></>,
  plus: <path d="M12 5v14M5 12h14" />,
} as const;

export type NavIconName = keyof typeof PATHS;

export function NavIcon({ name }: { name: NavIconName }) {
  return (
    <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden style={{ flex: "none" }}>
      {PATHS[name]}
    </svg>
  );
}
