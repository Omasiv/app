/** What has focus now, to restore later; null without a DOM. */
export function currentFocus(): HTMLElement | null {
  return typeof document === "undefined" ? null : (document.activeElement as HTMLElement | null);
}

/** After the closing overlay lets go (next frame): focus back on `el` if it's still on the page, then `then`. */
export function restoreFocus(el: HTMLElement | null, then?: () => void): void {
  requestAnimationFrame(() => {
    if (el?.isConnected) el.focus();
    then?.();
  });
}
