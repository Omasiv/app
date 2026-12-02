import type { ReactNode } from "react";
import { CloseIcon, IconButton } from "@omasiv/components";

/** The floating card that holds the open tool's controls. */
export function ToolCard({
  title,
  onClose,
  children,
}: {
  title: string;
  onClose(): void;
  children: ReactNode;
}) {
  return (
    <div className="ie-card" role="group" aria-label={`${title} options`}>
      <header className="ie-card-head">
        <h2 className="ie-card-title">{title}</h2>
        <IconButton size="small" label={`Close ${title}`} onPress={onClose}>
          <CloseIcon />
        </IconButton>
      </header>
      <div className="ie-card-body">{children}</div>
    </div>
  );
}
