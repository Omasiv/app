import { useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";

/**
 * Shows `tip` above its children on hover or keyboard focus, in a fixed layer so a clipped row
 * can't cut it off. The text is also the element's accessible description.
 */
export function HoverTip({
  tip,
  children,
  className,
}: {
  tip: string;
  children: ReactNode;
  className?: string;
}) {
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
      className={className}
      aria-label={tip}
      role="img"
      onMouseEnter={show}
      onMouseLeave={hide}
      onFocus={show}
      onBlur={hide}
    >
      {children}
      {at &&
        createPortal(
          <span
            className="pr-tip pr-tip-above"
            role="presentation"
            style={{ left: at.x, top: at.y }}
          >
            {tip}
          </span>,
          document.body,
        )}
    </span>
  );
}
