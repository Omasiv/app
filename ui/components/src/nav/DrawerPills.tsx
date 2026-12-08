import {
  PanelRight,
  Info,
  Link,
  ListChecks,
  Map,
  Network,
  Rows3,
  Share2,
  type LucideIcon,
} from "lucide-react";
import { FocusIcon } from "../icons/icons";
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
  fields: Rows3,
  preview: PanelRight,
  map: Map,
  links: Link,
  relations: Network,
  info: Info,
  checklist: ListChecks,
  crosspost: Share2,
} satisfies Record<string, LucideIcon>;

function PillGlyph({ icon: Icon }: { icon: LucideIcon }) {
  return <Icon size={16} aria-hidden="true" />;
}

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
        {pill.icon === "focus" ? <FocusIcon /> : <PillGlyph icon={ICONS[pill.icon]} />}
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
