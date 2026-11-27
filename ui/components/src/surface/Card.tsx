import type { ReactNode } from "react";
import { styled, View } from "@tamagui/core";

const Frame = styled(View, {
  name: "Card",
  position: "relative",
  flexDirection: "column",
  minWidth: 0,
  overflow: "hidden",
  borderRadius: 12,
  borderWidth: 1,
  borderColor: "$hair",
  backgroundColor: { default: "$panel", hover: "$sunk" },
});

/** A responsive grid of cards: as many columns as fit at `min` px each. Flat, no elevation. */
export function CardGrid({
  label,
  min = 260,
  children,
}: {
  label: string;
  min?: number;
  children: ReactNode;
}) {
  return (
    <ul
      aria-label={label}
      style={{
        display: "grid",
        gridTemplateColumns: `repeat(auto-fill, minmax(min(${min}px, 100%), 1fr))`,
        gap: 12,
        listStyle: "none",
        margin: 0,
        padding: 0,
      }}
    >
      {children}
    </ul>
  );
}

export interface CardProps {
  /** Names the button that opens the card, e.g. "Open Garden". */
  openLabel: string;
  onOpen(): void;
  /** A picture across the top. */
  media?: ReactNode;
  /** Controls in the top-right corner (a menu): they work without opening the card. */
  actions?: ReactNode;
  /** The card is the current one (open, or reached with the keyboard). */
  selected?: boolean;
  children: ReactNode;
}

/**
 * A hairline-bordered card that opens as a whole: a button covers it, and `actions` sit above
 * that button. The page stays flat, so the card has a border and no shadow.
 */
export function Card({ openLabel, onOpen, media, actions, selected, children }: CardProps) {
  return (
    <Frame
      render={<li />}
      style={selected ? { borderColor: "var(--accent)" } : undefined}
      aria-current={selected ? "true" : undefined}
    >
      <button
        type="button"
        aria-label={openLabel}
        onClick={onOpen}
        style={{
          position: "absolute",
          inset: 0,
          width: "100%",
          height: "100%",
          border: 0,
          background: "transparent",
          cursor: "pointer",
          zIndex: 0,
        }}
      />
      <div style={{ pointerEvents: "none", display: "flex", flexDirection: "column", minWidth: 0 }}>
        {media}
        <div
          style={{ padding: "10px 12px 12px", display: "flex", flexDirection: "column", gap: 4 }}
        >
          {children}
        </div>
      </div>
      {actions && (
        <div style={{ position: "absolute", top: 6, right: 6, zIndex: 1 }}>{actions}</div>
      )}
    </Frame>
  );
}
