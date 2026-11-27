import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";
import { Pill } from "./Pill";

const Rule = styled(View, {
  name: "PillBarDivider",
  width: 1,
  height: 18,
  marginHorizontal: "1",
  backgroundColor: "$line",
});

export interface PillBarProps {
  /** Names the toolbar, e.g. "Map tools". */
  label: string;
  children: ReactNode;
}

/** A floating pill of icon buttons: role toolbar, with PillBarDivider between groups. */
export function PillBar({ label, children }: PillBarProps) {
  return (
    <Pill boxShadow="var(--float)" render={<div role="toolbar" aria-label={label} />}>
      {children}
    </Pill>
  );
}

/** A thin line between two groups of a PillBar. */
export function PillBarDivider() {
  return <Rule aria-hidden render={<span role="presentation" />} />;
}
