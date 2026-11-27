import { Button, Dialog, Notice } from "@pressroom/components";
import { errorText, type Bridge, type LibraryNote } from "@pressroom/bridge";
import { MarkdownEditor, Preview } from "@pressroom/editor";
import { useCallback, useEffect, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { useDirtyGuard } from "../shell/dirty";
import { noteReferences, resolveNoteLink } from "./noteSource";
import { createDocumentSaver, type DocumentSaver, type DocumentSnapshot } from "./saveCoordinator";

export function NoteEditor({
  bridge,
  noteId,
  onOpen,
  onOpenSaved,
  onDeleted,
}: {
  bridge: Bridge;
  noteId: string;
  onOpen(id: string): void;
  onOpenSaved?(id: string): void;
  onDeleted(): void;
}) {
  const [note, setNote] = useState<LibraryNote | null>(null);
  const [snapshot, setSnapshot] = useState<DocumentSnapshot>({
    body: "",
    revision: "",
    dirty: false,
    error: "",
  });
  const [title, setTitle] = useState("");
  const [tags, setTags] = useState("");
  const [metaDirty, setMetaDirty] = useState(false);
  const [metaError, setMetaError] = useState("");
  const [linkError, setLinkError] = useState("");
  const [dialog, setDialog] = useState(false);
  const [preview, setPreview] = useState(false);
  const saverRef = useRef<DocumentSaver | null>(null);
  const [loadError, setLoadError] = useState("");
  useEffect(() => {
    let live = true;
    bridge
      .getNote(noteId)
      .then((n) => {
        if (!live) return;
        const saver = createDocumentSaver(
          (revision, body) => bridge.updateNote(noteId, revision, { body }),
          n,
          setSnapshot,
        );
        saverRef.current = saver;
        setNote(n);
        setTitle(n.title);
        setTags(n.tags.join(", "));
        setSnapshot(saver.snapshot());
      })
      .catch((e) => {
        if (live) setLoadError(errorText(e));
      });
    return () => {
      live = false;
      saverRef.current?.dispose();
      saverRef.current = null;
    };
  }, [bridge, noteId]);

  const saveMeta = useCallback(async () => {
    if (!metaDirty || !note || !saverRef.current) return true;
    try {
      await saverRef.current.flush();
      const latest = saverRef.current.snapshot();
      if (latest.dirty || latest.error) return false;
      const updated = await bridge.updateNote(noteId, latest.revision, {
        title: title.trim() || "Untitled note",
        tags: tags
          .split(",")
          .map((t) => t.trim())
          .filter(Boolean),
      });
      saverRef.current.resume(updated);
      setNote(updated);
      setMetaDirty(false);
      setMetaError("");
      return true;
    } catch (e) {
      setMetaError(errorText(e));
      return false;
    }
  }, [bridge, metaDirty, note, noteId, tags, title]);
  const flush = useCallback(async () => {
    try {
      await saverRef.current?.flush();
    } catch (e) {
      setMetaError(errorText(e));
      return false;
    }
    if (saverRef.current?.snapshot().dirty || saverRef.current?.snapshot().error) return false;
    return await saveMeta();
  }, [saveMeta]);
  useDirtyGuard(`library-note:${noteId}`, {
    dirty: snapshot.dirty || metaDirty,
    label: `“${title || "Untitled note"}”`,
    save: flush,
  });
  const follow = (path: string) => {
    const target = resolveNoteLink(path, note ?? ({ id: noteId } as LibraryNote));
    if (target?.kind === "note") {
      setLinkError("");
      onOpen(target.id);
    } else if (target?.kind === "saved") {
      setLinkError("");
      onOpenSaved?.(target.id);
    } else setLinkError(`Can't open this Library link: ${path}`);
  };
  const remove = async () => {
    if (!note) return;
    try {
      await bridge.deleteNote(note.id, saverRef.current?.snapshot().revision ?? note.revision);
      onDeleted();
    } catch (e) {
      setMetaError(errorText(e));
    }
  };
  if (loadError) return <Notice kind="error">{loadError}</Notice>;
  if (!note || !saverRef.current) return <p className="pr-status">Loading note…</p>;
  return (
    <section className="pr-notes pr-note-editor" aria-label="Note editor">
      <PageHeader
        title="Note"
        actions={
          <>
            <Button onPress={() => setPreview((p) => !p)}>{preview ? "Edit" : "Preview"}</Button>
            <Button variant="danger" onPress={() => setDialog(true)}>
              Delete note
            </Button>
          </>
        }
      />
      {(snapshot.error || metaError) && (
        <Notice kind="error">
          {snapshot.error || metaError} <Button onPress={() => void flush()}>Retry save</Button>
        </Notice>
      )}
      {linkError && <Notice kind="error">{linkError}</Notice>}
      <label className="pr-note-title">
        Title
        <input
          value={title}
          onChange={(e) => {
            setTitle(e.target.value);
            setMetaDirty(true);
          }}
          onBlur={() => void saveMeta()}
        />
      </label>
      <label className="pr-note-tags">
        Tags
        <input
          aria-label="Tags"
          value={tags}
          placeholder="Comma-separated tags"
          onChange={(e) => {
            setTags(e.target.value);
            setMetaDirty(true);
          }}
          onBlur={() => void saveMeta()}
        />
      </label>
      <div
        className="pr-note-body"
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget)) void flush();
        }}
      >
        {preview ? (
          <Preview
            source={snapshot.body}
            onLink={(url) => void bridge.openUrl(url).catch(() => {})}
            onRelativeLink={follow}
          />
        ) : (
          <MarkdownEditor
            key={note.id}
            value={snapshot.body}
            readOnly={false}
            onChange={(body) => saverRef.current?.edit(body)}
            references={noteReferences(bridge, note)}
          />
        )}
      </div>
      <p className="pr-note-save" role="status">
        {snapshot.dirty ? "Unsaved changes" : "Saved"}
      </p>
      <Dialog
        alert
        open={dialog}
        onOpenChange={setDialog}
        title="Delete this note?"
        description="This permanently removes the note from the Library."
        actions={
          <>
            <Button onPress={() => setDialog(false)}>Cancel</Button>
            <Button variant="danger" onPress={() => void remove()}>
              Delete
            </Button>
          </>
        }
      />
    </section>
  );
}
