import {
  useEffect,
  useRef,
  useState,
  type MouseEvent as ReactMouseEvent,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { styled, Text, Theme, View } from "@tamagui/core";
import { useThemeMode } from "@pressroom/theme/web";
import type { MenuItem } from "./Menu";

export interface ContextMenuItem extends MenuItem {
  /** A hairline above this item, to group the list. */
  separatorBefore?: boolean;
}

export interface ContextMenuProps {
  /** Names the menu for a screen reader: "Feed actions". */
  label: string;
  /** The actions; an empty list means no menu (the system's own shows). */
  items: ContextMenuItem[];
  children: ReactNode;
}

const Surface = styled(View, {
  name: "ContextMenuSurface",
  backgroundColor: "$panel",
  borderRadius: "panel",
  borderWidth: 1,
  borderColor: "$hair",
  boxShadow: "var(--float)",
  padding: "1",
  minWidth: 190,
  gap: 1,
});

const Row = styled(View, {
  name: "ContextMenuItem",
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

const EDGE = 8;

/**
 * Right-click (or the menu key, or Shift+F10) on anything inside opens a list of actions at the
 * pointer. Arrows move, Enter picks, Escape or a click elsewhere closes. The target keeps its own
 * left-click behaviour; the system menu shows only when `items` is empty.
 */
export function ContextMenu({ label, items, children }: ContextMenuProps) {
  const [at, setAt] = useState<{ x: number; y: number } | null>(null);
  const list = useRef<HTMLElement | null>(null);
  const { resolved } = useThemeMode();
  const close = () => setAt(null);

  const open = (e: ReactMouseEvent) => {
    if (items.length === 0) return;
    e.preventDefault();
    // The innermost menu wins: a row inside a section that has its own menu.
    e.stopPropagation();
    setAt({ x: e.clientX, y: e.clientY });
  };

  // Keep it inside the window, and focus its first usable item.
  useEffect(() => {
    if (!at) return;
    const el = list.current;
    if (el) {
      const r = el.getBoundingClientRect();
      el.style.left = `${Math.max(EDGE, Math.min(at.x, window.innerWidth - r.width - EDGE))}px`;
      el.style.top = `${Math.max(EDGE, Math.min(at.y, window.innerHeight - r.height - EDGE))}px`;
      el.querySelector<HTMLButtonElement>('[role="menuitem"]:not(:disabled)')?.focus();
    }
    const down = (ev: PointerEvent) => {
      if (!list.current?.contains(ev.target as Node)) close();
    };
    // Escape belongs to the menu while it is open: claim it first (capture) so a screen's Escape
    // command, which listens later on the window, sees it was handled and does not also run.
    const key = (ev: KeyboardEvent) => {
      if (ev.key !== "Escape") return;
      ev.preventDefault();
      close();
    };
    window.addEventListener("pointerdown", down, true);
    window.addEventListener("keydown", key, true);
    window.addEventListener("blur", close);
    window.addEventListener("resize", close);
    document.addEventListener("scroll", close, true);
    return () => {
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("keydown", key, true);
      window.removeEventListener("blur", close);
      window.removeEventListener("resize", close);
      document.removeEventListener("scroll", close, true);
    };
  }, [at]);

  const move = (dir: 1 | -1) => {
    const all = Array.from(
      list.current?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]:not(:disabled)') ?? [],
    );
    if (all.length === 0) return;
    const i = all.indexOf(document.activeElement as HTMLButtonElement);
    all[(i + dir + all.length) % all.length]?.focus();
  };

  return (
    <div style={{ display: "contents" }} onContextMenu={open}>
      {children}
      {at &&
        createPortal(
          <Theme name={resolved}>
            <div
              ref={(el) => {
                list.current = el;
              }}
              style={{ position: "fixed", left: at.x, top: at.y, zIndex: 100 }}
              onContextMenu={(e) => e.preventDefault()}
            >
              <Surface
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
                  <div key={i.label}>
                    {i.separatorBefore && (
                      <View height={1} backgroundColor="$hair" marginVertical={3} aria-hidden />
                    )}
                    <Row
                      disabled={i.disabled}
                      render={
                        <button
                          type="button"
                          role="menuitem"
                          disabled={i.disabled}
                          title={i.title}
                        />
                      }
                      onPress={
                        i.disabled
                          ? undefined
                          : () => {
                              close();
                              i.onSelect();
                            }
                      }
                    >
                      <Text fontFamily="body" fontSize="body" color={i.danger ? "$red" : "$text"}>
                        {i.label}
                      </Text>
                    </Row>
                  </div>
                ))}
              </Surface>
            </div>
          </Theme>,
          document.body,
        )}
    </div>
  );
}
