import { Button, Dialog, DrawerPills, Notice, TextField, WritingFooter } from "@omasiv/components";
import { errorText, type Bridge, type ScratchpadExtract } from "@omasiv/bridge";
import { ENTRY_PLACEHOLDER, MarkdownEditor, Preview } from "@omasiv/editor";
import { useCallback, useEffect, useRef, useState } from "react";
import { useDirtyGuard } from "../shell/dirty";
import { noteReferences, resolveNoteLink } from "./noteSource";
import { createDocumentSaver, type DocumentSaver, type DocumentSnapshot } from "./saveCoordinator";
import { libraryChanged } from "../library/changed";
import { appendScratchpadMarkdown, useScratchpadCapture } from "./scratchpadCapture";

export function Scratchpad({
  bridge,
  onOpen,
  onOpenSaved,
}: {
  bridge: Bridge;
  onOpen(id: string): void;
  onOpenSaved?(id: string): void;
}) {
  const [snapshot, setSnapshot] = useState<DocumentSnapshot>({
    body: "",
    revision: "",
    dirty: false,
    error: "",
  });
  const [loaded, setLoaded] = useState(false);
  // A capture saved in the capture window changed the Scratchpad while this view had unsaved edits.
  const [stale, setStale] = useState(false);
  // The editor takes its text once, so a refreshed body remounts it.
  const [editorKey, setEditorKey] = useState(0);
  const [error, setError] = useState("");
  const [linkError, setLinkError] = useState("");
  const [selection, setSelection] = useState({ from: 0, to: 0, text: "" });
  const [title, setTitle] = useState("");
  const [open, setOpen] = useState(false);
  const [preview, setPreview] = useState(false);
  const [loadAttempt, setLoadAttempt] = useState(0);
  const saverRef = useRef<DocumentSaver | null>(null);
  const retryRef = useRef<ScratchpadExtract | null>(null);
  const operationRef = useRef(Promise.resolve());
  const { registerAppender } = useScratchpadCapture();
  const serialize = useCallback(<T,>(operation: () => Promise<T>): Promise<T> => {
    const previous = operationRef.current;
    let release!: () => void;
    operationRef.current = new Promise<void>((resolve) => (release = resolve));
    return previous.then(operation).finally(release);
  }, []);
  useEffect(() => {
    let live = true;
    bridge
      .getScratchpad()
      .then((n) => {
        if (!live) return;
        const body = n.body && !n.body.endsWith("\n") ? `${n.body}\n` : n.body;
        saverRef.current = createDocumentSaver(
          (revision, body) => bridge.saveScratchpad(revision, body),
          n,
          setSnapshot,
        );
        if (body !== n.body) saverRef.current.edit(body);
        setSnapshot(saverRef.current.snapshot());
        setLoaded(true);
      })
      .catch((e) => live && setError(errorText(e)));
    return () => {
      live = false;
      saverRef.current?.dispose();
      saverRef.current = null;
    };
  }, [bridge, loadAttempt]);
  const flush = useCallback(async () => {
    try {
      await saverRef.current?.flush();
      const state = saverRef.current?.snapshot();
      return !state?.dirty && !state?.error;
    } catch (e) {
      setError(errorText(e));
      return false;
    }
  }, []);
  const appendCapture = useCallback(
    (body: string) =>
      serialize(async () => {
        if (retryRef.current)
          throw new Error("Retry or cancel the pending extraction before adding capture text.");
        const saver = saverRef.current;
        if (!saver) throw new Error("Scratchpad is still loading.");
        await saver.flush();
        const before = saver.snapshot();
        if (before.dirty || before.error)
          throw new Error(before.error || "Save the Scratchpad first.");
        saver.edit(appendScratchpadMarkdown(before.body, body));
        await saver.flush();
        const after = saver.snapshot();
        if (after.dirty || after.error)
          throw new Error(after.error || "Scratchpad save did not finish.");
        libraryChanged();
      }),
    [serialize],
  );
  useEffect(() => registerAppender(appendCapture), [appendCapture, registerAppender]);
  // A capture saved in the capture window (ADR 0076) shows here. Unsaved edits are never replaced:
  // the person is told instead.
  useEffect(() => {
    if (!bridge.capture) return;
    return bridge.capture.onScratchpadChanged(() => {
      void serialize(async () => {
        const saver = saverRef.current;
        if (!saver) return;
        if (saver.snapshot().dirty) {
          setStale(true);
          return;
        }
        const next = await bridge.getScratchpad();
        if (saverRef.current !== saver) return;
        saver.dispose();
        saverRef.current = createDocumentSaver(
          (revision, body) => bridge.saveScratchpad(revision, body),
          next,
          setSnapshot,
        );
        setSnapshot(saverRef.current.snapshot());
        setStale(false);
        setEditorKey((key) => key + 1);
      }).catch((e) => setError(errorText(e)));
    });
  }, [bridge, serialize]);
  useDirtyGuard("library-scratchpad", {
    dirty: snapshot.dirty,
    label: "Scratchpad",
    save: flush,
  });
  const target = (path: string) => {
    const resolved = resolveNoteLink(path, "scratchpad");
    if (resolved?.kind === "note") {
      setLinkError("");
      onOpen(resolved.id);
    } else if (resolved?.kind === "saved") {
      setLinkError("");
      onOpenSaved?.(resolved.id);
    } else setLinkError(`Can't open this Library link: ${path}`);
  };
  const beginExtract = () => {
    if (!retryRef.current && (!selection.text || selection.to <= selection.from)) return;
    if (!retryRef.current)
      setTitle(
        selection.text
          .split("\n")[0]
          .replace(/^#+\s*/, "")
          .slice(0, 100),
      );
    setOpen(true);
  };
  const extract = async () =>
    serialize(async () => {
      const saver = saverRef.current;
      if (!saver) return;
      setError("");
      let baseBody = "";
      let extractionStarted = false;
      try {
        let input = retryRef.current;
        if (!input) {
          baseBody = await saver.pause();
          const state = saver.snapshot();
          if (state.dirty || state.error)
            throw new Error(state.error || "Save the scratchpad before extracting.");
          input = {
            expectedRevision: state.revision,
            body: baseBody,
            selectedText: selection.text,
            title: title.trim() || "Extracted note",
            operationID:
              globalThis.crypto?.randomUUID?.().replace(/-/g, "") ??
              `${Date.now()}${Math.random()}`,
            start: selection.from,
            end: selection.to,
          };
          retryRef.current = input;
        } else {
          // A failed response may hide a committed extraction. Resolve that operation first;
          // flushing the old revision here would fail before the server can replay it.
          baseBody = input.body;
        }
        extractionStarted = true;
        const attempt = await bridge.tryExtractScratchpad(input);
        if (attempt.rejected) {
          retryRef.current = null;
          saver.resume(attempt.scratchpad, baseBody);
          setError(attempt.error);
          return;
        }
        const response = attempt.extraction;
        saver.resume(response.scratchpad, baseBody);
        await saver.flush();
        const saved = saver.snapshot();
        if (saved.dirty || saved.error)
          throw new Error(saved.error || "Save the scratchpad before opening the extracted note.");
        retryRef.current = null;
        setOpen(false);
        libraryChanged();
        onOpen(response.note.id);
      } catch (e) {
        if (!extractionStarted) saver.unpause();
        setError(errorText(e));
      }
    });
  if (!loaded)
    return error ? (
      <Notice kind="error">
        {error} <Button onPress={() => setLoadAttempt((attempt) => attempt + 1)}>Retry</Button>
      </Notice>
    ) : (
      <p className="pr-status">Loading scratchpad…</p>
    );
  return (
    <section className="pr-notes pr-scratchpad" aria-label="Scratchpad">
      {(error || snapshot.error) && (
        <Notice kind="error">
          {error || snapshot.error}
          <Button onPress={() => void flush()}>Retry save</Button>
        </Notice>
      )}
      {linkError && <Notice kind="error">{linkError}</Notice>}
      {stale && (
        <Notice kind="warn">
          A capture was added in the capture window. Your unsaved edits are kept; reopen the
          Scratchpad after saving to see it.
        </Notice>
      )}
      <section className="pr-note-writing" aria-label="Scratchpad editor">
        <p className="pr-scratchpad-purpose">
          A quiet place for rough notes and fragments. Extract anything you want to keep as a note.
        </p>
        <div
          className="pr-note-body"
          onBlur={(e) => {
            if (!e.currentTarget.contains(e.relatedTarget)) void flush();
          }}
        >
          {preview ? (
            <Preview
              source={snapshot.body}
              writingSurface
              onLink={(url) => void bridge.openUrl(url).catch(() => {})}
              onRelativeLink={target}
            />
          ) : (
            <MarkdownEditor
              placeholder={ENTRY_PLACEHOLDER}
              key={`scratchpad-${editorKey}`}
              value={snapshot.body}
              readOnly={false}
              writingSurface
              focusEnd={loadAttempt + 1}
              onChange={(body) => saverRef.current?.edit(body)}
              onSelection={setSelection}
              references={noteReferences(bridge, "scratchpad")}
            />
          )}
        </div>
        <WritingFooter
          status={snapshot.dirty ? "Unsaved changes" : "Saved"}
          leading={
            <Button
              size="small"
              variant="primary"
              disabled={!selection.text && !retryRef.current}
              onPress={beginExtract}
            >
              Extract selection
            </Button>
          }
        >
          <DrawerPills
            pills={[
              {
                icon: "preview",
                label: preview ? "Edit" : "Preview",
                title: preview ? "Edit scratchpad" : "Preview scratchpad",
                open: preview,
                onToggle: () => setPreview((open) => !open),
              },
            ]}
          />
        </WritingFooter>
      </section>
      <Dialog
        open={open}
        onOpenChange={(next) => {
          if (!next) setOpen(false);
        }}
        title="Extract a note"
        description="The selected text will be copied into a new Library note, with a link added to the scratchpad."
        actions={
          <>
            <Button onPress={() => setOpen(false)}>Cancel</Button>
            <Button variant="primary" onPress={() => void extract()}>
              Extract
            </Button>
          </>
        }
      >
        <TextField label="Note title" value={title} onChange={setTitle} />
        <blockquote>{selection.text}</blockquote>
      </Dialog>
    </section>
  );
}
