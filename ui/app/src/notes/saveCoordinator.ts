import type { LibraryNote } from "@pressroom/bridge";

export interface DocumentSnapshot {
  body: string;
  revision: string;
  dirty: boolean;
  error: string;
}

export interface DocumentSaver {
  edit(body: string): void;
  flush(): Promise<void>;
  snapshot(): DocumentSnapshot;
  /** Pause timers and drain the current buffer before an atomic extraction. */
  pause(): Promise<string>;
  unpause(): void;
  /** Adopt the extraction response while retaining any text typed after the request began. */
  resume(note: LibraryNote, baseBody?: string): void;
  dispose(): void;
}

/** Serializes autosaves while keeping edits made during a request in the local buffer. */
export function createDocumentSaver(
  save: (revision: string, body: string) => Promise<LibraryNote>,
  initial: LibraryNote,
  onChange: (snapshot: DocumentSnapshot) => void = () => {},
  delay = 750,
): DocumentSaver {
  let body = initial.body;
  let revision = initial.revision;
  let savedBody = initial.body;
  let error = "";
  let timer: ReturnType<typeof setTimeout> | undefined;
  let inFlight: Promise<void> | undefined;
  let paused = false;
  let disposed = false;
  let generation = 0;

  const snapshot = (): DocumentSnapshot => ({
    body,
    revision,
    dirty: body !== savedBody,
    error,
  });
  const publish = () => onChange(snapshot());
  const clearTimer = () => {
    if (timer) clearTimeout(timer);
    timer = undefined;
  };
  const write = async (force = false) => {
    clearTimer();
    if (disposed || (paused && !force) || body === savedBody) return;
    if (inFlight) {
      await inFlight;
      if (!error && body !== savedBody && (!paused || force) && !disposed) return write(force);
      return;
    }
    const requestedBody = body;
    const requestedRevision = revision;
    const requestGeneration = generation;
    error = "";
    publish();
    const request = save(requestedRevision, requestedBody).then(
      (saved) => {
        revision = saved.revision;
        savedBody = requestedBody;
        if (requestGeneration !== generation) return;
        error = "";
      },
      (reason: unknown) => {
        if (requestGeneration === generation)
          error = reason instanceof Error ? reason.message : String(reason);
      },
    );
    inFlight = request;
    await request;
    inFlight = undefined;
    publish();
    // Only continue if the prior request succeeded. A failed revision must be retried explicitly.
    if (!error && body !== savedBody && (!paused || force) && !disposed) await write(force);
  };
  const schedule = () => {
    clearTimer();
    if (!disposed && !paused && !error && body !== savedBody)
      timer = setTimeout(() => void write(), delay);
  };

  return {
    edit(next) {
      body = next;
      generation++;
      error = "";
      schedule();
      publish();
    },
    async flush() {
      clearTimer();
      while (inFlight) await inFlight;
      if (body !== savedBody && !error) await write(paused);
      else if (body !== savedBody && error) {
        // Explicit flush is the retry action, including after a failed automatic save.
        error = "";
        publish();
        await write(paused);
      }
    },
    snapshot,
    async pause() {
      paused = true;
      clearTimer();
      await this.flush();
      return body;
    },
    unpause() {
      paused = false;
      if (body !== savedBody) schedule();
      publish();
    },
    resume(note, baseBody) {
      // Extraction appends to the flushed body. Reapply any edits typed while the request was in
      // flight over that response so both the extracted link and the later typing survive.
      const currentBody = body;
      const wasDirty =
        baseBody !== undefined ? currentBody !== baseBody : currentBody !== savedBody;
      revision = note.revision;
      savedBody = note.body;
      if (baseBody !== undefined && wasDirty) {
        let prefix = 0;
        while (
          prefix < baseBody.length &&
          prefix < currentBody.length &&
          baseBody[prefix] === currentBody[prefix]
        )
          prefix++;
        let suffix = 0;
        while (
          suffix < baseBody.length - prefix &&
          suffix < currentBody.length - prefix &&
          baseBody[baseBody.length - 1 - suffix] === currentBody[currentBody.length - 1 - suffix]
        )
          suffix++;
        const replaceThrough = baseBody.length - suffix;
        body =
          note.body.slice(0, prefix) +
          currentBody.slice(prefix, currentBody.length - suffix) +
          note.body.slice(replaceThrough);
      } else if (!wasDirty) body = note.body;
      error = "";
      paused = false;
      if (body !== savedBody) schedule();
      publish();
    },
    dispose() {
      disposed = true;
      clearTimer();
    },
  };
}
