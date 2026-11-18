import type { Bridge, DraftRef } from "@pressroom/bridge";

/**
 * Resolves a draft whose published file changed by keeping the draft's version:
 * it starts again from the current publish branch with its files as they are.
 * Leased on the published version read at click time (not one the user was shown): a publish that landed between the banner and the click is replaced by the draft.
 */
export async function keepMine(bridge: Bridge, siteId: string, draft: DraftRef): Promise<DraftRef> {
  const published = await bridge.getPublished(siteId, draft.entry);
  return bridge.restartDraft(siteId, draft, published.base);
}
