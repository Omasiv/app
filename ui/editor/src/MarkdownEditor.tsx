import { useEffect, useRef } from "react";
import { EditorState } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";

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
export function MarkdownEditor({ value, readOnly, onChange, uploadImage, onUploadError }: MarkdownEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const changed = useRef(onChange);
  changed.current = onChange;
  const upload = useRef(uploadImage);
  upload.current = uploadImage;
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
          keymap.of([...defaultKeymap, ...historyKeymap]),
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
          }),
        ],
      }),
    });
    return () => view.destroy();
    // value is the starting text only; readOnly changes rebuild the editor.
  }, [readOnly]);

  return <div className="pe-editor" ref={host} />;
}
