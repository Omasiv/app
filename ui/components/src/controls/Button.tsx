import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Frame = styled(View, {
  name: "Button",
  flexDirection: "row",
  alignItems: "center",
  justifyContent: "center",
  gap: "2",
  height: "button",
  paddingHorizontal: "3",
  borderRadius: "round",
  borderWidth: 1,
  borderColor: "$line",
  backgroundColor: "$panel",
  cursor: "pointer",
  opacity: { default: 1, hover: 0.9, press: 0.8 },
  variants: {
    variant: {
      default: {},
      primary: { backgroundColor: "$accent", borderColor: "$accent" },
      danger: { backgroundColor: "$red", borderColor: "$red" },
      ghost: { backgroundColor: "transparent", borderColor: "transparent" },
      // A destructive action that is not yet confirmed: red words, no fill.
      dangerQuiet: { backgroundColor: "transparent", borderColor: "$red" },
      link: {
        backgroundColor: "transparent",
        borderColor: "transparent",
        height: "auto",
        paddingHorizontal: 0,
        borderRadius: 0,
        // A text link starts at the left and wraps from there, not centred.
        justifyContent: "flex-start",
      },
    },
    size: {
      default: {},
      small: { height: "buttonSmall", paddingHorizontal: "2.5" },
      // The height of SearchPill and the pill Select, to sit in one toolbar row with them.
      pill: { height: "pill", paddingHorizontal: "3" },
    },
    disabled: { true: { opacity: 0.5, cursor: "default" } },
  } as const,
});

const Label = styled(Text, {
  fontFamily: "body",
  fontSize: "body",
  fontWeight: "500",
  color: "$text",
  variants: {
    variant: {
      default: {},
      primary: { color: "$accentInk" },
      danger: { color: "$dangerInk" },
      ghost: {},
      dangerQuiet: { color: "$red" },
      link: { color: "$accent", textAlign: "left" },
    },
    size: { default: {}, small: { fontSize: "label" }, pill: {} },
  } as const,
});

export interface ButtonProps {
  /** `dangerQuiet` is a destructive action that opens a confirm; `danger` is the confirm itself. `link` is a text action in the accent colour, for use inside a line of text. */
  variant?: "default" | "primary" | "danger" | "dangerQuiet" | "ghost" | "link";
  size?: "default" | "small" | "pill";
  icon?: ReactNode;
  disabled?: boolean;
  onPress?(): void;
  children?: ReactNode;
  "aria-label"?: string;
  title?: string;
  type?: "button" | "submit";
  /** ID of the form to submit when the button is outside it. */
  form?: string;
  /** Take focus on mount (e.g. the safe choice in a prompt). */
  autoFocus?: boolean;
  /** Opens something (a menu, a form): whether it is open. */
  "aria-expanded"?: boolean;
  "aria-haspopup"?: "menu" | "dialog" | "listbox" | boolean;
  /** A toggle: whether it is on. */
  "aria-pressed"?: boolean;
}

/** 30 px (26 small) fully rounded button. */
export function Button({
  variant = "default",
  size = "default",
  icon,
  disabled,
  onPress,
  children,
  type = "button",
  form,
  ...rest
}: ButtonProps) {
  return (
    <Frame
      variant={variant}
      size={size}
      disabled={disabled}
      render={<button type={type} form={form} disabled={disabled} />}
      onPress={disabled ? undefined : onPress}
      {...rest}
    >
      {/* The icon takes the label's colour (svgs drawn with currentColor). */}
      {icon != null && (
        <Label variant={variant} size={size} display="flex">
          {icon}
        </Label>
      )}
      {children != null && (
        <Label variant={variant} size={size}>
          {children}
        </Label>
      )}
    </Frame>
  );
}
