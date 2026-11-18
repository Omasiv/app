import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { isMac } from "./web/platform";

const Bar = styled(View, {
  name: "Toolbar",
  flexDirection: "row",
  alignItems: "center",
  gap: "2",
  minHeight: 52,
  paddingHorizontal: "3",
  variants: {
    // Room for the window buttons Wails draws at the top left on macOS.
    windowControls: { true: { paddingLeft: 78 } },
  } as const,
});

const Title = styled(Text, { fontFamily: "body", fontSize: "title", fontWeight: "600", color: "$text" });

export interface ToolbarProps {
  title?: ReactNode;
  leading?: ReactNode;
  trailing?: ReactNode;
  /** Leave room for the macOS window buttons; defaults to on in the macOS shell. */
  inset?: boolean;
}

/** The bar above a pane. */
export function Toolbar({ title, leading, trailing, inset }: ToolbarProps) {
  const room = inset ?? isMac();
  return (
    <Bar windowControls={room} {...({ role: "toolbar", ...(room ? { "data-window-controls": "" } : {}) } as object)}>
      {leading}
      {title != null && <Title>{title}</Title>}
      <View flex={1} />
      {trailing}
    </Bar>
  );
}
