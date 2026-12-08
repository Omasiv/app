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
      // A column heading that sorts: the words only, muted, lit when pointed at, in the text's own size.
      heading: {
        backgroundColor: "transparent",
        borderColor: "transparent",
        height: "auto",
        paddingHorizontal: 0,
        borderRadius: 0,
        justifyContent: "flex-start",
        // The words and the sort arrow sit in one line, the arrow level with the words.
        flexDirection: "row",
        alignItems: "center",
        // It fills its column and shrinks with it, so a long heading is cut short, not wrapped.
        width: "100%",
        minWidth: 0,
        overflow: "hidden",
        gap: 4,
      },
    },
    size: {
      default: {},
      small: { height: "buttonSmall", paddingHorizontal: "2.5" },
      // A dense row of controls: 28 px, the height of an IconButton beside it.
      row: { height: "buttonRow", paddingHorizontal: "2.5" },
      // The height of SearchPill and the pill Select, to sit in one toolbar row with them.
      pill: { height: "pill", paddingHorizontal: "3" },
    },
    // Opens something or is on (aria-expanded or aria-pressed): the accent tint, as a default or
    // ghost button shows its open state. Declared after `variant`, so it wins over the tint.
    engaged: {
      true: { backgroundColor: "$accentWeak", borderColor: "$accentWeak" },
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
      heading: { color: "$muted" },
    },
    size: { default: {}, small: { fontSize: "label" }, row: { fontSize: "label" }, pill: {} },
    engaged: { true: { color: "$accent" } },
  } as const,
});

export interface ButtonProps {
  /** `dangerQuiet` is a destructive action that opens a confirm; `danger` is the confirm itself. `link` is a text action in the accent colour, for use inside a line of text. */
  variant?: "default" | "primary" | "danger" | "dangerQuiet" | "ghost" | "link" | "heading";
  /** `row`: 28 px, to sit in a dense row of settings controls beside an IconButton. */
  size?: "default" | "small" | "row" | "pill";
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
  /** The keys that trigger it, for assistive tech (not shown). */
  "aria-keyshortcuts"?: string;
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
  // Open or on: only the plain and ghost looks change; primary and danger keep their fill.
  const engaged =
    (rest["aria-expanded"] === true || rest["aria-pressed"] === true) &&
    (variant === "default" || variant === "ghost");
  return (
    <Frame
      variant={variant}
      size={size}
      engaged={engaged}
      disabled={disabled}
      render={<button type={type} form={form} disabled={disabled} />}
      onPress={disabled ? undefined : onPress}
      {...rest}
    >
      {/* The icon takes the label's colour (svgs drawn with currentColor). */}
      {icon != null && (
        <Label variant={variant} size={size} engaged={engaged} display="flex">
          {icon}
        </Label>
      )}
      {children != null && (
        <Label variant={variant} size={size} engaged={engaged}>
          {children}
        </Label>
      )}
    </Frame>
  );
}
