import { useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { styled, Text, View } from "@tamagui/core";

const Bubble = styled(View, {
  name: "Tooltip",
  position: "fixed" as "absolute",
  zIndex: 1000,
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

/** Explains its trigger on hover or focus, above it, in a layer a clipped row can't cut off. */
export function Tooltip({ content, children }: TooltipProps) {
  const ref = useRef<HTMLSpanElement>(null);
  const [at, setAt] = useState<{ x: number; y: number } | null>(null);
  const show = () => {
    const r = ref.current?.getBoundingClientRect();
    if (r) setAt({ x: r.left + r.width / 2, y: r.top });
  };
  const hide = () => setAt(null);
  return (
    <span
      ref={ref}
      role="img"
      aria-label={content}
      style={{ display: "inline-flex", alignItems: "center", cursor: "help" }}
      onMouseEnter={show}
      onMouseLeave={hide}
      onFocus={show}
      onBlur={hide}
    >
      {children}
      {at &&
        createPortal(
          <Bubble
            style={{ left: at.x, top: at.y, transform: "translate(-50%, calc(-100% - 6px))" }}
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
