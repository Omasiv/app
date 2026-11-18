/** True in the macOS desktop shell, which sets <html data-platform="mac">. */
export function isMac(): boolean {
  return typeof document !== "undefined" && document.documentElement.dataset.platform === "mac";
}
