import {
  EntryRef as BoundEntryRef,
  FileEdit as BoundFileEdit,
  MoveEntry as BoundMoveEntry,
  Service,
  type DraftSummary as BoundDraftSummary,
  type Entry as BoundEntry,
  type EntrySummary as BoundEntrySummary,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Bridge,
  CrossOutcome,
  DraftIssue,
  DraftSummary,
  Entry,
  EntrySummary,
  FieldIssue,
  FileChange,
  FileFormat,
  Format,
} from "@omasiv/bridge";
import { toBoundDraft, toBoundEdit, toDraftRef, toOutcome, toRef } from "./shared";

// Entries, files and drafts: reading and editing content, saving drafts and publishing.

const toEntrySummary = (e: BoundEntrySummary): EntrySummary => ({
  ref: toRef(e.ref),
  slug: e.slug,
  title: e.title,
  date: e.date,
  hasDraft: e.hasDraft,
  draftOnly: e.draftOnly,
  ...(e.pending ? { pending: e.pending as "delete" | "move" } : {}),
  fields: { ...(e.fields ?? {}) },
  words: e.words,
  ...(e.editedAt ? { editedAt: e.editedAt } : {}),
});

const toEntry = (e: BoundEntry): Entry => ({
  ref: toRef(e.ref),
  slug: e.slug,
  fields: { ...(e.fields ?? {}) },
  keys: [...(e.keys ?? [])],
  body: e.body,
  format: e.format as Format,
  source: e.source === "draft" || e.source === "history" ? e.source : "main",
  base: e.base,
  readOnly: e.readOnly,
  ...(e.readOnlyReason ? { readOnlyReason: e.readOnlyReason } : {}),
  ...(e.pending ? { pending: e.pending as "delete" | "move" } : {}),
  ...(e.movedTo ? { movedTo: toRef(e.movedTo) } : {}),
  ...(e.warnings?.length ? { warnings: [...e.warnings] } : {}),
});

const toDraftSummary = (d: BoundDraftSummary): DraftSummary => ({
  draft: toDraftRef(d.draft),
  title: d.title,
  collection: d.collection,
  updatedAt: String(d.updatedAt),
  new: d.new,
  action: (d.action || "edit") as DraftSummary["action"],
  ...(d.file ? { file: d.file } : {}),
  ...(d.pending ? { pending: true } : {}),
  ...(d.blocked ? { blocked: d.blocked } : {}),
});

const toCrossOutcome = (o: {
  dest: string;
  state: string;
  url?: string;
  detail?: string;
}): CrossOutcome => ({
  dest: o.dest,
  state: o.state === "posted" || o.state === "signedout" ? o.state : "failed",
  ...(o.url ? { url: o.url } : {}),
  ...(o.detail ? { detail: o.detail } : {}),
});

