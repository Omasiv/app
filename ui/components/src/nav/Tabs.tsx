import type { ReactNode } from "react";
import { styled, Text, View } from "@tamagui/core";
import { IconButton } from "../controls/IconButton";
import { useTabsLayout } from "./web/tabsLayout";

export interface TabItem<T extends string> {
  value: T;
  label: string;
  /** A number shown muted after the label (not read as part of the name). */
  count?: number;
  /** The count is of problems (e.g. broken links): shown as a red badge. */
  alert?: boolean;
}

export interface TabsProps<T extends string> {
  /** Ties tabs to their TabPanel: tabs get `${id}-tab-${value}`, the panel `${id}-panel`. */
  id: string;
  /** Names the tablist. */
  label: string;
  value: T;
  onChange(value: NoInfer<T>): void;
  tabs: TabItem<T>[];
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
  padding: 2,
  gap: 2,
  borderRadius: "round",
  backgroundColor: "$sunk",
  minWidth: 0,
  flexShrink: 1,
});

const Highlight = styled(View, {
  name: "TabsHighlight",
  position: "absolute",
  top: 2,
  bottom: 2,
  left: 0,
  borderRadius: "round",
  backgroundColor: "$panel",
  boxShadow: "var(--shadow)",
  pointerEvents: "none",
});

const Tab = styled(View, {
  name: "Tab",
  flexDirection: "row",
  alignItems: "center",
  gap: "1",
  flexShrink: 0,
  height: 24,
  paddingHorizontal: "2.5",
  borderRadius: "round",
  borderWidth: 0,
  backgroundColor: "transparent",
  cursor: "pointer",
  // Above the highlight.
  zIndex: 1,
});

const chevron = (d: string) => (
  <svg
    viewBox="0 0 24 24"
    width="14"
    height="14"
    aria-hidden="true"
    fill="none"
    stroke="currentColor"
    strokeWidth="2"
  >
    <path d={d} />
  </svg>
);

/** A row of tabs for switching what a panel shows: arrows move the choice, the chosen tab is lit, and it scrolls when it doesn't fit. */
export function Tabs<T extends string>({ id, label, value, onChange, tabs }: TabsProps<T>) {
  const { ref, ind, animate, edge, step } = useTabsLayout(value);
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
          {chevron("M15 6l-6 6 6 6")}
        </IconButton>
      )}
      <Track
        ref={(el: unknown) => {
          ref.current = el as HTMLElement | null;
        }}
        role="tablist"
        aria-label={label}
        // Scrolls sideways when the tabs don't fit; the edge arrows stand in for a scrollbar.
        style={{ overflowX: "auto", scrollbarWidth: "none" }}
      >
        {ind && (
          <Highlight
            style={{
              transform: `translateX(${ind.x}px)`,
              width: ind.w,
              transition: animate ? "transform 200ms ease, width 200ms ease" : undefined,
            }}
          />
        )}
        {tabs.map((t) => {
          const on = t.value === value;
          return (
            <Tab
              key={t.value}
              render={
                <button
                  type="button"
                  role="tab"
                  id={tabId(t.value)}
                  aria-selected={on}
                  aria-controls={`${id}-panel`}
                  tabIndex={on ? 0 : -1}
                  onKeyDown={(e) => {
                    const dir = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
                    if (!dir) return;
                    e.preventDefault();
                    move(t.value, dir);
                  }}
                />
              }
              onPress={() => onChange(t.value)}
            >
              <Text
                fontFamily="body"
                fontSize="label"
                fontWeight="500"
                color={on ? "$text" : "$muted"}
              >
                {t.label}
              </Text>
              {t.count !== undefined && t.count > 0 && (
                <Text
                  fontFamily="body"
                  fontSize="meta"
                  fontWeight={t.alert ? "700" : "400"}
                  color={t.alert ? "$red" : "$faint"}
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
          {chevron("M9 6l6 6-6 6")}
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
