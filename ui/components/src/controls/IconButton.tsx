import { cloneElement, isValidElement, type ReactNode, type SVGProps } from "react";
import { styled, View } from "@tamagui/core";
import { isOmasivIcon } from "../icons";
import { useHoverLabel } from "../form/Tooltip";

const Square = styled(View, {
  name: "IconButton",
  width: 28,
  height: 28,
  alignItems: "center",
  justifyContent: "center",
  borderRadius: 8,
  borderWidth: 0,
  backgroundColor: { default: "transparent", hover: "$sunk" },
  color: "$muted",
  cursor: "pointer",
  opacity: { default: 1, press: 0.8 },
  variants: {
    size: {
      default: {},
      small: { width: 22, height: 22, borderRadius: 6 },
      // The height of a text input, to sit beside one in a form row.
      field: { width: 30, height: 30 },
      // The height of SearchPill and the pill Select, with a hairline edge like them.
      pill: { width: 34, height: 34, borderRadius: 17, borderWidth: 1, borderColor: "$hair" },
    },
    // A destructive action: red at rest, a red wash on hover.
    danger: {
      true: { color: "$red", backgroundColor: { default: "transparent", hover: "$redBg" } },
    },
    // A filled round button: a panel fill (filled) or the accent (primary), for a page's own actions.
    tone: {
      plain: {},
      filled: { backgroundColor: { default: "$panel", hover: "$sunk" }, borderColor: "$hair" },
      primary: {
        backgroundColor: { default: "$accent", hover: "$accent" },
        borderColor: "$accent",
        color: "$accentInk",
      },
    },
    pressed: { true: { backgroundColor: "$sunk", color: "$text" } },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

export interface IconButtonProps {
  /** The accessible name, also shown on hover. */
  label: string;
  /** The icon (an svg or a glyph). */
  children: ReactNode;
  onPress?(): void;
  disabled?: boolean;
  /** A toggle: whether it is on. */
  pressed?: boolean;
  size?: "default" | "small" | "field" | "pill";
  /** Filled, round fills: `filled` for a neutral action, `primary` for the page's main one. */
  tone?: "plain" | "filled" | "primary";
  /** A destructive action: red icon, red wash on hover. */
  danger?: boolean;
  /** Overrides the hover text (defaults to label). */
  title?: string;
  "aria-expanded"?: boolean;
  "aria-haspopup"?: "menu" | "dialog" | "listbox" | boolean;
}

// An svg with no size of its own would collapse or blow up; give it the icon box (16, or 12 small).
function sized(icon: ReactNode, px: number): ReactNode {
  if (!isValidElement<SVGProps<SVGSVGElement> & { size?: number }>(icon)) return icon;
  const p = icon.props;
  if (icon.type === "svg") {
    if (p.width !== undefined || p.height !== undefined) return icon;
    return cloneElement(icon, { width: px, height: px });
  }
  if (isOmasivIcon(icon.type)) {
    if (p.size !== undefined || p.width !== undefined || p.height !== undefined) return icon;
    return cloneElement(icon, { size: px });
  }
  return icon;
}

/** A square, borderless button holding only an icon. */
export function IconButton({
  label,
  children,
  onPress,
  disabled,
  pressed,
  size = "default",
  tone = "plain",
  danger,
  title,
  ...aria
}: IconButtonProps) {
  // The hover label is the library's own bubble, the same as every other icon's.
  const tip = useHoverLabel(title ?? label);
  return (
    <>
      <Square
        size={size}
        tone={tone}
        danger={!!danger}
        pressed={!!pressed}
        disabled={disabled}
        render={
          <button
            type="button"
            aria-label={label}
            aria-pressed={pressed}
            disabled={disabled}
            {...aria}
            {...tip.bind}
          />
        }
        onPress={disabled ? undefined : onPress}
      >
        {sized(children, size === "small" ? 12 : 16)}
      </Square>
      {tip.bubble}
    </>
  );
}
