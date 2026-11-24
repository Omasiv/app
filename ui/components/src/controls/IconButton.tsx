import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";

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
    size: { default: {}, small: { width: 22, height: 22, borderRadius: 6 } },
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
  size?: "default" | "small";
  /** Overrides the hover text (defaults to label). */
  title?: string;
  "aria-expanded"?: boolean;
  "aria-haspopup"?: "menu" | "dialog" | "listbox" | boolean;
}

/** A square, borderless button holding only an icon. */
export function IconButton({
  label,
  children,
  onPress,
  disabled,
  pressed,
  size = "default",
  title,
  ...aria
}: IconButtonProps) {
  return (
    <Square
      size={size}
      pressed={!!pressed}
      disabled={disabled}
      render={
        <button
          type="button"
          aria-label={label}
          title={title ?? label}
          aria-pressed={pressed}
          disabled={disabled}
          {...aria}
        />
      }
      onPress={disabled ? undefined : onPress}
    >
      {children}
    </Square>
  );
}
