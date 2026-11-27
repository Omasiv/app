import { useEffect, useRef, useState, type ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { Button } from "../controls/Button";
import { Popover } from "./Popover";

export interface MenuItem {
  label: string;
  onSelect(): void;
  disabled?: boolean;
  /** Why it is off, or what it does. */
  title?: string;
  danger?: boolean;
  /** A choice among several: marked with a tick, and read as a radio in the menu. */
  checked?: boolean;
}

export interface MenuProps {
  /** Names the trigger and the menu, e.g. "More actions". */
  label: string;
  items: MenuItem[];
  /** What the trigger shows (a kebab by default); text makes it a small button. */
  trigger?: ReactNode;
  /** An icon before trigger text. */
  icon?: ReactNode;
  placement?: "top" | "bottom" | "left" | "right";
  /** Open when the mouse hovers over the trigger, in addition to keyboard and touch activation. */
  openOnHover?: boolean;
  /** The trigger is off (e.g. while a write runs). */
  disabled?: boolean;
}

const KEBAB = (
  <svg viewBox="0 0 16 16" aria-hidden="true" width="14" height="14">
    <circle cx="8" cy="3" r="1.3" fill="currentColor" />
    <circle cx="8" cy="8" r="1.3" fill="currentColor" />
    <circle cx="8" cy="13" r="1.3" fill="currentColor" />
  </svg>
);

const List = styled(View, {
  name: "MenuList",
  minWidth: 160,
  maxHeight: "calc(100vh - 24px)",
  overflowY: "auto",
  overscrollBehavior: "contain",
  gap: 1,
});

const Item = styled(View, {
  name: "MenuItem",
  flexDirection: "row",
  alignItems: "center",
  height: 28,
  paddingHorizontal: "2",
  borderRadius: 6,
  borderWidth: 0,
  backgroundColor: { default: "transparent", hover: "$sunk", focus: "$sunk" },
  cursor: "pointer",
  variants: { disabled: { true: { opacity: 0.5, cursor: "default" } } } as const,
});

/** A button that opens a short list of actions: arrows move, Enter picks, Escape or a click away closes. */
export function Menu({
  label,
  items,
  trigger,
  icon,
  placement = "bottom",
  openOnHover = false,
  disabled,
}: MenuProps) {
  const [open, setOpen] = useState(false);
  const [focusRequested, setFocusRequested] = useState(false);
  const list = useRef<HTMLElement | null>(null);
  const usable = () =>
    Array.from(
      list.current?.querySelectorAll<HTMLButtonElement>(
        'button:is([role="menuitem"], [role="menuitemradio"]):not(:disabled)',
      ) ?? [],
    );
  // Focus the first usable item once the menu has rendered.
  useEffect(() => {
    if (!open || (openOnHover && !focusRequested)) return;
    const t = setTimeout(() => usable()[0]?.focus(), 0);
    return () => clearTimeout(t);
  }, [open, openOnHover, focusRequested]);
  const changeOpen = (next: boolean) => {
    setOpen(next && !disabled);
    if (!next) setFocusRequested(false);
  };
  const move = (dir: 1 | -1) => {
    const all = usable();
    if (all.length === 0) return;
    const at = all.indexOf(document.activeElement as HTMLButtonElement);
    all[(at + dir + all.length) % all.length]?.focus();
  };
  return (
    <Popover
      open={open && !disabled}
      onOpenChange={changeOpen}
      placement={placement}
      openOnHover={openOnHover && !disabled}
      trigger={
        <Button
          size="small"
          variant="ghost"
          icon={trigger === undefined ? (icon ?? KEBAB) : icon}
          title={trigger === undefined ? label : undefined}
          aria-label={trigger === undefined ? label : undefined}
          aria-haspopup="menu"
          aria-expanded={open && !disabled}
          disabled={disabled}
          onPress={() => {
            if (openOnHover) setFocusRequested(true);
            changeOpen(openOnHover || !open);
          }}
        >
          {trigger}
        </Button>
      }
    >
      <List
        ref={(el: unknown) => {
          list.current = el as HTMLElement | null;
        }}
        role="menu"
        aria-label={label}
        onKeyDown={(e: { key: string; preventDefault(): void }) => {
          if (e.key === "ArrowDown") move(1);
          else if (e.key === "ArrowUp") move(-1);
          else return;
          e.preventDefault();
        }}
      >
        {items.map((i) => (
          <Item
            key={i.label}
            disabled={i.disabled}
            render={
              <button
                type="button"
                role={i.checked === undefined ? "menuitem" : "menuitemradio"}
                aria-checked={i.checked}
                disabled={i.disabled}
                title={i.title}
              />
            }
            onPress={
              i.disabled
                ? undefined
                : () => {
                    changeOpen(false);
                    i.onSelect();
                  }
            }
          >
            <Text fontFamily="body" fontSize="body" color={i.danger ? "$red" : "$text"}>
              {i.label}
            </Text>
            {i.checked && (
              <View marginLeft="auto" paddingLeft="3" color="$accent" aria-hidden>
                <svg
                  viewBox="0 0 16 16"
                  width="12"
                  height="12"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                >
                  <path d="M3 8.5l3.2 3L13 4.5" strokeLinecap="round" strokeLinejoin="round" />
                </svg>
              </View>
            )}
          </Item>
        ))}
      </List>
    </Popover>
  );
}
