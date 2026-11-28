import type { ReactNode, SVGProps } from "react";

export interface IconProps extends SVGProps<SVGSVGElement> {
  /** Width and height in pixels (defaults to 16). */
  size?: number;
  /** Accessible label; when omitted, the icon is decorative (`aria-hidden`). */
  label?: string;
}

const iconComponents = new WeakSet<object>();

/** True when `type` is an icon component created with `createIcon`. */
export function isPressroomIcon(type: unknown): boolean {
  return typeof type === "function" && iconComponents.has(type);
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
