import {
  CollectionsEdit as BoundCollectionsEdit,
  MediaConfigEdit as BoundMediaConfigEdit,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Collection as BoundCollection,
  Field as BoundField,
  ListView as BoundListView,
  Schema as BoundSchema,
} from "../../../bindings/github.com/omasiv/app/core/schema";
import type {
  Bridge,
  Collection,
  Field,
  FieldType,
  FileFormat,
  Format,
  ListView,
  Schema,
  SchemaSource,
} from "@omasiv/bridge";

// The site's schema: collections, fields, media settings and the pattern tester.

export const toField = (f: BoundField): Field => ({
  name: f.name,
  ...(f.label ? { label: f.label } : {}),
  type: f.type as FieldType,
  ...(f.required ? { required: true } : {}),
  ...(f.options?.length ? { options: [...f.options] } : {}),
  ...(f.of ? { of: f.of as FieldType } : {}),
  ...(f.fields?.length ? { fields: f.fields.map(toField) } : {}),
  ...(f.media ? { media: f.media } : {}),
  ...(f.min !== undefined && f.min !== null ? { min: f.min } : {}),
  ...(f.max !== undefined && f.max !== null ? { max: f.max } : {}),
  ...(f.pattern ? { pattern: f.pattern } : {}),
  ...(f.unique ? { unique: true } : {}),
  ...(f.message ? { message: f.message } : {}),
  ...(f.to ? { to: f.to } : {}),
  ...(f.file ? { file: f.file } : {}),
  ...(f.key ? { key: f.key } : {}),
});

// toView copies a bound view, leaving out what is not set.
const toView = (v: BoundListView): ListView => ({
  ...(v.fields?.length ? { fields: v.fields } : {}),
  ...(v.sort?.length ? { sort: v.sort } : {}),
  ...(v.search?.length ? { search: v.search } : {}),
  ...(v.default?.sort || v.default?.order
    ? {
        default: {
          ...(v.default.sort ? { sort: v.default.sort } : {}),
          ...(v.default.order ? { order: v.default.order as "asc" | "desc" } : {}),
        },
      }
    : {}),
});

const toCollection = (c: BoundCollection): Collection => ({
  name: c.name,
  ...(c.label ? { label: c.label } : {}),
  ...(c.icon ? { icon: c.icon } : {}),
  path: c.path,
  filename: c.filename,
  ...(c.url ? { url: c.url } : {}),
  ...(c.urlGuess ? { urlGuess: c.urlGuess } : {}),
  format: c.format as Format,
  fields: (c.fields ?? []).map(toField),
  ...(c.view ? { view: toView(c.view) } : {}),
});

const toSchema = (s: BoundSchema): Schema => ({
  source: s.source as SchemaSource,
  ...(s.sourcePath ? { sourcePath: s.sourcePath } : {}),
  ...(s.generator ? { generator: s.generator } : {}),
  collections: (s.collections ?? []).map(toCollection),
  files: (s.files ?? []).map((f) => ({
    name: f.name,
    path: f.path,
    format: f.format as FileFormat,
    fields: (f.fields ?? []).map(toField),
    ...(f.label ? { label: f.label } : {}),
    ...(f.section ? { section: f.section } : {}),
  })),
  ...(s.media?.length
    ? {
        media: s.media.map((m) => ({
          name: m.name,
          input: m.input,
          output: m.output,
          storage: m.storage === "s3" ? ("s3" as const) : ("repo" as const),
          ...(m.maxWidth ? { maxWidth: m.maxWidth } : {}),
          ...(m.inferred ? { inferred: true } : {}),
          ...(m.s3
            ? {
                s3: {
                  bucket: m.s3.bucket,
                  publicUrl: m.s3.publicUrl,
                  ...(m.s3.endpoint ? { endpoint: m.s3.endpoint } : {}),
                  ...(m.s3.prefix ? { prefix: m.s3.prefix } : {}),
                },
              }
            : {}),
        })),
      }
    : {}),
  ...(s.warnings?.length ? { warnings: [...s.warnings] } : {}),
});

export const schemaBridge = {
  getSchema: async (siteId) => toSchema(await Service.GetSchema(siteId)),
  proposeSchema: async (siteId) => toSchema(await Service.ProposeSchema(siteId)),
  saveMediaConfig: async (siteId, seen, media) =>
    toSchema(
      await Service.SaveMediaConfig(
        siteId,
        BoundMediaConfigEdit.createFrom(JSON.parse(JSON.stringify({ seen, media }))),
      ),
    ),
  saveCollections: async (siteId, seen, collections) =>
    // Keys the editor set to undefined are dropped first: the generated createFrom treats a present key as an array to read.
    toSchema(
      await Service.SaveCollections(
        siteId,
        BoundCollectionsEdit.createFrom(
          JSON.parse(
            JSON.stringify({
              seen,
              collections: collections.map((c) => ({ was: c.was ?? "", collection: c.collection })),
            }),
          ),
        ),
      ),
    ),
  testPattern: async (pattern, sample) => {
    const r = await Service.TestPattern(pattern, sample);
    return { valid: r.valid, matches: r.matches, ...(r.error ? { error: r.error } : {}) };
  },
} satisfies Partial<Bridge>;
