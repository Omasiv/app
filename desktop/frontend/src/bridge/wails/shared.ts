import {
  DraftRef as BoundDraftRefModel,
  EntryEdit as BoundEntryEdit,
  EntryRef as BoundEntryRef,
  type DraftRef as BoundDraftRef,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { AtprotoOutcome, AtprotoState, DraftRef, EntryEdit, EntryRef } from "@omasiv/bridge";

// Converters that more than one scope uses. A converter used by one scope lives in that scope's file.

export const toRef = (r: { collection: string; path: string }): EntryRef => ({
  collection: r.collection,
  path: r.path,
});

export const toDraftRef = (d: BoundDraftRef): DraftRef => ({
  name: d.name,
  rev: d.rev,
  entry: toRef(d.entry),
});

export const toBoundEdit = (edit: EntryEdit) =>
  new BoundEntryEdit({
    ref: new BoundEntryRef(edit.ref),
    base: edit.base,
    new: edit.new ?? false,
    slug: edit.slug ?? "",
    fields: { ...edit.fields },
    delete: [...(edit.delete ?? [])],
    body: edit.body ?? null,
  });

export const toBoundDraft = (d: DraftRef) =>
  new BoundDraftRefModel({ name: d.name, rev: d.rev, entry: new BoundEntryRef(d.entry) });

/** A collection's cross-post mode: asked for on each publish, posted on publish, or off. */
export const toPostMode = (m?: string) => (m === "explicit" || m === "auto" ? m : ("off" as const));

export const toOutcome = (o: { state: string; uri?: string; detail?: string }): AtprotoOutcome => ({
  state: o.state as AtprotoState,
  ...(o.uri ? { uri: o.uri } : {}),
  ...(o.detail ? { detail: o.detail } : {}),
});

export function toPostImage(i: { src: string; alt?: string; problem?: string }) {
  return {
    src: i.src,
    ...(i.alt ? { alt: i.alt } : {}),
    ...(i.problem ? { problem: i.problem } : {}),
  };
}
