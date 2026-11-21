import type { Account, SiteSummary } from "@pressroom/bridge";

/** Names of the sites that sign in with an account. */
export const sitesOf = (a: Account, sites: SiteSummary[]) =>
  sites.filter((s) => s.accountId === a.id).map((s) => s.name);

/** The account most sites use is the default git identity (ties: the first). */
export function defaultAccountId(accounts: Account[], sites: SiteSummary[]): string {
  let best = accounts[0]?.id ?? "";
  let most = -1;
  for (const a of accounts) {
    const n = sites.filter((s) => s.accountId === a.id).length;
    if (n > most) {
      best = a.id;
      most = n;
    }
  }
  return best;
}

/** "Field Notes, Darkroom", "All sites except Darkroom", or "No sites". */
export function usesText(
  a: Account,
  accounts: Account[],
  sites: SiteSummary[],
  isDefault: boolean,
): string {
  const mine = sitesOf(a, sites);
  if (!isDefault) return mine.length ? mine.join(", ") : "No sites";
  const others = sites.filter((s) => s.accountId && s.accountId !== a.id).map((s) => s.name);
  if (accounts.length > 1 && others.length) return `All sites except ${others.join(", ")}`;
  return sites.length ? "All sites" : "No sites";
}

/** Distinct commit identities: accounts with their own author, plus the default for the rest. */
export function identityCount(accounts: Account[]): number {
  const own = accounts.filter((a) => a.authorName || a.authorEmail).length;
  return own + (accounts.some((a) => !a.authorName && !a.authorEmail) ? 1 : 0);
}
