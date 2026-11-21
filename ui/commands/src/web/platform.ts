/** macOS (and iOS) get ⌘; the same rule tinykeys uses for $mod. */
export function detectPlatform(): "mac" | "other" {
  return typeof navigator === "object" && /Mac|iPod|iPhone|iPad/.test(navigator.platform)
    ? "mac"
    : "other";
}
