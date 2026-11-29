import type { ReactNode } from "react";
import { styled, Text, Theme } from "@tamagui/core";
import type { StateName } from "@omasiv/theme";

const Chip = styled(Text, {
  name: "Badge",
  fontFamily: "body",
  fontSize: 10.5,
  fontWeight: "600",
  lineHeight: "18px" as unknown as number, // a bare number can be read as a multiple of the font size and push the text out of the chip
  height: 18,
  paddingHorizontal: 7,
  borderRadius: 9,
  color: "$color",
  backgroundColor: "$background",
  alignSelf: "flex-start",
  whiteSpace: "nowrap",
  variants: {
    neutral: { true: { color: "$muted", backgroundColor: "$sunk" } },
    // A readable, outlined chip for a row that is content, not a tag (e.g. what a site works with).
    md: {
      true: {
        height: 28,
        lineHeight: "26px" as unknown as number,
        paddingHorizontal: 12,
        borderRadius: 14,
        fontSize: 13,
        fontWeight: "500",
        color: "$color",
        backgroundColor: "transparent",
        borderWidth: 1,
        borderStyle: "solid",
        borderColor: "$borderColor",
      },
    },
  } as const,
});

export interface BadgeProps {
  state: StateName | "neutral";
  children: ReactNode;
  /** "md" is a larger outlined chip in the main text colour (neutral only). */
  size?: "sm" | "md";
  /** Cuts longer text with an ellipsis (e.g. tags in a narrow row). */
  maxWidth?: number;
}

/** A small chip in a state colour. */
export function Badge({ state, children, maxWidth, size = "sm" }: BadgeProps) {
  const cut =
    maxWidth != null
      ? { maxWidth, overflow: "hidden" as const, textOverflow: "ellipsis" as const }
      : {};
  if (size === "md" && state === "neutral")
    return (
      <Chip md {...cut}>
        {children}
      </Chip>
    );
  if (state === "neutral")
    return (
      <Chip neutral {...cut}>
        {children}
      </Chip>
    );
  return (
    <Theme name={state}>
      <Chip {...cut}>{children}</Chip>
    </Theme>
  );
}
