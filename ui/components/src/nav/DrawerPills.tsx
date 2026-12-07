import { useHoverLabel } from "../form/Tooltip";

export interface DrawerPill {
  label: string;
  title: string;
  open: boolean;
  onToggle(): void;
  icon: "fields" | "preview" | "focus" | "research" | "links" | "relations" | "history";
  /** A count shown beside the label (rail variant), e.g. broken links. Zero or unset shows none. */
  count?: number;
  /** The count is a problem: shown in the alert colour. */
  alert?: boolean;
}

const ICONS: Record<Exclude<DrawerPill["icon"], "focus">, string> = {
  fields: "M2.5 4h11M2.5 8h11M2.5 12h7",
  preview: "M10 2.5v11M3.5 2.5h9a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z",
  research: "M4 3v10M4 5.5h6M4 10.5h6M10 5.5h.01M10 10.5h.01",
  links:
    "M6.5 9.5l3-3M7 5.5l1.5-1.5a2.1 2.1 0 0 1 3 3L10 8.5M9 10.5L7.5 12a2.1 2.1 0 0 1-3-3L6 7.5",
  relations:
    "M4 4.5a1.5 1.5 0 1 0 0 .01M12 4.5a1.5 1.5 0 1 0 0 .01M8 12a1.5 1.5 0 1 0 0 .01M5.2 5.7l1.8 4.6M10.8 5.7L9 10.3",
  history: "M2.5 8a5.5 5.5 0 1 0 1.6-3.9M2.5 2.5v2.6h2.6M8 5v3.2l2 1.3",
};

/**
 * Toggles for secondary editor panels. `footer` (default) is the quiet row of pills under the
 * editor; `rail` stacks each icon over its label down the right edge, beside the panels it opens.
 */
export function DrawerPills({
  pills,
  variant = "footer",
}: {
  pills: DrawerPill[];
  variant?: "footer" | "rail";
}) {
  return (
    <span className={variant === "rail" ? "pr-rail-tabs" : "pr-foot-pills"}>
      {/* The rail shows icons only: each name is its accessible label and its hover label. */}
      {pills.map((pill) => (
        <PillButton key={pill.label} pill={pill} variant={variant} />
      ))}
    </span>
  );
}

/** One pill: the icon (and, in the footer, its name), with the library's hover label on it. */
function PillButton({ pill, variant }: { pill: DrawerPill; variant: "footer" | "rail" }) {
  const rail = variant === "rail";
  const tip = useHoverLabel(rail ? pill.label : pill.title, rail ? "left" : "above");
  return (
    <>
      <button
        type="button"
        className={rail ? "pr-rail-tab" : "pr-foot-item pr-foot-toggle"}
        aria-pressed={pill.open}
        aria-label={rail ? pill.label : undefined}
        onClick={pill.onToggle}
        {...tip.bind}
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
        {variant === "footer" && pill.label}
        {variant === "rail" && pill.count ? (
          <span className="pr-rail-count" data-alert={pill.alert ? "" : undefined}>
            {pill.count}
          </span>
        ) : null}
      </button>
      {tip.bubble}
    </>
  );
}
