import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";

const Frame = styled(View, {
  name: "Button",
  render: "button",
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
    },
    size: {
      default: {},
      small: { height: 26, paddingHorizontal: 10 },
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
    variant: { default: {}, primary: { color: "$accentInk" }, danger: { color: "#ffffff" }, ghost: {} },
    size: { default: {}, small: { fontSize: "label" } },
  } as const,
});

export interface ButtonProps {
  variant?: "default" | "primary" | "danger" | "ghost";
  size?: "default" | "small";
  icon?: ReactNode;
  disabled?: boolean;
  onPress?(): void;
  children?: ReactNode;
  "aria-label"?: string;
  title?: string;
  type?: "button" | "submit";
}

/** 30 px (26 small) fully rounded button. */
export function Button({ variant = "default", size = "default", icon, disabled, onPress, children, type = "button", ...rest }: ButtonProps) {
  return (
    <Frame
      variant={variant}
      size={size}
      disabled={disabled}
      {...({ type, disabled, "aria-disabled": disabled || undefined } as object)}
      onPress={disabled ? undefined : onPress}
      {...rest}
    >
      {icon}
      {children != null && <Label {...({ variant, size } as object)}>{children}</Label>}
    </Frame>
  );
}
