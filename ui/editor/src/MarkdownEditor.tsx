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
}

/** CodeMirror 6 on the raw body text; it never rewrites what the user did not type. */
export function MarkdownEditor({ value, readOnly, onChange }: MarkdownEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const changed = useRef(onChange);
  changed.current = onChange;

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
