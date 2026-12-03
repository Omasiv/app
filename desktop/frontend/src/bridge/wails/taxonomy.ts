import {
  Service,
  TermEdit as BoundTermEdit,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge } from "@omasiv/bridge";
import { toDraftRef } from "./shared";

// Taxonomy: terms and the values fields can take (relations, data references).

export const taxonomyBridge = {
  listTerms: async (siteId, collection, field) => {
    const result = await Service.ListTerms(siteId, collection, field);
    return {
      ...result,
      unreadable: result.unreadable ?? [],
      terms: (result.terms ?? []).map((term) => ({
        ...term,
        entries: term.entries ?? [],
        blocked: term.blocked ?? [],
      })),
    };
  },
  renameTerm: async (siteId, edit) =>
    toDraftRef(await Service.RenameTerm(siteId, new BoundTermEdit(edit))),
  mergeTerms: async (siteId, edit) =>
    toDraftRef(await Service.MergeTerms(siteId, new BoundTermEdit(edit))),
  suggestValues: async (siteId, collection) =>
    (await Service.SuggestValues(siteId, collection)).map((v) => ({
      field: v.field,
      values: [...(v.values ?? [])],
    })),
  relationOptions: async (siteId, collection) =>
    ((await Service.RelationOptions(siteId, collection)) ?? []).map((o) => ({
      value: o.value,
      label: o.label,
    })),
  dataRefOptions: async (siteId, file, key) =>
    ((await Service.DataRefOptions(siteId, file, key ?? "")) ?? []).map((o) => ({
      value: o.value,
      label: o.label,
    })),
} satisfies Partial<Bridge>;
