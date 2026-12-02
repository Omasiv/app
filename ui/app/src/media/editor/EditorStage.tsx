import type { ReactNode } from "react";

/**
 * The full-window editor layout: a top bar, the picture filling the rest, and a floating bottom
 * slot for the tool bar and its card (the picture stays behind it).
 */
export function EditorStage({
  top,
  bottom,
  children,
}: {
  top: ReactNode;
  bottom: ReactNode;
  children: ReactNode;
}) {
  return (
    <div className="ie-stage">
      <div className="ie-top">{top}</div>
      <div className="ie-picture">{children}</div>
      <div className="ie-float">{bottom}</div>
    </div>
  );
}
