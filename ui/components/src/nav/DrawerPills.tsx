export interface DrawerPill {
  label: string;
  title: string;
  open: boolean;
  onToggle(): void;
  icon: "fields" | "preview" | "focus" | "research";
}

const ICONS: Record<DrawerPill["icon"], string> = {
  focus: "M3 4.5h10M3 11.5h10M3 8h10",
  fields: "M2.5 4h11M2.5 8h11M2.5 12h7",
  preview: "M10 2.5v11M3.5 2.5h9a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z",
  research: "M4 3v10M4 5.5h6M4 10.5h6M10 5.5h.01M10 10.5h.01",
};

/** Quiet footer toggles for secondary editor panels. */
export function DrawerPills({ pills }: { pills: DrawerPill[] }) {
  return (
    <span className="pr-foot-pills">
      {pills.map((pill) => (
        <button
          key={pill.label}
          type="button"
          className="pr-foot-item pr-foot-toggle"
          aria-pressed={pill.open}
          title={pill.title}
          onClick={pill.onToggle}
        >
          <svg viewBox="0 0 16 16" aria-hidden="true">
            {pill.icon === "focus" ? (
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
              <path d={ICONS[pill.icon]} fill="none" stroke="currentColor" strokeLinecap="round" />
            )}
          </svg>
          {pill.label}
        </button>
      ))}
    </span>
  );
}
