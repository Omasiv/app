import type { ReactNode } from "react";
import { Button, CloseIcon, IconButton } from "@omasiv/components";

/** The floating card that holds the open tool's controls, with the tool's own Reset when it has changes. */
export function ToolCard({
  title,
  onClose,
  onReset,
  resetLabel = "Reset",
  children,
}: {
  title: string;
  onClose(): void;
  onReset?(): void;
  resetLabel?: string;
  children: ReactNode;
}) {
  return (
    <div className="ie-card" role="group" aria-label={`${title} options`}>
      <header className="ie-card-head">
        <h2 className="ie-card-title">{title}</h2>
        {onReset && (
          <Button variant="link" onPress={onReset}>
            {resetLabel}
          </Button>
        )}
        <IconButton size="small" label={`Close ${title}`} onPress={onClose}>
          <CloseIcon />
        </IconButton>
      </header>
      <div className="ie-card-body">{children}</div>
    </div>
  );
}
