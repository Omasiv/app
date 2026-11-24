import { cloneElement, isValidElement, type ReactNode, type SVGProps } from "react";
import { styled, Text, View } from "@tamagui/core";

const Round = styled(View, {
  name: "Fab",
  position: "relative",
  width: 28,
  height: 28,
  alignItems: "center",
  justifyContent: "center",
  borderRadius: 999,
  borderWidth: 0,
  backgroundColor: { default: "transparent", hover: "$sunk" },
  color: { default: "$muted", hover: "$text" },
  cursor: "pointer",
  opacity: { default: 1, press: 0.8 },
  variants: {
    // A pressed action (quotes showing) is filled, not just tinted.
    pressed: {
      true: {
        backgroundColor: { default: "$accent", hover: "$accent" },
        color: { default: "$accentInk", hover: "$accentInk" },
      },
    },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

const Count = styled(Text, {
  name: "FabCount",
  position: "absolute",
  top: -2,
  right: -2,
  minWidth: 14,
  height: 14,
  paddingHorizontal: 3,
  borderRadius: 999,
  backgroundColor: "$accent",
  color: "$accentInk",
  fontFamily: "body",
  fontSize: 9.5,
  fontWeight: "600",
  lineHeight: 14,
  textAlign: "center",
  pointerEvents: "none",
});

export interface FabProps {
  /** The accessible name, also shown on hover. */
  label: string;
  /** The icon (an svg or a glyph). */
  children: ReactNode;
  onPress?(): void;
  disabled?: boolean;
  /** A toggle: whether it is on. */
  pressed?: boolean;
  /** A small number on its corner (e.g. how many quotes). */
  count?: number;
  /** Overrides the hover text (defaults to label). */
  title?: string;
  "aria-expanded"?: boolean;
  "aria-haspopup"?: "menu" | "dialog" | "listbox" | boolean;
}

function sized(icon: ReactNode): ReactNode {
  if (!isValidElement<SVGProps<SVGSVGElement>>(icon) || icon.type !== "svg") return icon;
  const p = icon.props;
  if (p.width !== undefined || p.height !== undefined) return icon;
  return cloneElement(icon, { width: 16, height: 16 });
}

/** A round action on a floating bar over content (the Reader's article actions). */
export function Fab({
  label,
  children,
  onPress,
  disabled,
  pressed,
  count,
  title,
  ...rest
}: FabProps) {
  return (
    <Round
      pressed={!!pressed}
      disabled={disabled}
      render={
        <button
          type="button"
          aria-label={label}
          title={title ?? label}
          aria-pressed={pressed}
          disabled={disabled}
        />
      }
      onPress={disabled ? undefined : onPress}
      {...rest}
    >
      {sized(children)}
      {count != null && count > 0 && <Count aria-hidden>{count}</Count>}
    </Round>
  );
}
