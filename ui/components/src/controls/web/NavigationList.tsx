import type { ReactNode, Ref } from "react";

export interface NavigationListProps {
  children: ReactNode;
  /** Screen-owned viewport layout, not control chrome. */
  className?: string;
  containerRef?: Ref<HTMLDivElement>;
  /** Matches the focusable primary control of each item, excluding secondary actions. */
  itemSelector: string;
  itemAction?: { key: string; run(item: HTMLElement): void };
}

/** Arrow navigation between primary list controls; fields keep their native caret keys. */
export function NavigationList({
  children,
  className,
  containerRef,
  itemSelector,
  itemAction,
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
        let next: number | undefined;
        if (event.key === "ArrowDown" || event.key === "ArrowRight")
          next = Math.min(items.length - 1, at + 1);
        else if (event.key === "ArrowUp" || event.key === "ArrowLeft") next = Math.max(0, at - 1);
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
