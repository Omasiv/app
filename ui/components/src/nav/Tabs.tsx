import type { KeyboardEvent, ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { IconButton } from "../controls/IconButton";
import { ChevronLeftIcon, ChevronRightIcon } from "../icons";
import { useTabsLayout } from "./web/tabsLayout";

export interface TabItem<T extends string> {
  value: T;
  label: string;
  /** A number shown muted after the label (not read as part of the name). */
  count?: number;
  /** The count is of problems (e.g. broken links): shown as a red badge. */
  alert?: boolean;
  /** Not choosable yet (e.g. a wizard step not reached). */
  disabled?: boolean;
}

export interface TabsProps<T extends string> {
  /** Ties tabs to their TabPanel: tabs get `${id}-tab-${value}`, the panel `${id}-panel`. */
  id: string;
  /** Names the tablist. */
  label: string;
  value: T;
  onChange(value: NoInfer<T>): void;
  tabs: TabItem<T>[];
  /** "pill" (default) is the toolbar pill for headers and pages; "inset" sits inside a panel. */
  surface?: "pill" | "inset";
  /** Use a labelled group of route actions rather than an in-panel tablist. */
  navigation?: boolean;
}

const Wrap = styled(View, {
  name: "TabsWrap",
  flexDirection: "row",
  alignItems: "center",
  alignSelf: "flex-start",
  maxWidth: "100%",
  minWidth: 0,
  gap: 2,
});

const Track = styled(View, {
  name: "TabsTrack",
  flexDirection: "row",
  position: "relative",
  gap: 2,
  borderRadius: "round",
  minWidth: 0,
  flexShrink: 1,
  variants: {
    surface: {
      // The toolbar pill: in a header or on a page.
      pill: {
        padding: 3,
        backgroundColor: "$glass",
        borderWidth: 1,
        borderColor: "$hair",
        backdropFilter: "blur(18px)",
      },
      // Inside a panel: a sunk track.
      inset: { padding: 2, backgroundColor: "$sunk" },
    },
  } as const,
});

const Highlight = styled(View, {
  name: "TabsHighlight",
  position: "absolute",
  left: 0,
  borderRadius: "round",
  pointerEvents: "none",
  variants: {
    surface: {
      // The chosen tab must read at a glance, in both themes.
      pill: {
        backgroundColor: "$accentWeak",
        boxShadow: "inset 0 0 0 1px color-mix(in srgb, var(--accent) 35%, transparent)",
      },
      inset: { backgroundColor: "$panel" },
    },
  } as const,
});

const Tab = styled(View, {
  name: "Tab",
  flexDirection: "row",
  alignItems: "center",
  gap: "1",
  flexShrink: 0,
  paddingHorizontal: "2.5",
  borderRadius: "round",
  borderWidth: 0,
  backgroundColor: "transparent",
  cursor: "pointer",
  // Above the highlight.
  zIndex: 1,
});

/** A row of tabs for switching what a panel shows: arrows move the choice, the chosen tab is lit, and it scrolls when it doesn't fit. */
export function Tabs<T extends string>({
  id,
  label,
  value,
  onChange,
  tabs,
  surface = "pill",
  navigation = false,
}: TabsProps<T>) {
  const pill = surface === "pill";
  const inset = pill ? 3 : 2;
  const tabHeight = surface === "pill" ? 28 : 24;
  const { ref, ind, animate, edge, step } = useTabsLayout(id, value, tabs.length);
  const tabId = (v: string) => `${id}-tab-${v}`;
  const move = (from: T, dir: 1 | -1) => {
    const at = tabs.findIndex((t) => t.value === from);
    const next = tabs[(at + dir + tabs.length) % tabs.length];
    if (!next) return;
    onChange(next.value);
    // Focus follows the choice once it has rendered.
    requestAnimationFrame(() => document.getElementById(tabId(next.value))?.focus());
    document.getElementById(tabId(next.value))?.focus();
  };
  return (
    <Wrap>
      {edge.left && (
        <IconButton size="small" label="Show earlier tabs" onPress={() => step(-1)}>
          <ChevronLeftIcon size={14} strokeWidth={2} />
        </IconButton>
      )}
      <Track
        data-tabs-root=""
        ref={(el: unknown) => {
          ref.current = el as HTMLElement | null;
        }}
        surface={surface}
        role={navigation ? "group" : "tablist"}
        aria-label={label}
        // Scrolls sideways when the tabs don't fit; the edge arrows stand in for a scrollbar.
        style={{
          overflowX: "auto",
          scrollbarWidth: "none",
          scrollSnapType: "x proximity",
          scrollPadding: "0 34px",
          overscrollBehaviorX: "contain",
        }}
      >
        {ind && (
          <Highlight
            surface={surface}
            data-tabs-indicator=""
            style={{
              top: inset,
              bottom: inset,
              // Position and size are plain layout properties moving on one easing, so the left and
              // right edges travel together. (A transform here was skipped by the style layer, so
              // the width stretched and then the pill jumped.)
              left: ind.x,
              width: ind.w,
              transition: animate
                ? "left 260ms cubic-bezier(0.3, 0.8, 0.25, 1), width 260ms cubic-bezier(0.3, 0.8, 0.25, 1)"
                : undefined,
            }}
          />
        )}
        {tabs.map((t) => {
          const on = t.value === value;
          return (
            <Tab
              key={t.value}
              height={tabHeight}
              style={{ scrollSnapAlign: "start" }}
              render={
                <button
                  type="button"
                  data-tabs-item=""
                  disabled={t.disabled}
                  data-tabs-current={on ? "true" : undefined}
                  data-tabs-value={t.value}
                  {...(navigation
                    ? { "aria-current": on ? "page" : undefined }
                    : {
                        role: "tab",
                        id: tabId(t.value),
                        "aria-selected": on,
                        "aria-controls": `${id}-panel`,
                        tabIndex: on ? 0 : -1,
                        onKeyDown: (e: KeyboardEvent<HTMLButtonElement>) => {
                          const dir = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
                          if (!dir) return;
                          e.preventDefault();
                          move(t.value, dir);
                        },
                      })}
                />
              }
              opacity={t.disabled ? 0.45 : 1}
              onPress={() => !t.disabled && onChange(t.value)}
            >
              <Text
                fontFamily="body"
                fontSize="label"
                // One weight for every tab: a bold selected tab is wider than it was a moment ago, so
                // the tabs beside it shift while the highlight is still on its way.
                fontWeight="500"
                color={on ? (pill ? "$accent" : "$text") : "$muted"}
                // The colour follows the highlight in, not ahead of it.
                style={{ transition: "color 220ms ease" }}
              >
                {t.label}
              </Text>
              {t.count !== undefined && t.count > 0 && (
                <Text
                  fontFamily="body"
                  fontSize="meta"
                  fontWeight={t.alert ? "700" : "400"}
                  color={t.alert ? "$red" : on && pill ? "$accent" : "$faint"}
                  backgroundColor={t.alert ? "$redBg" : "transparent"}
                  borderRadius={7}
                  paddingHorizontal={t.alert ? 5 : 0}
                  aria-hidden
                >
                  {t.count}
                </Text>
              )}
            </Tab>
          );
        })}
      </Track>
      {edge.right && (
        <IconButton size="small" label="Show more tabs" onPress={() => step(1)}>
          <ChevronRightIcon size={14} strokeWidth={2} />
        </IconButton>
      )}
    </Wrap>
  );
}

/** The panel a Tabs row controls; pass the same `id` and the chosen `value`. */
export function TabPanel({
  id,
  value,
  children,
}: {
  id: string;
  value: string;
  children: ReactNode;
}) {
  return (
    <div id={`${id}-panel`} role="tabpanel" aria-labelledby={`${id}-tab-${value}`}>
      {children}
    </div>
  );
}
