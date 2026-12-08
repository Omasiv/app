import { useHoverLabel } from "../form/Tooltip";

export interface DrawerPill {
  label: string;
  title: string;
  open: boolean;
  onToggle(): void;
  icon: PillIcon;
  /** A count shown beside the label (rail variant), e.g. broken links. Zero or unset shows none. */
  count?: number;
  /** The count is a problem: shown in the alert colour. */
  alert?: boolean;
}

/** The icons a pill can show: the outlined ones below, and focus, drawn apart. */
export type PillIcon = keyof typeof ICONS | "focus";

const ICONS = {
  fields: "M2.5 4h11M2.5 8h11M2.5 12h7",
  preview: "M10 2.5v11M3.5 2.5h9a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2h-9a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z",
  // A folded map: the outline, and the two folds that split it into three panels.
  map: "M1.5 4L5.5 2.5L10.5 4L14.5 2.5V12L10.5 13.5L5.5 12L1.5 13.5ZM5.5 2.5V12M10.5 4V13.5",
  links:
    "M6.5 9.5l3-3M7 5.5l1.5-1.5a2.1 2.1 0 0 1 3 3L10 8.5M9 10.5L7.5 12a2.1 2.1 0 0 1-3-3L6 7.5",
  relations:
    "M4 4.5a1.5 1.5 0 1 0 0 .01M12 4.5a1.5 1.5 0 1 0 0 .01M8 12a1.5 1.5 0 1 0 0 .01M5.2 5.7l1.8 4.6M10.8 5.7L9 10.3",
  info: "M8 1.5a6.5 6.5 0 1 0 0 13a6.5 6.5 0 1 0 0-13zM8 7.5v4M8 5h.01",
  checklist: "M2.5 4.5l1.5 1.5 2.5-2.5M2.5 10.5l1.5 1.5 2.5-2.5M9 4.5h4.5M9 10.5h4.5",
  // An arrow leaving a box: sent on to other places.
  crosspost: "M9.5 2.5h4v4M13.5 2.5l-6 6M7 4H3.5v8.5H12V9",
};

/**
 * Toggles for secondary editor panels. `footer` (default) is the quiet row of pills under the
 * editor; `rail` is a column of icons down the right edge, beside the panels it opens, each named
 * by its hover label.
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
