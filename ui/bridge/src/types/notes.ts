/** Searchable metadata for one portable Library note. */
export interface NoteSummary {
  id: string;
  title: string;
  revision: string;
  tags: string[];
  created: string;
  updated: string;
}

/** A note and its Markdown body. */
export interface LibraryNote extends NoteSummary {
  body: string;
}

/** Invalid note files remain visible as diagnostics while healthy notes load. */
export interface NoteDiagnostic {
  path: string;
  message: string;
}

export interface NoteList {
  notes: NoteSummary[];
  diagnostics: NoteDiagnostic[];
}

export interface NoteCreate {
  title?: string;
  body?: string;
  tags?: string[];
}

/** Omitted fields stay unchanged. */
export interface NoteEdit {
  title?: string;
  body?: string;
  tags?: string[];
}

export interface ScratchpadExtract {
  expectedRevision: string;
  body: string;
  selectedText: string;
  title: string;
  operationID: string;
  start: number;
  end: number;
}

export interface ScratchpadExtraction {
  note: LibraryNote;
  scratchpad: LibraryNote;
}

export interface ScratchpadExtractionAttempt {
  extraction: ScratchpadExtraction;
  scratchpad: LibraryNote;
  rejected: boolean;
  error: string;
}
