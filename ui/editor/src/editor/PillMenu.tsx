import type { ReactNode } from "react";
import { IconButton, Popover } from "@omasiv/components";

/** A pill button that opens a menu of its own; pressing it again closes the menu. */
export function PillMenu({
  label,
  open,
  onOpenChange,
  trigger,
  children,
}: {
  label: string;
  open: boolean;
  onOpenChange(open: boolean): void;
  trigger: ReactNode;
  children: ReactNode;
}) {
  return (
    <Popover
      label={label}
      placement="bottom"
      open={open}
      onOpenChange={onOpenChange}
      trigger={
        <IconButton label={label} size="small" pressed={open} onPress={() => onOpenChange(!open)}>
          {trigger}
        </IconButton>
      }
    >
      <Menu>{children}</Menu>
    </Popover>
  );
}

/** The list inside a pill popover: the popover is the one floating surface, so the list has no box. */
export function Menu({ children }: { children: ReactNode }) {
  return <div className="pe-menu">{children}</div>;
}
