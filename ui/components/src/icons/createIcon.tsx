import type { ReactNode, SVGProps } from "react";
import type { LucideIcon } from "lucide-react";

export interface IconProps extends SVGProps<SVGSVGElement> {
  /** Width and height in pixels (defaults to 16). */
  size?: number;
  /** Accessible label; when omitted, the icon is decorative (`aria-hidden`). */
  label?: string;
}

const iconComponents = new WeakSet<object>();

/** True when `type` is an icon component created with `createIcon`. */
export function isOmasivIcon(type: unknown): boolean {
  return typeof type === "function" && iconComponents.has(type);
}

/**
 * An icon from the lucide set, with this library's contract: 16px by default, the same stroke
 * weight as the rest, decorative unless it has a label. IconButton sizes it like any other icon.
 */
export function liftLucide(name: string, Lucide: LucideIcon) {
  function Icon({ size = 16, label, strokeWidth = 1.75, ...rest }: IconProps) {
    return (
      <Lucide
        size={size}
        strokeWidth={strokeWidth}
        aria-hidden={label ? undefined : true}
        aria-label={label}
        role={label ? "img" : undefined}
        {...rest}
      />
    );
  }
  Icon.displayName = name;
  iconComponents.add(Icon);
  return Icon;
}

/**
 * A brand mark, drawn as its publisher's own SVG: it keeps the file's viewBox and colours, so it
 * is not stroked or recoloured. Same contract as the rest: `size`, decorative unless labelled.
 */
export function brandIcon(name: string, viewBox: string, paths: ReactNode) {
  function Icon({ size = 16, label, style, ...rest }: IconProps) {
    return (
      <svg
        viewBox={viewBox}
        width={size}
        height={size}
        aria-hidden={label ? undefined : true}
        aria-label={label}
        role={label ? "img" : undefined}
        style={{ display: "block", flexShrink: 0, ...style }}
        {...rest}
      >
        {paths}
      </svg>
    );
  }
  Icon.displayName = name;
  iconComponents.add(Icon);
  return Icon;
}

/**
 * Builds a uniform 24×24 stroke-based icon component.
 * Every icon inherits `currentColor`, uses `fill="none"`, `strokeWidth={1.75}`,
 * and round caps/joins so icons stay visually consistent across screens.
 */
export function createIcon(name: string, paths: ReactNode) {
  function Icon({
    size = 16,
    label,
    strokeWidth = 1.75,
    fill = "none",
    style,
    ...rest
  }: IconProps) {
    return (
      <svg
        viewBox="0 0 24 24"
        width={size}
        height={size}
        fill={fill}
        stroke="currentColor"
        strokeWidth={strokeWidth}
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden={label ? undefined : true}
        aria-label={label}
        role={label ? "img" : undefined}
        style={{ display: "block", flexShrink: 0, ...style }}
        {...rest}
      >
        {paths}
      </svg>
    );
  }
  Icon.displayName = name;
  iconComponents.add(Icon);
  return Icon;
}
