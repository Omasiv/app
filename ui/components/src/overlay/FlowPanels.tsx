import { useEffect, useRef, type ReactNode, type RefObject } from "react";

/** An inline, non-modal details region. Its parent owns the dock's layout. */
export function DockedPanel({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <aside className={className} aria-label={label}>
      {children}
    </aside>
  );
}

/** A multi-step surface: announce arrival through its heading and let Escape go back once. */
export function StepFlow({
  step,
  onBack,
  backEnabled = true,
  className,
  children,
}: {
  step: string | number;
  onBack(): void;
  backEnabled?: boolean;
  className?: string;
  children: ReactNode;
}) {
  const root = useRef<HTMLDivElement>(null);
  useEffect(() => {
    root.current
      ?.querySelector<HTMLElement>('h1[tabindex="-1"], h2[tabindex="-1"], [data-step-heading]')
      ?.focus({ preventScroll: true });
  }, [step]);
  return (
    <div
      ref={root}
      className={className}
      onKeyDown={(e) => {
        if (!backEnabled || e.defaultPrevented || e.nativeEvent.isComposing || e.key !== "Escape")
          return;
        e.preventDefault();
        e.stopPropagation();
        onBack();
      }}
    >
      {children}
    </div>
  );
}

export type PickerActivation = "primary" | "alternate" | "detail" | "selection";
export interface PickerNavigationProps {
  mode: "list" | "detail";
  count: number;
  active: number;
  onActiveChange(index: number): void;
  onActivate(kind: PickerActivation): void;
  onBack(): void;
  searchRef: RefObject<HTMLInputElement | null>;
  copyRef: RefObject<HTMLTextAreaElement | null>;
  className?: string;
  children: ReactNode;
}

/** Keyboard navigation for a search picker with a detail/highlights view and selectable copy. */
export function PickerNavigation({
  mode,
  count,
  active,
  onActiveChange,
  onActivate,
  onBack,
  searchRef,
  copyRef,
  className,
  children,
}: PickerNavigationProps) {
  const root = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (mode === "detail") root.current?.focus();
    else searchRef.current?.focus();
  }, [mode, searchRef]);
  return (
    <div
      ref={root}
      className={className}
      tabIndex={-1}
      onKeyDown={(e) => {
        if (e.defaultPrevented || e.nativeEvent.isComposing) return;
        const mod = e.metaKey || e.ctrlKey;
        const inCopy = e.target === copyRef.current;
        if (e.key === "Escape") {
          e.preventDefault();
          e.stopPropagation();
          onBack();
        } else if (mode === "detail" && mod && e.key === "Enter") {
          e.preventDefault();
          onActivate("selection");
        } else if (mode === "detail" && inCopy) {
          return;
        } else if ((e.key === "ArrowDown" || e.key === "ArrowUp") && count > 0) {
          e.preventDefault();
          onActiveChange(
            (Math.min(active, count - 1) + (e.key === "ArrowDown" ? 1 : count - 1)) % count,
          );
        } else if (e.key === "Enter" && count > 0) {
          e.preventDefault();
          onActivate(
            mode === "list" && mod
              ? "detail"
              : mode === "list" && e.shiftKey
                ? "alternate"
                : "primary",
          );
        } else if (
          mode === "list" &&
          e.key === "Tab" &&
          !e.shiftKey &&
          count > 0 &&
          e.target === searchRef.current
        ) {
          e.preventDefault();
          onActivate("detail");
        } else if (mode === "detail" && e.key === "ArrowLeft") {
          e.preventDefault();
          onBack();
        }
      }}
    >
      {children}
    </div>
  );
}
