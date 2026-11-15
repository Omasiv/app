import type {
  Bridge, Collection, Field, FieldType, Format, Schema, SchemaSource, SiteSummary,
} from "@pressroom/bridge";
import { Service } from "../../bindings/github.com/webxsid/pressroom/core/api";
import type { SiteSummary as BoundSite } from "../../bindings/github.com/webxsid/pressroom/core/api";
import type {
  Collection as BoundCollection, Field as BoundField, Schema as BoundSchema,
} from "../../bindings/github.com/webxsid/pressroom/core/schema";

// Copy to plain objects so ui/* never sees Wails-generated classes. Optional
// properties that are empty are left out, as the bridge types describe.
const toSite = (s: BoundSite): SiteSummary => ({
  id: s.id, name: s.name, host: s.host, repoUrl: s.repoUrl, branch: s.branch, lastSync: s.lastSync,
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
  addSite: async (repoUrl, branch) => toSite(await Service.AddSite(repoUrl, branch)),
  sync: async (siteId) => {
    const r = await Service.Sync(siteId);
    return { site: toSite(r.site), mainRev: r.mainRev };
  },
  getSchema: async (siteId) => toSchema(await Service.GetSchema(siteId)),
  proposeSchema: async (siteId) => toSchema(await Service.ProposeSchema(siteId)),
};
