import { useEffect, useRef, useState } from "react";
import { EditorState } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";
import { ReferencePicker } from "../references/ReferencePicker";
import type { ReferenceSource } from "../references/references";
import { insertLink, toggleLinePrefix, toggleWrap } from "./format";

export interface MarkdownEditorProps {
  /** The text to start from. The editor is uncontrolled after mount; change `key` to reset it. */
  value: string;
  readOnly: boolean;
  onChange(value: string): void;
  /**
   * Stores a pasted or dropped image and resolves with its URL; the editor
   * inserts ![name](url) where it landed. Without it, images are not taken.
   */
  uploadImage?(file: File): Promise<string>;
  /** An upload failed: its placeholder was removed. */
  onUploadError?(message: string): void;
  /** Saved items to link or quote; adds a Reference button and Mod-Shift-k. */
  references?: ReferenceSource;
  /**
   * Moves the cursor to the start of a body line (1-based, counted in the text
   * given to the editor), scrolls it into view and focuses the editor. A new
   * object asks again, so the same line can be asked for twice.
   */
  revealLine?: { line: number };
  /** The line the cursor is on (1-based), whenever it moves. */
  onCursor?(line: number): void;
}

let uploads = 0;

const imageFiles = (list: FileList | null | undefined) => Array.from(list ?? []).filter((f) => f.type.startsWith("image/"));
const altText = (name: string) => name.replace(/\.[^.]*$/, "").replace(/[[\]]/g, "");

/** Inserts a placeholder per file at pos, then swaps each for the uploaded image's Markdown. */
function startUploads(view: EditorView, files: File[], pos: number, upload: (f: File) => Promise<string>, onError?: (m: string) => void) {
  for (const file of files) {
    const marker = `![Uploading ${altText(file.name)} #${++uploads}…]()`;
    const text = marker + "\n";
    view.dispatch({ changes: { from: pos, insert: text }, selection: { anchor: pos + text.length } });
    pos += text.length;
    const swap = (insert: string) => {
      const at = view.state.doc.toString().indexOf(marker);
      if (at >= 0) view.dispatch({ changes: { from: at, to: at + marker.length + (insert ? 0 : 1), insert } });
    };
    upload(file).then(
      (url) => swap(`![${altText(file.name)}](${url})`),
      (e) => {
        swap("");
        onError?.(e instanceof Error ? e.message : String(e));
      },
    );
  }
}

/** CodeMirror 6 on the raw body text; it never rewrites what the user did not type. */
export function MarkdownEditor({ value, readOnly, onChange, uploadImage, onUploadError, references, revealLine, onCursor }: MarkdownEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const viewRef = useRef<EditorView | null>(null);
  const [picking, setPicking] = useState(false);
  const canRef = useRef(false);
  canRef.current = !!references && !readOnly;
  const changed = useRef(onChange);
  changed.current = onChange;
  const upload = useRef(uploadImage);
  upload.current = uploadImage;
  const cursor = useRef(onCursor);
  cursor.current = onCursor;
  const failed = useRef(onUploadError);
  failed.current = onUploadError;

  useEffect(() => {
    if (!host.current) return;
    const view = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: value,
        extensions: [
          history(),
          keymap.of([
            {
              key: "Mod-Shift-k",
              run: () => {
                if (!canRef.current) return false;
                setPicking(true);
                return true;
              },
            },
            { key: "Mod-b", run: (v) => (readOnly ? false : (toggleWrap(v, "**"), true)) },
            { key: "Mod-i", run: (v) => (readOnly ? false : (toggleWrap(v, "*"), true)) },
            ...defaultKeymap,
            ...historyKeymap,
          ]),
          markdown(),
          EditorView.lineWrapping,
          EditorState.readOnly.of(readOnly),
          EditorView.editable.of(!readOnly),
          EditorView.contentAttributes.of({ "aria-label": "Body", "aria-multiline": "true", role: "textbox" }),
          EditorView.domEventHandlers({
            paste(e, view) {
              const files = imageFiles(e.clipboardData?.files);
              if (!upload.current || readOnly || files.length === 0) return false;
              e.preventDefault();
              startUploads(view, files, view.state.selection.main.head, upload.current, failed.current);
              return true;
            },
            drop(e, view) {
              const files = imageFiles(e.dataTransfer?.files);
              if (!upload.current || readOnly || files.length === 0) return false;
              e.preventDefault();
              const pos = view.posAtCoords({ x: e.clientX, y: e.clientY }) ?? view.state.selection.main.head;
              startUploads(view, files, pos, upload.current, failed.current);
              return true;
            },
          }),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) changed.current(u.state.doc.toString());
            if (u.docChanged || u.selectionSet) cursor.current?.(u.state.doc.lineAt(u.state.selection.main.head).number);
          }),
        ],
      }),
    });
    viewRef.current = view;
    return () => {
      viewRef.current = null;
      view.destroy();
    };
    // value is the starting text only; readOnly changes rebuild the editor.
  }, [readOnly]);

  useEffect(() => {
    const view = viewRef.current;
    if (!revealLine || !view) return;
    const doc = view.state.doc;
    const at = doc.line(Math.min(Math.max(1, Math.floor(revealLine.line)), doc.lines)).from;
    view.dispatch({ selection: { anchor: at }, effects: EditorView.scrollIntoView(at, { y: "center" }) });
    view.focus();
    // readOnly rebuilds the editor, which must show the line again.
  }, [revealLine, readOnly]);

  const insert = (text: string) => {
    let md = text;
    const view = viewRef.current;
    setPicking(false);
    if (!view) return;
    const { from, to } = view.state.selection.main;
    // A quote is a block: start it on its own paragraph.
    if (md.startsWith(">")) {
      const before = view.state.doc.sliceString(Math.max(0, from - 2), from);
      if (from > 0 && before !== "\n\n") md = (before.endsWith("\n") ? "\n" : "\n\n") + md;
    }
    view.dispatch({ changes: { from, to, insert: md }, selection: { anchor: from + md.length } });
    view.focus();
  };

  return (
    <div className="pe-editor-wrap">
      {!readOnly && (
        <div className="pe-toolbar" role="toolbar" aria-label="Formatting">
          <button type="button" aria-label="Bold" aria-keyshortcuts="Meta+B Control+B" onClick={() => viewRef.current && toggleWrap(viewRef.current, "**")}><b>B</b></button>
          <button type="button" aria-label="Italic" aria-keyshortcuts="Meta+I Control+I" onClick={() => viewRef.current && toggleWrap(viewRef.current, "*")}><i>I</i></button>
          <button type="button" aria-label="Heading" onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "## ")}>H</button>
          <button type="button" aria-label="Link" onClick={() => viewRef.current && insertLink(viewRef.current)}>Link</button>
          <button type="button" aria-label="List" onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "- ")}>List</button>
          <button type="button" aria-label="Block quote" onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "> ")}>Quote</button>
          <button type="button" aria-label="Code" onClick={() => viewRef.current && toggleWrap(viewRef.current, "`")}>Code</button>
          {references && <button type="button" onClick={() => setPicking(true)} aria-keyshortcuts="Meta+Shift+K Control+Shift+K">Reference</button>}
        </div>
      )}
      <div className="pe-editor" ref={host} />
      {picking && references && (
        <ReferencePicker source={references} onInsert={insert} onClose={() => { setPicking(false); viewRef.current?.focus(); }} />
      )}
    </div>
  );
}
