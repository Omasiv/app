import {
  useLayoutEffect,
  useRef,
  useState,
  type FocusEvent,
  type MouseEvent,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { styled, Text, View, type TamaguiElement } from "@tamagui/core";

/** The widest a label bubble grows. */
const BUBBLE_MAX = 280;

const Bubble = styled(View, {
  name: "Tooltip",
  position: "fixed" as "absolute",
  // Above every overlay (dialogs sit above 1000), so a tooltip inside a dialog is never under it.
  zIndex: 2147483000,
  // Sized to its words (up to 280), not to the room left beside its trigger: a label at the
  // window's edge, like a rail's, would otherwise wrap word by word.
  width: "max-content",
  maxWidth: BUBBLE_MAX,
  paddingVertical: 5,
  paddingHorizontal: 10,
  borderRadius: 8,
  backgroundColor: "$panel",
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--float)",
  pointerEvents: "none",
});

/** A label keeps this much room from either window edge, beyond its own half-width. */
const EDGE_GAP = 8;
/** Above this height from the top of the window, the header is in the way: labels go below. */
const HEADER_BOTTOM = 56;

/** Where a label sits: above or below its trigger, or to its left (a sidebar's icons). */
type At = "above" | "below" | "left";

const TRANSFORM: Record<At, string> = {
  above: "translate(-50%, calc(-100% - 6px))",
  below: "translate(-50%, 6px)",
  left: "translate(-100%, -50%)",
};

interface Placement {
  x: number;
  y: number;
  at: At;
}

/**
 * The one hover label for every icon control: the same bubble, above its trigger (below it near the
 * top of the window), or to its left for a sidebar, in a layer nothing can cover. `bind` goes on the
 * trigger; `bubble` is rendered beside it.
 */
export function useHoverLabel(content: string, side: "above" | "left" = "above") {
  const [at, setAt] = useState<Placement | null>(null);
  // The bubble's left edge once it is measured: centred over the trigger, kept inside the window.
  const [left, setLeft] = useState<number | null>(null);
  const bubbleRef = useRef<TamaguiElement | null>(null);
  useLayoutEffect(() => {
    const el = bubbleRef.current;
    if (!at || !el || at.at === "left") {
      setLeft(null);
      return;
    }
    // Clamp by the label's real width: a fixed margin pushed short labels far from their trigger.
    const half = el.getBoundingClientRect().width / 2 + EDGE_GAP;
    setLeft(Math.min(Math.max(at.x, half), window.innerWidth - half));
  }, [at]);
  // Centred over the trigger, always: a label that followed the pointer drifted off small controls.
  const place = (el: HTMLElement) => {
    const r = el.getBoundingClientRect();
    if (side === "left") {
      setAt({ x: r.left - 8, y: r.top + r.height / 2, at: "left" });
      return;
    }
    // Above the trigger, or below it when it sits under the header.
    const below = r.top < HEADER_BOTTOM;
    setAt({ x: r.left + r.width / 2, y: below ? r.bottom : r.top, at: below ? "below" : "above" });
  };
  const bind = {
    onMouseEnter: (e: MouseEvent<HTMLElement>) => place(e.currentTarget),
    onMouseLeave: () => setAt(null),
    onFocus: (e: FocusEvent<HTMLElement>) => place(e.currentTarget),
    onBlur: () => setAt(null),
  };
  const bubble = at
    ? createPortal(
        <Bubble
          ref={bubbleRef}
          style={{ left: left ?? at.x, top: at.y, transform: TRANSFORM[at.at] }}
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
