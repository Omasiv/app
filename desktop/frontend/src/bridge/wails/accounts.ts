import {
  AccountUpdate as BoundAccountUpdate,
  AddAccountRequest as BoundAddAccount,
  AddStorageRequest as BoundAddStorage,
  Service,
  StartSignInRequest as BoundStartSignIn,
  StorageUpdate as BoundStorageUpdate,
  type Account as BoundAccount,
  type StorageIdentity as BoundStorage,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Kind as BoundKind } from "../../../bindings/github.com/omasiv/app/core/hosts";
import type { Account, AuthKind, Bridge, HostKind, StorageIdentity } from "@omasiv/bridge";

// Accounts (forge sign-in and tokens) and S3-compatible storage.

const toStorage = (x: BoundStorage): StorageIdentity => ({
  id: x.id,
  label: x.label,
  kind: "s3",
  endpoint: x.endpoint,
  accessKeyHint: x.accessKeyHint,
  createdAt: String(x.createdAt),
  ...(x.region ? { region: x.region } : {}),
});

const toAccount = (a: BoundAccount): Account => ({
  id: a.id,
  host: a.host,
  kind: a.kind as HostKind,
  ...(a.username ? { username: a.username } : {}),
  label: a.label,
  createdAt: String(a.createdAt),
  auth: a.auth as AuthKind,
  ...(a.remoteId ? { remoteId: a.remoteId } : {}),
  ...(a.avatarUrl ? { avatarUrl: a.avatarUrl } : {}),
  ...(a.authorName ? { authorName: a.authorName } : {}),
  ...(a.authorEmail ? { authorEmail: a.authorEmail } : {}),
});

export const accountsBridge = {
  listAccounts: async () => (await Service.ListAccounts()).map(toAccount),
  addAccount: async (req) =>
    toAccount(
      await Service.AddAccount(
        new BoundAddAccount({ ...req, kind: req.kind as BoundKind | undefined }),
      ),
    ),
  removeAccount: (accountId) => Service.RemoveAccount(accountId),
  updateAccount: async (accountId, u) =>
    toAccount(
      await Service.UpdateAccount(
        accountId,
        new BoundAccountUpdate({
          label: u.label ?? null,
          authorName: u.authorName ?? null,
          authorEmail: u.authorEmail ?? null,
        }),
      ),
    ),
  setAccountToken: (accountId, token) => Service.SetAccountToken(accountId, token),
  startSignIn: async (req) => {
    const r = await Service.StartSignIn(
      new BoundStartSignIn({ host: req.host, accountId: req.accountId ?? "" }),
    );
    return {
      id: r.id,
      userCode: r.userCode,
      verificationUri: r.verificationUri,
      expiresAt: String(r.expiresAt),
    };
  },
  waitSignIn: async (signInId) => toAccount(await Service.WaitSignIn(signInId)),
  cancelSignIn: (signInId) => Service.CancelSignIn(signInId),
  listStorage: async () => (await Service.ListStorage()).map(toStorage),
  addStorage: async (req) =>
    toStorage(await Service.AddStorage(new BoundAddStorage({ ...req, region: req.region ?? "" }))),
  updateStorage: async (id, u) =>
    toStorage(
      await Service.UpdateStorage(
        id,
        new BoundStorageUpdate({
          label: u.label ?? null,
          endpoint: u.endpoint ?? null,
          region: u.region ?? null,
          accessKey: u.accessKey ?? null,
          secret: u.secret ?? null,
        }),
      ),
    ),
  removeStorage: (id) => Service.RemoveStorage(id),
  checkStorage: async (id, bucket) => {
    const r = await Service.CheckStorage(id, bucket);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
} satisfies Partial<Bridge>;
