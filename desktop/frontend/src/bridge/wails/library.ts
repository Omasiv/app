import {
  LibraryFileChoice as BoundLibraryFileChoice,
  Service,
  type LibraryStatus as BoundLibrary,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, LibraryStatus } from "@omasiv/bridge";

// The Library repo (notes, scratchpad and maps live in it) and the Reader's own repo.

const toLibrary = (l: BoundLibrary): LibraryStatus => ({
  set: l.set,
  repoUrl: l.repoURL,
  branch: l.branch,
  accountId: l.accountID,
  lastSync: String(l.lastSync),
});

export const libraryBridge = {
  getLibrary: async () => toLibrary(await Service.GetLibrary()),
  setLibrary: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.SetLibrary(repoUrl, branch, accountId ?? "")),
  createLibrary: async () => toLibrary(await Service.CreateLibrary()),
  attachLibrary: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.AttachLibrary(repoUrl, branch, accountId ?? "")),
  unlinkLibrary: async () => toLibrary(await Service.UnlinkLibrary()),
  removeLibrary: () => Service.RemoveLibrary(),
  getReaderRepo: async () => toLibrary(await Service.GetReaderRepo()),
  createReaderRepo: async () => toLibrary(await Service.CreateReaderRepo()),
  setReaderRepo: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.SetReaderRepo(repoUrl, branch, accountId ?? "")),
  attachReaderRepo: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.AttachReaderRepo(repoUrl, branch, accountId ?? "")),
  unlinkReaderRepo: async () => toLibrary(await Service.UnlinkReaderRepo()),
  removeReaderRepo: () => Service.RemoveReaderRepo(),
  syncReaderRepo: async () => toLibrary(await Service.SyncReaderRepo()),
  syncLibrary: async () => toLibrary(await Service.SyncLibrary()),
  getLibrarySyncState: async () => {
    const s = await Service.GetLibrarySyncState();
    return { pending: s.pending, revision: s.revision, conflicts: s.conflicts ?? [] };
  },
  resolveLibraryFiles: async (expectedRevision, choices) => {
    const s = await Service.ResolveLibraryFiles(
      expectedRevision,
      choices.map((x) => new BoundLibraryFileChoice({ path: x.path, choice: x.choice })),
    );
    return { pending: s.pending, revision: s.revision, conflicts: s.conflicts ?? [] };
  },
} satisfies Partial<Bridge>;
