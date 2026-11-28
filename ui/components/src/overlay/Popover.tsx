import type { ReactElement, ReactNode } from "react";
import { styled, Theme, View } from "@tamagui/core";
import { Popover as TPopover } from "@tamagui/popover";
import { useThemeMode } from "@pressroom/theme/web";

export interface PopoverProps {
  trigger: ReactElement;
  children: ReactNode;
  /** Inverted surface, e.g. the action bar over a text selection. */
  dark?: boolean;
  open?: boolean;
  onOpenChange?(open: boolean): void;
  placement?: "top" | "bottom" | "left" | "right";
  /** Open on pointer hover. The trigger owns keyboard and touch activation. */
  openOnHover?: boolean;
  /** Names the panel and gives it the dialog role (for a panel holding controls, not a menu). */
  label?: string;
}

/** A floating panel anchored to its trigger; Escape and outside clicks close it. */
export function Popover({
  trigger,
  children,
  dark,
  open,
  onOpenChange,
  placement = "bottom",
  openOnHover = false,
  label,
}: PopoverProps) {
  const { resolved } = useThemeMode();
  const scheme = dark ? (resolved === "dark" ? "light" : "dark") : resolved;
  return (
    // Passing open={undefined} would make it controlled and stuck closed.
    <TPopover
      {...(open === undefined ? {} : { open })}
      onOpenChange={onOpenChange}
      placement={placement}
      offset={6}
      hoverable={openOnHover ? { mouseOnly: true, delay: { open: 100, close: 200 } } : undefined}
      disableFocus
    >
      <TPopover.Trigger asChild disablePressTrigger={openOnHover}>
        {trigger}
      </TPopover.Trigger>
      <TPopover.Content
        padding={0}
        backgroundColor="transparent"
        borderWidth={0}
        onOpenAutoFocus={openOnHover ? (event) => event.cancel() : undefined}
      >
        <Theme name={scheme}>
          <PopoverSurface role={label ? "dialog" : undefined} aria-label={label}>
            {children}
          </PopoverSurface>
        </Theme>
      </TPopover.Content>
    </TPopover>
  );
}

const PopoverSurface = styled(View, {
  name: "PopoverSurface",
  testID: "popover-content",
  backgroundColor: "$panel",
  borderRadius: "panel",
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--float)",
  padding: "1",
  // Tall content scrolls inside the window instead of being cut off.
  maxHeight: "calc(100vh - 24px)",
  overflowY: "auto",
  overscrollBehavior: "contain",
});
