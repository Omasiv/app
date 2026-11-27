import { Button, Dialog, DrawerPills, Menu, Notice, TextField } from "@pressroom/components";
import { errorText, type Bridge, type LibraryNote } from "@pressroom/bridge";
import { MarkdownEditor, Preview } from "@pressroom/editor";
import { useCallback, useEffect, useRef, useState } from "react";
import { useDirtyGuard } from "../shell/dirty";
import { libraryChanged } from "../library/changed";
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
  const [showFields, setShowFields] = useState(false);
  const saverRef = useRef<DocumentSaver | null>(null);
  const [loadError, setLoadError] = useState("");
  const [loadAttempt, setLoadAttempt] = useState(0);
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
  }, [bridge, noteId, loadAttempt]);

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
      libraryChanged();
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
      if (!(await flush())) {
        setMetaError("Save the note successfully before deleting it.");
        return;
      }
      await bridge.deleteNote(note.id, saverRef.current?.snapshot().revision ?? note.revision);
      libraryChanged();
      onDeleted();
    } catch (e) {
      setMetaError(errorText(e));
    }
  };
  if (loadError)
    return (
      <Notice kind="error">
        {loadError} <Button onPress={() => setLoadAttempt((attempt) => attempt + 1)}>Retry</Button>
      </Notice>
    );
  if (!note || !saverRef.current) return <p className="pr-status">Loading note…</p>;
  return (
    <section className="pr-notes pr-note-editor" aria-label="Note editor">
      {(snapshot.error || metaError) && (
        <Notice kind="error">
          {snapshot.error || metaError} <Button onPress={() => void flush()}>Retry save</Button>
        </Notice>
      )}
      {linkError && <Notice kind="error">{linkError}</Notice>}
      <section className="pr-note-writing" aria-label="Note editor">
        <input
          className="pr-page-title"
          aria-label="Title"
          placeholder="Untitled note"
          value={title}
          onChange={(event) => {
            setTitle(event.target.value);
            setMetaDirty(true);
          }}
          onBlur={() => void saveMeta()}
        />
        {showFields && (
          <div className="pr-note-fields">
            <TextField
              label="Tags"
              value={tags}
              placeholder="Comma-separated tags"
              input={{ onBlur: () => void saveMeta() }}
              onChange={(value) => {
                setTags(value);
                setMetaDirty(true);
              }}
            />
          </div>
        )}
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
              toolbarPosition="bottom"
              onChange={(body) => saverRef.current?.edit(body)}
              references={noteReferences(bridge, note)}
            />
          )}
        </div>
        <div className="pr-foot">
          <span className="pr-spacer" />
          <span className="pr-foot-item" role="status">
            {snapshot.dirty || metaDirty ? "Unsaved changes" : "Saved"}
          </span>
          <Menu
            label="More note actions"
            items={[{ label: "Delete note", danger: true, onSelect: () => setDialog(true) }]}
          />
          <DrawerPills
            pills={[
              {
                icon: "fields",
                label: "Fields",
                title: "Show or hide note fields",
                open: showFields,
                onToggle: () => setShowFields((open) => !open),
              },
              {
                icon: "preview",
                label: preview ? "Edit" : "Preview",
                title: preview ? "Edit note" : "Preview note",
                open: preview,
                onToggle: () => setPreview((open) => !open),
              },
            ]}
          />
        </div>
      </section>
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
