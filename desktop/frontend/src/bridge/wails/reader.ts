import {
  Highlight as BoundHighlight,
  QuoteInput as BoundQuoteInput,
  ReaderFilters as BoundReaderFilters,
  SaveItemInput as BoundSaveItemInput,
  SavedItemEdit as BoundSavedItemEdit,
  Service,
  type SavedItem as BoundSavedItem,
  type SavedItemSummary as BoundSavedSummary,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, CopyState, SavedItem, SavedItemSummary } from "@omasiv/bridge";

// The reader's saved items and its filters. Feeds live in feed.ts; cleanup in cleanup.ts.

const toSavedSummary = (x: BoundSavedSummary): SavedItemSummary => ({
  id: x.id,
  url: x.url,
  title: x.title,
  site: x.site,
  discussion: x.discussion,
  note: x.note,
  saved: String(x.saved),
  copy: x.copy as CopyState,
  highlights: x.highlights,
});
const toSaved = (x: BoundSavedItem): SavedItem => ({
  ...toSavedSummary(x),
  copyError: x.copyError,
  copyText: x.copyText,
  highlightList: (x.highlightList ?? []).map((h) => ({
    text: h.text,
    added: String(h.added),
    ...(h.note ? { note: h.note } : {}),
  })),
});

export const readerBridge = {
  getReaderFilters: async () => {
    const f = await Service.GetReaderFilters();
    return { words: f.words ?? [], domains: f.domains ?? [], minHNPoints: f.minHNPoints ?? 0 };
  },
  saveReaderFilters: (f) => Service.SaveReaderFilters(new BoundReaderFilters({ ...f })),
  saveItem: async (input) =>
    toSaved(
      await Service.SaveItem(
        new BoundSaveItemInput({
          url: input.url,
          note: input.note ?? "",
          highlights: input.highlights ?? [],
          quotes: (input.quotes ?? []).map(
            (q) => new BoundQuoteInput({ text: q.text, note: q.note ?? "" }),
          ),
        }),
      ),
    ),
  listSaved: async () => (await Service.ListSaved()).map(toSavedSummary),
  getSaved: async (id) => toSaved(await Service.GetSaved(id)),
  updateSaved: async (id, e) =>
    toSaved(
      await Service.UpdateSaved(
        id,
        new BoundSavedItemEdit({
          note: e.note ?? null,
          copyText: e.copyText ?? null,
          highlights: e.highlights
            ? e.highlights.map(
                (h) => new BoundHighlight({ text: h.text, added: h.added, note: h.note ?? "" }),
              )
            : null,
        }),
      ),
    ),
  refetchCopy: async (id) => toSaved(await Service.RefetchCopy(id)),
  deleteSaved: (id) => Service.DeleteSaved(id),
} satisfies Partial<Bridge>;
