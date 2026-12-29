// Published GitHub releases, read once at build time. A failed request fails the build, so a
// site is never deployed with a changelog that silently went missing.
const REPO = "Omasiv/app";

export interface Release {
  version: string;
  tag: string;
  iso: string;
  date: string;
  prerelease: boolean;
  url: string;
  items: string[];
  assets: Record<string, string>;
}

interface ApiRelease {
  tag_name: string;
  draft: boolean;
  prerelease: boolean;
  published_at: string | null;
  html_url: string;
  body: string | null;
  assets: { name: string; browser_download_url: string }[];
}

const clean = (t: string) =>
  t
    .replace(/\*\*(.+?)\*\*/g, "$1")
    .replace(/`([^`]+)`/g, "$1")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1");

let cache: Promise<Release[]> | undefined;

async function load(): Promise<Release[]> {
  const headers: Record<string, string> = { Accept: "application/vnd.github+json" };
  const token = process.env.GITHUB_TOKEN ?? process.env.GH_TOKEN;
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(`https://api.github.com/repos/${REPO}/releases?per_page=30`, { headers });
  if (!res.ok) throw new Error(`GitHub releases request failed: ${res.status} ${res.statusText}`);
  const data = (await res.json()) as ApiRelease[];
  return data
    .filter((r) => !r.draft && r.published_at)
    .sort((a, b) => Date.parse(b.published_at!) - Date.parse(a.published_at!))
    .map((r) => ({
      version: r.tag_name.replace(/^v/, ""),
      tag: r.tag_name,
      iso: r.published_at!.slice(0, 10),
      date: new Date(r.published_at!).toLocaleDateString("en-GB", {
        day: "numeric",
        month: "short",
        year: "numeric",
        timeZone: "UTC",
      }),
      prerelease: r.prerelease,
      url: r.html_url,
      items: (r.body ?? "")
        .split(/\r?\n/)
        .map((l) => l.match(/^\s*[-*]\s+(.*)$/)?.[1])
        .filter((l): l is string => !!l)
        .map(clean),
      assets: Object.fromEntries(r.assets.map((a) => [a.name, a.browser_download_url])),
    }));
}

export const getReleases = () => (cache ??= load());

/** The newest published release, or an error if there is none. */
export async function getLatest(): Promise<Release> {
  const [latest] = await getReleases();
  if (!latest) throw new Error("No published releases on GitHub yet.");
  return latest;
}

/** The download URL of the first asset whose name ends with `suffix`, if the release has one. */
export function findAsset(release: Release, suffix: string): string | undefined {
  const name = Object.keys(release.assets).find((n) => n.endsWith(suffix));
  return name && release.assets[name];
}

/** As `findAsset`, for a file that every release must have. */
export function assetUrl(release: Release, suffix: string): string {
  const url = findAsset(release, suffix);
  if (!url) throw new Error(`${release.tag} has no asset ending in ${suffix}`);
  return url;
}
