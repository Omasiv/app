import type { ReactNode } from "react";
import { styled, Text, Theme } from "@tamagui/core";
import type { StateName } from "@pressroom/theme";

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
  } as const,
});

export interface BadgeProps {
  state: StateName | "neutral";
  children: ReactNode;
  /** Cuts longer text with an ellipsis (e.g. tags in a narrow row). */
  maxWidth?: number;
}

/** A small chip in a state colour. */
export function Badge({ state, children, maxWidth }: BadgeProps) {
  const cut =
    maxWidth != null
      ? { maxWidth, overflow: "hidden" as const, textOverflow: "ellipsis" as const }
      : {};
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
