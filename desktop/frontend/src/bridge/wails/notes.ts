import {
  NoteCreate as BoundNoteCreate,
  NoteEdit as BoundNoteEdit,
  ScratchpadExtract as BoundScratchpadExtract,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, ScratchpadExtractionAttempt } from "@omasiv/bridge";

// Notes and the scratchpad, both kept in the Library repo.

const toNoteSummary = (x: {
  id: string;
  title: string;
  revision: string;
  tags: string[];
  created: string;
  updated: string;
}) => ({
  id: x.id,
  title: x.title,
  revision: x.revision,
  tags: x.tags ?? [],
  created: String(x.created),
  updated: String(x.updated),
});
const toLibraryNote = (x: {
  id: string;
  title: string;
  revision: string;
  tags: string[];
  created: string;
  updated: string;
  body: string;
}) => ({ ...toNoteSummary(x), body: x.body });

export const notesBridge = {
  listNotes: async () => {
    const x = await Service.ListNotes();
    return { notes: (x.notes ?? []).map(toNoteSummary), diagnostics: x.diagnostics ?? [] };
  },
  getNote: async (id) => toLibraryNote(await Service.GetNote(id)),
  createNote: async (input) =>
    toLibraryNote(
      await Service.CreateNote(
        new BoundNoteCreate({
          title: input.title ?? "",
          body: input.body ?? "",
          tags: input.tags ?? [],
        }),
      ),
    ),
  updateNote: async (id, expectedRevision, edit) =>
    toLibraryNote(
      await Service.UpdateNote(
        id,
        expectedRevision,
        new BoundNoteEdit({
          title: edit.title ?? null,
          body: edit.body ?? null,
          tags: edit.tags ?? null,
        }),
      ),
    ),
  deleteNote: (id, expectedRevision) => Service.DeleteNote(id, expectedRevision),
  getScratchpad: async () => toLibraryNote(await Service.GetScratchpad()),
  saveScratchpad: async (expectedRevision, body) =>
    toLibraryNote(await Service.SaveScratchpad(expectedRevision, body)),
  extractScratchpad: async (input) => {
    const x = await Service.ExtractScratchpad(new BoundScratchpadExtract({ ...input }));
    return { note: toLibraryNote(x.note), scratchpad: toLibraryNote(x.scratchpad) };
  },
  tryExtractScratchpad: async (input): Promise<ScratchpadExtractionAttempt> => {
    const attempt = await Service.TryExtractScratchpad(new BoundScratchpadExtract({ ...input }));
    return {
      extraction: {
        note: toLibraryNote(attempt.extraction.note),
        scratchpad: toLibraryNote(attempt.extraction.scratchpad),
      },
      scratchpad: toLibraryNote(attempt.scratchpad),
      rejected: attempt.rejected,
      error: attempt.error,
    };
  },
} satisfies Partial<Bridge>;
