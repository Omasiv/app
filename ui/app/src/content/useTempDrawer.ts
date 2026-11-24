import { useEffect } from "react";

/**
 * On a narrow window the editor's drawers float over the page, so they're temporary: a click on
 * the page outside them closes them. The header's own buttons toggle them, so they're left alone.
 */
export function useTempDrawer(open: boolean, close: () => void) {
  useEffect(() => {
    if (!open || typeof window.matchMedia !== "function") return;
    const narrow = window.matchMedia("(max-width: 900px)");
    const onDown = (e: PointerEvent) => {
      if (!narrow.matches || !(e.target instanceof Element)) return;
      if (
        e.target.closest(
          ".pr-fields, .pr-inspector, .pr-header, .pr-foot-pills, [role=dialog], [role=menu]",
        )
      )
        return;
      close();
    };
    document.addEventListener("pointerdown", onDown);
    return () => document.removeEventListener("pointerdown", onDown);
  }, [open, close]);
}
