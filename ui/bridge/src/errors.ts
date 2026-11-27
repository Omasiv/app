/**
 * Why a write was refused as a conflict:
 * - "stale": the draft or entry changed elsewhere since it was opened; reload.
 * - "path": the publish branch changed the entry's file; choose a version.
 * - "has-draft": a direct save to an entry that has a draft.
 * - "held": a change waiting to be pushed clashes with the host; settle it in Push changes.
 */
export type ConflictKind = "stale" | "path" | "has-draft" | "held";

export interface ConflictInfo {
  kind: ConflictKind;
  /** The file in conflict; "" if unknown. */
  path: string;
}

const conflictTag = /\s*\[conflict:(stale|path|has-draft|held):([^\]]*)\]\s*$/;

const unboundTag = /\s*\[media-unbound:([^\]]*)\]\s*$/;

/** The media target an upload needs a storage identity for, from the core's "[media-unbound:<name>]" tag. */
export function unboundMediaOf(e: unknown): string | null {
  const m = unboundTag.exec(e instanceof Error ? e.message : String(e));
  return m ? m[1] : null;
}

/** The conflict a rejected write reported (the core tags its message), or undefined. */
export function conflictOf(err: unknown): ConflictInfo | undefined {
  const m = conflictTag.exec(err instanceof Error ? err.message : String(err));
  return m ? { kind: m[1] as ConflictKind, path: m[2] } : undefined;
}

/** Why adding a site failed, from the core's "[add:<kind>]" or "[add:<kind>:<detail>]" tag. */
export type AddFailureKind = "not-installed" | "auth" | "folder";
const addTag = /\s*\[add:(not-installed|auth|folder)(?::([^\]]*))?\]\s*$/;

/** The reason adding a site failed, when the core tagged it; `detail` is where to install the app for "not-installed". */
export function addFailureOf(err: unknown): { kind: AddFailureKind; detail: string } | undefined {
  const m = addTag.exec(err instanceof Error ? err.message : String(err));
  return m ? { kind: m[1] as AddFailureKind, detail: m[2] ?? "" } : undefined;
}

const offlineTag = /\s*\[offline\]\s*$/;

/** True if err is the core's "no connection to the host": a sync or publish that waits for the network. Saves never are. */
export function isOffline(err: unknown): boolean {
  return offlineTag.test(err instanceof Error ? err.message : String(err));
}

/** An error's message for people: without the conflict, media or offline tag. */
export function errorText(err: unknown): string {
  const raw = err instanceof Error ? err.message : String(err);
  const local = localErrorText(raw);
  if (local) return local;
  return raw
    .replace(conflictTag, "")
    .replace(unboundTag, "")
    .replace(addTag, "")
    .replace(offlineTag, "");
}

const messageOf = (err: unknown): string => (err instanceof Error ? err.message : String(err));

/** True if err is the core's "map changed elsewhere since it was opened": reload the map. */
export function isMapStale(err: unknown): boolean {
  return messageOf(err).includes("map changed elsewhere since it was opened");
}

/** True if err is the core's "map not found". */
export function isMapNotFound(err: unknown): boolean {
  return messageOf(err).includes("map not found");
}

/** True if err is the core's "map format is unsupported and read-only". */
export function isMapReadOnly(err: unknown): boolean {
  return messageOf(err).includes("map format is unsupported and read-only");
}

/** True if err is the core's "map edit is invalid" (an op that cannot apply; nothing was written). */
export function isMapInvalid(err: unknown): boolean {
  return messageOf(err).includes("map edit is invalid");
}

/** True if err is the core's "no library set up". */
export function isNoLibrary(err: unknown): boolean {
  return (err instanceof Error ? err.message : String(err)).includes("no library set up");
}

/** The core's local-site errors (ADR 0063), said in plain words; "" for any other error. */
function localErrorText(msg: string): string {
  const dirty = /uncommitted changes in: (.+)$/m.exec(msg);
  if (dirty)
    return `These files have changes you haven't committed: ${dirty[1]}. Commit or stash them, then publish again.`;
  if (msg.includes("a rebase or merge is in progress in the folder"))
    return "Finish the rebase or merge in your folder, then publish again.";
  const gone = /([^\s:]+): api: the site's branch is no longer in the repository/.exec(msg);
  if (gone) return `The branch ${gone[1]} isn't in this repository any more. Pick a branch.`;
  return "";
}
