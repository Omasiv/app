import type { UpdateStatus } from "@omasiv/bridge";

/** " 0.0.2" for the version found, or nothing. */
function versionPart(s: UpdateStatus): string {
  return s.availableVersion ? ` ${s.availableVersion}` : "";
}

/** One sentence for where the updates are now. The Go side sets the phase; this only words it. */
export function updateSummary(s: UpdateStatus): string {
  switch (s.phase) {
    case "disabled":
      return s.error ? `Updates are off. ${s.error}` : "Updates are off in this development build.";
    case "idle":
      return s.automatic
        ? "omasiv checks for updates when it starts, then every 24 hours."
        : "Automatic checks are off. Check for updates to look now.";
    case "checking":
      return "Checking for updates…";
    case "up-to-date":
      return `omasiv ${s.currentVersion} is up to date.`;
    case "downloading":
      return `Downloading omasiv${versionPart(s)}…`;
    case "ready":
      return `omasiv${versionPart(s)} is ready. Restart to finish updating.`;
    case "error":
      return "The last check failed.";
  }
}

/** When the last check finished, in words; empty before the first one. */
export function lastCheckedText(s: UpdateStatus): string {
  if (!s.lastChecked) return "";
  const when = new Date(s.lastChecked);
  if (Number.isNaN(when.getTime())) return "";
  return `Last checked ${when.toLocaleString()}.`;
}

/** Whether a check or a download is in progress, so the check button waits. */
export function isBusy(s: UpdateStatus): boolean {
  return s.phase === "checking" || s.phase === "downloading";
}
