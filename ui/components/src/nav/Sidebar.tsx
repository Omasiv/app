import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { isMac } from "./web/platform";

const Frame = styled(View, {
  name: "Sidebar",
  render: "nav",
  flexDirection: "column",
  gap: "3",
  padding: "2",
  variants: {
    // Room for the window buttons Wails draws at the top left on macOS.
    windowControls: { true: { paddingTop: 52 } },
  } as const,
});

export interface SidebarProps {
  label: string;
  children: ReactNode;
}

/** The side navigation. */
export function Sidebar({ label, children }: SidebarProps) {
  const mac = isMac();
  return (
    <Frame windowControls={mac} {...({ "aria-label": label, ...(mac ? { "data-window-controls": "" } : {}) } as object)}>
      {children}
    </Frame>
  );
}
