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
}

/** A floating panel anchored to its trigger; Escape and outside clicks close it. */
export function Popover({
  trigger,
  children,
  dark,
  open,
  onOpenChange,
  placement = "bottom",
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
    >
      <TPopover.Trigger asChild>{trigger}</TPopover.Trigger>
      <TPopover.Content padding={0} backgroundColor="transparent" borderWidth={0}>
        <Theme name={scheme}>
          <PopoverSurface>{children}</PopoverSurface>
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
});
