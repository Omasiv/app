import { useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { styled, Text, View } from "@tamagui/core";

const Bubble = styled(View, {
  name: "Tooltip",
  position: "fixed" as "absolute",
  // Above every overlay (dialogs sit above 1000), so a tooltip inside a dialog is never under it.
  zIndex: 2147483000,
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

export interface TooltipProps {
  /** The explanation; also the trigger's accessible name. */
  content: string;
  children: ReactNode;
}

/** Explains its trigger on hover or focus, above it (below it near the top of the window), in a layer a clipped row can't cut off. */
export function Tooltip({ content, children }: TooltipProps) {
  const ref = useRef<HTMLSpanElement>(null);
  const [at, setAt] = useState<{ x: number; y: number; below: boolean } | null>(null);
  const show = (pointerX?: number) => {
    const r = ref.current?.getBoundingClientRect();
    // Above the trigger, unless it sits too close to the top of the window (the header): then below.
    if (r) {
      const below = r.top < 56;
      // Kept 148px from either side (the bubble is up to 280 wide), so a trigger at the window's edge
      // doesn't push it out.
      const x = Math.min(Math.max(pointerX ?? r.left + r.width / 2, 148), window.innerWidth - 148);
      setAt({ x, y: below ? r.bottom : r.top, below });
    }
  };
  const hide = () => setAt(null);
  return (
    <span
      ref={ref}
      role="img"
      aria-label={content}
      style={{ display: "inline-flex", alignItems: "center", cursor: "help" }}
      onMouseEnter={(e) => show(e.clientX)}
      onMouseMove={(e) => show(e.clientX)}
      onMouseLeave={hide}
      onFocus={() => show()}
      onBlur={hide}
    >
      {children}
      {at &&
        createPortal(
          <Bubble
            style={{
              left: at.x,
              top: at.y,
              transform: at.below ? "translate(-50%, 6px)" : "translate(-50%, calc(-100% - 6px))",
            }}
          >
            <Text fontFamily="body" fontSize={12} color="$text">
              {content}
            </Text>
          </Bubble>,
          document.body,
        )}
    </span>
  );
}
