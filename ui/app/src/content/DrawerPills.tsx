export interface DrawerPill {
  label: string;
  title: string;
  open: boolean;
  onToggle(): void;
}

const ICONS: Record<"fields" | "preview" | "focus", string> = {
  // Three lines of text with the middle one lit: what Focus does to the page.
  focus: "M3 4.5h10M3 11.5h10M3 8h10",
  fields: "M2.5 4h11M2.5 8h11M2.5 12h7",
  preview: "M10 2.5v11M3.5 2.5h9a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z",
};

/** The editor's two drawers, as floating pills at the foot of the page (not in the header). */
export function DrawerPills({
  pills,
}: {
  pills: Array<DrawerPill & { icon: "fields" | "preview" | "focus" }>;
}) {
  return (
    <span className="pr-foot-pills">
      {pills.map((p) => (
        <button
          key={p.label}
          type="button"
          className="pr-foot-item pr-foot-toggle"
          aria-pressed={p.open}
          title={p.title}
          onClick={p.onToggle}
        >
          <svg viewBox="0 0 16 16" aria-hidden="true">
            {p.icon === "focus" ? (
              <>
                <path
                  d="M3 4.5h10M3 11.5h10"
                  fill="none"
                  stroke="currentColor"
                  strokeLinecap="round"
                  opacity="0.4"
                />
                <path
                  d="M3 8h10"
                  fill="none"
                  stroke="currentColor"
                  strokeLinecap="round"
                  strokeWidth="2"
                />
              </>
            ) : (
              <path d={ICONS[p.icon]} fill="none" stroke="currentColor" strokeLinecap="round" />
            )}
          </svg>
          {p.label}
        </button>
      ))}
    </span>
  );
}
