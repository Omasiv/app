/** What has focus now, to restore later; null without a DOM. */
export function currentFocus(): HTMLElement | null {
  return typeof document === "undefined" ? null : (document.activeElement as HTMLElement | null);
}

/** Puts focus back on `el` after the closing overlay lets go, if it's still on the page. */
export function restoreFocus(el: HTMLElement | null): void {
  if (!el?.isConnected) return;
  requestAnimationFrame(() => el.focus());
}
