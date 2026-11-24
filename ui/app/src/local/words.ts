import type { LocalFolder, SiteSummary } from "@pressroom/bridge";

export const OPEN_FOLDER = "Open a folder";
export const OPEN_FOLDER_SUB = "A site you already have on this computer. No account needed.";
export const SIGN_LABEL = "Sign commits";
export const SIGN_HELP = "Signs the app's commits with your git signing key (GPG or SSH).";
export const LIVE_ON_PUSH = "Not live until you push. Post when it is.";

export const isLocal = (site: SiteSummary | undefined): boolean => site?.kind === "local";

/** The sidebar's status line for a local site. */
export const localStatusLine = (site: SiteSummary): string =>
  `Local folder · ${site.folder ?? ""} · ${site.branch}`;

/** The folder's last part, for the one-line dock: ".../crona/site" reads as "site". */
export const folderName = (site: SiteSummary): string =>
  (site.folder ?? "").split(/[\\/]/).filter(Boolean).pop() ?? "";

export const folderGone = (site: SiteSummary): string =>
  `The folder ${site.folder ?? ""} isn't there any more.`;

/** Why a probed folder can't be a site, as the core says it; "" = it can. */
export function refusal(f: LocalFolder): string {
  if (f.bare) return "It's a bare repository, with no working folder.";
  if (f.detached || !f.branch)
    return "No branch is checked out. Check out the branch the site publishes from.";
  if (f.shallow)
    return "It's a shallow clone. Fetch its full history first (git fetch --unshallow).";
  if (f.inProgress) return "A rebase or merge is in progress. Finish it first.";
  if (f.unsupported.length)
    return `The app can't work with this repository's settings: ${f.unsupported.join(", ")}.`;
  return "";
}
