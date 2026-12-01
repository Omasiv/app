import type { ReactNode, Ref } from "react";

export interface NavigationListProps {
  children: ReactNode;
  /** Screen-owned viewport layout, not control chrome. */
  className?: string;
  containerRef?: Ref<HTMLDivElement>;
  /** Matches the focusable primary control of each item, excluding secondary actions. */
  itemSelector: string;
  itemAction?: { key: string; run(item: HTMLElement): void };
  /** Items per row, for a grid: Up and Down then move a whole row. One (a plain list) by default. */
  columns?: number;
}

/** Arrow navigation between primary list controls; fields keep their native caret keys. */
export function NavigationList({
  children,
  className,
  containerRef,
  itemSelector,
  itemAction,
  columns = 1,
}: NavigationListProps) {
  return (
    <div
      className={className}
      ref={containerRef}
      onKeyDown={(event) => {
        if (
          event.defaultPrevented ||
          event.nativeEvent.isComposing ||
          event.metaKey ||
          event.ctrlKey ||
          event.altKey
        )
          return;
        const target = event.target as HTMLElement;
        if (
          target.closest("input, select, textarea, [contenteditable]:not([contenteditable=false])")
        )
          return;
        const items = Array.from(
          event.currentTarget.querySelectorAll<HTMLElement>(itemSelector),
        ).filter((item) => !item.matches(":disabled, [aria-disabled=true]"));
        if (!items.length) return;
        const at = items.indexOf(document.activeElement as HTMLElement);
        const step =
          event.key === "ArrowDown"
            ? columns
            : event.key === "ArrowUp"
              ? -columns
              : event.key === "ArrowRight"
                ? 1
                : event.key === "ArrowLeft"
                  ? -1
                  : 0;
        let next: number | undefined;
        if (step) {
          // Nothing focused yet: the first item takes focus, as before.
          // Past the top or the start, focus stays where it is; past the end, it goes to the last.
          next = at < 0 ? 0 : at + step < 0 ? at : Math.min(items.length - 1, at + step);
        }
        if (next !== undefined) {
          event.preventDefault();
          items[next]?.focus();
        } else if (
          itemAction &&
          event.key.toLowerCase() === itemAction.key.toLowerCase() &&
          at >= 0
        ) {
          event.preventDefault();
          itemAction.run(items[at]!);
        }
      }}
    >
      {children}
    </div>
  );
}
