import type {
  Account, AuthKind, Bridge, Collection, HostKind, Field, FieldType, Format, Schema, SchemaSource, SiteSummary,
} from "@pressroom/bridge";
import { Service } from "../../bindings/github.com/webxsid/pressroom/core/api";
import { AddAccountRequest as BoundAddAccount, StartSignInRequest as BoundStartSignIn } from "../../bindings/github.com/webxsid/pressroom/core/api";
import type { Account as BoundAccount, SiteSummary as BoundSite } from "../../bindings/github.com/webxsid/pressroom/core/api";
import type { Kind as BoundKind } from "../../bindings/github.com/webxsid/pressroom/core/hosts";
import type {
  Collection as BoundCollection, Field as BoundField, Schema as BoundSchema,
} from "../../bindings/github.com/webxsid/pressroom/core/schema";

// Copy to plain objects so ui/* never sees Wails-generated classes. Optional
// properties that are empty are left out, as the bridge types describe.
const toSite = (s: BoundSite): SiteSummary => ({
  id: s.id, name: s.name, host: s.host, repoUrl: s.repoUrl, branch: s.branch, lastSync: s.lastSync,
  ...(s.accountId ? { accountId: s.accountId } : {}),
});

const toAccount = (a: BoundAccount): Account => ({
  id: a.id,
  host: a.host,
  kind: a.kind as HostKind,
  ...(a.username ? { username: a.username } : {}),
  label: a.label,
  createdAt: String(a.createdAt),
  auth: (a.auth || "token") as AuthKind,
  ...(a.remoteId ? { remoteId: a.remoteId } : {}),
});

const toField = (f: BoundField): Field => ({
  name: f.name,
  ...(f.label ? { label: f.label } : {}),
  type: f.type as FieldType,
  ...(f.required ? { required: true } : {}),
  ...(f.options?.length ? { options: [...f.options] } : {}),
  ...(f.of ? { of: f.of as FieldType } : {}),
  ...(f.fields?.length ? { fields: f.fields.map(toField) } : {}),
});

const toCollection = (c: BoundCollection): Collection => ({
  name: c.name,
  ...(c.label ? { label: c.label } : {}),
  path: c.path,
  filename: c.filename,
  format: c.format as Format,
  fields: (c.fields ?? []).map(toField),
});

const toSchema = (s: BoundSchema): Schema => ({
  source: s.source as SchemaSource,
  ...(s.sourcePath ? { sourcePath: s.sourcePath } : {}),
  ...(s.generator ? { generator: s.generator } : {}),
  collections: (s.collections ?? []).map(toCollection),
  ...(s.warnings?.length ? { warnings: [...s.warnings] } : {}),
});

export const wailsBridge: Bridge = {
  version: () => Service.Version(),
  listSites: async () => (await Service.ListSites()).map(toSite),
  addSite: async (repoUrl, branch, accountId) => toSite(await Service.AddSite(repoUrl, branch, accountId ?? "")),
  listRepositories: async (accountId) => {
    const r = await Service.ListRepositories(accountId);
    return {
      repositories: (r.repositories ?? []).map((x) => ({
        fullName: x.fullName, cloneUrl: x.cloneUrl, htmlUrl: x.htmlUrl, defaultBranch: x.defaultBranch,
        private: x.private, archived: x.archived, canPush: x.canPush, added: x.added,
      })),
      installUrl: r.installUrl,
      truncated: r.truncated,
    };
  },
  remoteInfo: async (repoUrl, accountId) => {
    const r = await Service.RemoteInfo(repoUrl, accountId ?? "");
    return { defaultBranch: r.defaultBranch, branches: [...(r.branches ?? [])] };
  },
  sync: async (siteId) => {
    const r = await Service.Sync(siteId);
    return { site: toSite(r.site), mainRev: r.mainRev };
  },
  listAccounts: async () => (await Service.ListAccounts()).map(toAccount),
  addAccount: async (req) => toAccount(await Service.AddAccount(new BoundAddAccount({ ...req, kind: req.kind as BoundKind | undefined }))),
  removeAccount: (accountId) => Service.RemoveAccount(accountId),
  setAccountToken: (accountId, token) => Service.SetAccountToken(accountId, token),
  startSignIn: async (req) => {
    const r = await Service.StartSignIn(new BoundStartSignIn({ host: req.host, accountId: req.accountId ?? "" }));
    return { id: r.id, userCode: r.userCode, verificationUri: r.verificationUri, expiresAt: String(r.expiresAt) };
  },
  waitSignIn: async (signInId) => toAccount(await Service.WaitSignIn(signInId)),
  cancelSignIn: (signInId) => Service.CancelSignIn(signInId),
  getSchema: async (siteId) => toSchema(await Service.GetSchema(siteId)),
  proposeSchema: async (siteId) => toSchema(await Service.ProposeSchema(siteId)),
};