export const contentBridge = {
  listEntries: async (siteId, collection) => {
    const r = await Service.ListEntries(siteId, collection);
    return { entries: (r.entries ?? []).map(toEntrySummary), truncated: r.truncated, rev: r.rev };
  },
  getEntry: async (siteId, ref) => toEntry(await Service.GetEntry(siteId, new BoundEntryRef(ref))),
  deleteEntry: async (siteId, ref, base) =>
    toDraftRef(await Service.DeleteEntry(siteId, new BoundEntryRef(ref), base)),
  renameEntry: async (siteId, ref, base, to) =>
    toDraftRef(
      await Service.RenameEntry(
        siteId,
        new BoundEntryRef(ref),
        base,
        BoundMoveEntry.createFrom({ collection: to.collection ?? "", slug: to.slug }),
      ),
    ),
  duplicateEntry: async (siteId, ref, slug) =>
    toDraftRef(await Service.DuplicateEntry(siteId, new BoundEntryRef(ref), slug)),
  entryHistory: async (siteId, ref) => {
    const h = await Service.EntryHistory(siteId, new BoundEntryRef(ref));
    return {
      more: h.more,
      commits: (h.commits ?? []).map((c) => ({
        rev: c.rev,
        message: c.message,
        author: c.author,
        when: String(c.when),
        ...(c.login ? { login: c.login } : {}),
        ...(c.avatarUrl ? { avatarUrl: c.avatarUrl } : {}),
        ...(c.url ? { url: c.url } : {}),
      })),
    };
  },
  getEntryAt: async (siteId, ref, rev) =>
    toEntry(await Service.GetEntryAt(siteId, new BoundEntryRef(ref), rev)),
  restoreEntry: async (siteId, ref, rev, base) => {
    const r = await Service.RestoreEntry(siteId, new BoundEntryRef(ref), rev, base);
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  getDraftChanges: async (siteId, draft) => {
    const c = await Service.GetDraftChanges(siteId, toBoundDraft(draft));
    return {
      behind: c.behind,
      message: c.message,
      files: (c.files ?? []).map((f) => ({
        path: f.path,
        kind: f.kind as FileChange["kind"],
        size: f.size,
        lfs: f.lfs,
      })),
    };
  },
  saveDraft: async (siteId, edit) => {
    const r = await Service.SaveDraft(siteId, toBoundEdit(edit));
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  listDrafts: async (siteId) => (await Service.ListDrafts(siteId)).map(toDraftSummary),
  publish: async (siteId, draft, opts) => {
    const r = await Service.Publish(siteId, toBoundDraft(draft), {
      ...(opts?.atproto === undefined ? {} : { atproto: opts.atproto }),
      ...(opts?.message ? { message: opts.message } : {}),
      ...(opts?.crosspostText ? { crosspostText: opts.crosspostText } : {}),
      ...(opts?.crosspostAsk ? { crosspostAsk: opts.crosspostAsk } : {}),
    });
    return {
      mainRev: r.mainRev,
      entry: toRef(r.entry),
      ...(r.atproto ? { atproto: toOutcome(r.atproto) } : {}),
      ...(r.crosspost?.length ? { crosspost: r.crosspost.map(toCrossOutcome) } : {}),
      ...(r.queued ? { queued: true } : {}),
      ...(r.pushedHeld ? { pushedHeld: r.pushedHeld } : {}),
    };
  },
  getPublished: async (siteId, ref) =>
    toEntry(await Service.GetPublished(siteId, new BoundEntryRef(ref))),
  saveDirect: async (siteId, edit) => {
    const r = await Service.SaveDirect(siteId, toBoundEdit(edit));
    return {
      mainRev: r.mainRev,
      changed: r.changed,
      ...(r.atproto ? { atproto: toOutcome(r.atproto) } : {}),
    };
  },
  discardDraft: (siteId, draft) => Service.DiscardDraft(siteId, toBoundDraft(draft)),
  restartDraft: async (siteId, draft, seenMain) =>
    toDraftRef(await Service.RestartDraft(siteId, toBoundDraft(draft), seenMain)),
  resolveDraft: (siteId, name, keep) => Service.ResolveDraft(siteId, name, keep),
  getFile: async (siteId, name) => {
    const f = await Service.GetFile(siteId, name);
    return {
      name: f.name,
      path: f.path,
      fields: { ...(f.fields ?? {}) },
      keys: [...(f.keys ?? [])],
      body: f.body,
      format: f.format as FileFormat,
      source: f.source === "draft" ? "draft" : "main",
      base: f.base,
      mainRev: f.mainRev,
      exists: f.exists,
      readOnly: f.readOnly,
      ...(f.why ? { why: f.why } : {}),
      ...(f.draft ? { draft: f.draft } : {}),
      ...(f.notes?.length ? { notes: [...f.notes] } : {}),
    };
  },
  saveFile: async (siteId, e) => {
    const r = await Service.SaveFile(
      siteId,
      BoundFileEdit.createFrom({
        name: e.name,
        base: e.base,
        fields: { ...e.fields },
        delete: [...(e.delete ?? [])],
        body: e.body ?? null,
      }),
    );
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  validateEntry: async (siteId, edit) =>
    ((await Service.ValidateEntry(siteId, toBoundEdit(edit))) ?? []).map((i) => ({
      field: i.field,
      rule: i.rule as FieldIssue["rule"],
      message: i.message,
    })),
  checkDraft: async (siteId, draft) => {
    const r = await Service.CheckDraft(siteId, toBoundDraft(draft));
    return {
      entries: r.entries,
      issues: (r.issues ?? []).map((i) => ({
        check: i.check as DraftIssue["check"],
        ref: toRef(i.ref),
        title: i.title,
        detail: i.detail,
        ...(i.line ? { line: i.line } : {}),
        ...(i.url ? { url: i.url } : {}),
      })),
    };
  },
} satisfies Partial<Bridge>;
