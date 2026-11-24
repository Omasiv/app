import type { ReactNode } from "react";
import { styled, Text, Theme, View } from "@tamagui/core";
import { useThemeMode } from "@pressroom/theme/web";

const Bar = styled(View, {
  name: "ActionBar",
  position: "fixed" as "absolute",
  left: "50%",
  bottom: 24,
  zIndex: 20,
  flexDirection: "row",
  flexWrap: "wrap",
  alignItems: "center",
  gap: "1",
  paddingVertical: 5,
  paddingLeft: 14,
  paddingRight: 6,
  borderRadius: 22,
  backgroundColor: "$panel",
  boxShadow: "var(--float)",
});

export interface ActionBarProps {
  /** Names the toolbar, e.g. "Selection". */
  label: string;
  /** The line before the actions, e.g. "3 selected". */
  lead?: ReactNode;
  /** Sit at this point of the positioned container (e.g. over selected text) instead of
   * floating at the bottom of the window. */
  at?: { x: number; y: number };
  /** The actions: library Buttons, drawn on the bar's inverted theme. */
  children: ReactNode;
}

/**
 * A floating bar at the bottom of the screen for acting on a selection. It is drawn on the
 * opposite theme (dark on a light app), so the Buttons inside keep their own look on it.
 */
export function ActionBar({ label, lead, at, children }: ActionBarProps) {
  const { resolved } = useThemeMode();
  return (
    <Theme name={resolved === "dark" ? "light" : "dark"}>
      <Bar
        role="toolbar"
        aria-label={label}
        style={
          at
            ? {
                position: "absolute",
                left: at.x,
                top: at.y,
                bottom: "auto",
                zIndex: 5,
                padding: 3,
                width: "max-content",
              }
            : {
                transform: "translateX(-50%)",
                width: "max-content",
                maxWidth: "calc(100vw - 48px)",
              }
        }
      >
        {lead != null && (
          <Text fontFamily="body" fontSize={13} fontWeight="700" color="$text" marginRight="2">
            {lead}
          </Text>
        )}
        {children}
      </Bar>
    </Theme>
  );
}
