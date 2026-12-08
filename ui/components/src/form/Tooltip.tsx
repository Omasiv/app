import { useState, type FocusEvent, type MouseEvent, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { styled, Text, View } from "@tamagui/core";

const Bubble = styled(View, {
  name: "Tooltip",
  position: "fixed" as "absolute",
  // Above every overlay (dialogs sit above 1000), so a tooltip inside a dialog is never under it.
  zIndex: 2147483000,
  // Sized to its words (up to 280), not to the room left beside its trigger: a label at the
  // window's edge, like a rail's, would otherwise wrap word by word.
  width: "max-content",
  maxWidth: 280,
  paddingVertical: 5,
  paddingHorizontal: 10,
  borderRadius: 8,
  backgroundColor: "$panel",
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--float)",
  pointerEvents: "none",
});

interface Placement {
  x: number;
  y: number;
  below: boolean;
  /** Where the label sits: above or below its trigger, or to its left (a sidebar's icons). */
  side: "above" | "left";
}

/**
 * The one hover label for every icon control: the same bubble, above its trigger (below it near the
 * top of the window), or to its left for a sidebar, in a layer nothing can cover. `bind` goes on the
 * trigger; `bubble` is rendered beside it.
 */
export function useHoverLabel(content: string, side: "above" | "left" = "above") {
  const [at, setAt] = useState<Placement | null>(null);
  const place = (el: HTMLElement, pointerX?: number) => {
    const r = el.getBoundingClientRect();
    if (side === "left") {
      setAt({ x: r.left - 8, y: r.top + r.height / 2, below: false, side: "left" });
      return;
    }
    // Above the trigger, unless it sits too close to the top of the window (the header): then below.
    const below = r.top < 56;
    // Kept 148px from either side (the bubble is up to 280 wide), so a trigger at the window's edge
    // doesn't push it out.
    const x = Math.min(Math.max(pointerX ?? r.left + r.width / 2, 148), window.innerWidth - 148);
    setAt({ x, y: below ? r.bottom : r.top, below, side: "above" });
  };
  const bind = {
    onMouseEnter: (e: MouseEvent<HTMLElement>) => place(e.currentTarget, e.clientX),
    // Only a label that follows the pointer needs to move with it; a left-side one stays put.
    onMouseMove:
      side === "above"
        ? (e: MouseEvent<HTMLElement>) => place(e.currentTarget, e.clientX)
        : undefined,
    onMouseLeave: () => setAt(null),
    onFocus: (e: FocusEvent<HTMLElement>) => place(e.currentTarget),
    onBlur: () => setAt(null),
  };
  const bubble = at
    ? createPortal(
        <Bubble
          style={{
            left: at.x,
            top: at.y,
            transform:
              at.side === "left"
                ? "translate(-100%, -50%)"
                : at.below
                  ? "translate(-50%, 6px)"
                  : "translate(-50%, calc(-100% - 6px))",
          }}
        >
          <Text fontFamily="body" fontSize={12} color="$text">
            {content}
          </Text>
        </Bubble>,
        document.body,
      )
    : null;
  return { bind, bubble };
}

export interface TooltipProps {
  /** The explanation; also the trigger's accessible name. */
  content: string;
  children: ReactNode;
}

/** Explains its trigger on hover or focus, above it (below it near the top of the window), in a layer a clipped row can't cut off. */
export function Tooltip({ content, children }: TooltipProps) {
  const { bind, bubble } = useHoverLabel(content);
  return (
    <span
      role="img"
      aria-label={content}
      style={{ display: "inline-flex", alignItems: "center", cursor: "help" }}
      {...bind}
    >
      {children}
      {bubble}
    </span>
  );
}
