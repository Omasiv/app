import { SelectionBar } from "./SelectionBar";
import { activeFormats, blocks as blockActions, inline as inlineActions } from "./actions";
import { ContextMenu, type MenuExtra } from "./ContextMenu";
import { useEffect, useMemo, useRef, useState } from "react";
import { EditorState, Prec } from "@codemirror/state";
import { EditorView, keymap } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";
import { ReferencePicker } from "../references/ReferencePicker";
import type { ReferenceSource } from "../references/references";
import { codeLanguages } from "./languages";
import { markdownHighlight } from "./highlight";
import { flashLine, lineFlash } from "./flash";
import { insertLink, toggleLinePrefix, toggleWrap } from "./format";
import { focusCompartment, focusWriting, scrollBoxOf } from "./focus";
import { slashMenu, type SlashHost } from "./slash";
import { altFromName, type MediaPickerApi } from "./images";

/** One editor action as the host's palette shows it. */
export interface EditorCommand {
  id: string;
  title: string;
  group: "Format" | "Insert";
  /** The selection already has this format. */
  active?: boolean;
  run(): void;
}

export interface MarkdownEditorProps {
  /** The text to start from. The editor is uncontrolled after mount; change `key` to reset it. */
  value: string;
  readOnly: boolean;
  /** Place the shared formatting pill at the text's top or above the editor footer. */
  toolbarPosition?: "top" | "bottom";
  /** Show the formatting bar all the time. Off, formatting comes from the selection bar only. */
  persistentToolbar?: boolean;
  /** Use the flat, full-height writing surface and floating controls layout. */
  writingSurface?: boolean;
  /** Focus writing: everything but the current paragraph is dimmed and the cursor line stays in the middle. */
  focus?: boolean;
  /** Esc inside the editor while focus writing is on. */
  onExitFocus?(): void;
  /** Mod+Enter inside the editor: the surface's save. Without it, Mod+Enter inserts a line. */
  onSubmit?(): void;
  onChange(value: string): void;
  /** The current selection in UTF-16 offsets, matching JavaScript string slicing. */
  onSelection?(selection: { from: number; to: number; text: string }): void;
  /**
   * Stores a pasted or dropped image and resolves with its URL; the editor
   * inserts ![name](url) where it landed. Without it, images are not taken.
   */
  uploadImage?(file: File): Promise<string>;
  /** An upload failed: its placeholder was removed. */
  uploadAttachment?(file: File): Promise<string>;
  onAttachmentError?(message: string): void;
  onUploadError?(message: string): void;
  /**
   * Opens the app's media dialog (existing images with previews, and upload).
   * The "/" menu's Media and the toolbar's Add image call it; without it they
   * open the computer's file picker.
   */
  pickMedia?(api: MediaPickerApi): void;
  /** Saved items to link or quote; adds a Reference button and Mod-Shift-k. */
  references?: ReferenceSource;
  /**
   * Moves the cursor to the start of a body line (1-based, counted in the text
   * given to the editor), scrolls it into view and focuses the editor. A new
   * object asks again, so the same line can be asked for twice.
   */
  revealLine?: { line: number };
  /** Moves the cursor to the exact document end, scrolls there, and focuses on each new request. */
  focusEnd?: number;
  /**
   * Inserts this Markdown at the cursor (a quote starts its own paragraph). A new object asks
   * again. Nothing happens while the editor is read-only.
   */
  insertRequest?: { text: string };
  /** The line the cursor is on (1-based), whenever it moves. */
  onCursor?(line: number): void;
  /** The line at the reading position (a third of the way down the visible page), as the page scrolls. */
  onReadingLine?(line: number): void;
  /**
   * The editor's actions (formats, blocks, inserts) for the host's command palette; called again
   * when they change. Each runs on the text's current selection.
   */
  onActions?(actions: EditorCommand[]): void;
}

let uploads = 0;

const imageFiles = (list: FileList | null | undefined) =>
  Array.from(list ?? []).filter((f) => f.type.startsWith("image/"));
const altText = (name: string) => name.replace(/\.[^.]*$/, "").replace(/[[\]]/g, "");

function attachmentLink(name: string, url: string): string {
  const label = name.replace(/[\\\[\]]/g, "\\$&").replace(/[\r\n]/g, " ");
  const destination = url.replace(/[\s<>\\]/g, (char) => encodeURIComponent(char));
  return `[${label}](<${destination}>)`;
}

/** Inserts a placeholder per file at pos, then swaps each for the uploaded image's Markdown. */
function startUploads(
  view: EditorView,
  files: File[],
  pos: number,
  upload: (f: File) => Promise<string>,
  onError?: (m: string) => void,
) {
  for (const file of files) {
    const marker = `![Uploading ${altText(file.name)} #${++uploads}…]()`;
    const text = marker + "\n";
    view.dispatch({
      changes: { from: pos, insert: text },
      selection: { anchor: pos + text.length },
    });
    pos += text.length;
    const swap = (insert: string) => {
      const at = view.state.doc.toString().indexOf(marker);
      if (at >= 0)
        view.dispatch({ changes: { from: at, to: at + marker.length + (insert ? 0 : 1), insert } });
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
export function MarkdownEditor({
  value,
  readOnly,
  toolbarPosition = "top",
  persistentToolbar = true,
  writingSurface = false,
  focus,
  onExitFocus,
  onSubmit,
  onChange,
  onSelection,
  uploadImage,
  uploadAttachment,
  onAttachmentError,
  onUploadError,
  references,
  pickMedia,
  revealLine,
  onCursor,
  onReadingLine,
  onActions,
  focusEnd,
  insertRequest,
}: MarkdownEditorProps) {
  const host = useRef<HTMLDivElement>(null);
  const viewRef = useRef<EditorView | null>(null);
  const [picking, setPicking] = useState(false);
  // The selection bar re-measures on every bump; it waits while the mouse is still dragging.
  const [tick, setTick] = useState(0);
  const [dragging, setDragging] = useState(false);
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  // The selection's formats, kept as a sorted key so a cursor move that changes nothing doesn't
  // re-render.
  const [activeKey, setActiveKey] = useState("");
  const active = useMemo(() => new Set(activeKey ? activeKey.split(",") : []), [activeKey]);
  const pendingAttachments = useRef(new Set<{ view: EditorView; pos: number }>());
  const attachmentInput = useRef<HTMLInputElement>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  const canRef = useRef(false);
  canRef.current = !!references && !readOnly;
  const exitFocus = useRef(onExitFocus);
  exitFocus.current = focus ? onExitFocus : undefined;
  const submit = useRef(onSubmit);
  submit.current = onSubmit;
  const changed = useRef(onChange);
  changed.current = onChange;
  const selectionChanged = useRef(onSelection);
  selectionChanged.current = onSelection;
  const upload = useRef(uploadImage);
  upload.current = uploadImage;
  const cursor = useRef(onCursor);
  cursor.current = onCursor;
  const reading = useRef(onReadingLine);
  reading.current = onReadingLine;
  const failed = useRef(onUploadError);
  failed.current = onUploadError;
  // What the "/" menu may offer, read when it opens (the editor is built once).
  const slashHost = useRef<SlashHost>({});
  slashHost.current = {
    ...(uploadImage ? { upload: () => fileInput.current?.click() } : {}),
    ...(pickMedia && uploadImage ? { pickMedia: () => openMedia() } : {}),
    ...(references ? { reference: () => setPicking(true) } : {}),
  };

  useEffect(() => {
    if (!host.current) return;
    const view = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: value,
        extensions: [
          // Above everything else, so Esc leaves focus writing even if a menu or the default keymap would take it.
          // Also above the default keymap, which takes Mod+Enter for a blank line.
          Prec.highest(
            keymap.of([
              {
                key: "Escape",
                run: () => (exitFocus.current ? (exitFocus.current(), true) : false),
              },
              {
                key: "Mod-Enter",
                run: () => (submit.current ? (submit.current(), true) : false),
              },
            ]),
          ),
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
          ...(readOnly ? [] : [slashMenu(() => slashHost.current)]),
          markdown({ codeLanguages }),
          markdownHighlight,
          lineFlash,
          EditorView.lineWrapping,
          focusCompartment.of([]),
          EditorState.readOnly.of(readOnly),
          EditorView.editable.of(!readOnly),
          EditorView.contentAttributes.of({
            "aria-label": "Body",
            "aria-multiline": "true",
            role: "textbox",
            spellcheck: "true",
          }),
          EditorView.domEventHandlers({
            contextmenu(e, view) {
              e.preventDefault();
              // A right-click outside the selection moves the cursor there, as in any editor.
              const pos = view.posAtCoords({ x: e.clientX, y: e.clientY });
              const { from, to } = view.state.selection.main;
              if (pos != null && (pos < from || pos > to))
                view.dispatch({ selection: { anchor: pos } });
              view.focus();
              setMenu({ x: e.clientX, y: e.clientY });
              return true;
            },
            mousedown(e) {
              if (e.button !== 0) return false;
              setDragging(true);
              const up = () => {
                setDragging(false);
                window.removeEventListener("mouseup", up);
              };
              window.addEventListener("mouseup", up);
              return false;
            },
            paste(e, view) {
              const files = imageFiles(e.clipboardData?.files);
              if (!upload.current || readOnly || files.length === 0) return false;
              e.preventDefault();
              startUploads(
                view,
                files,
                view.state.selection.main.head,
                upload.current,
                failed.current,
              );
              return true;
            },
            drop(e, view) {
              const files = imageFiles(e.dataTransfer?.files);
              if (!upload.current || readOnly || files.length === 0) return false;
              e.preventDefault();
              const pos =
                view.posAtCoords({ x: e.clientX, y: e.clientY }) ?? view.state.selection.main.head;
              startUploads(view, files, pos, upload.current, failed.current);
              return true;
            },
          }),
          EditorView.updateListener.of((u) => {
            for (const pending of pendingAttachments.current) {
              if (pending.view === u.view) pending.pos = u.changes.mapPos(pending.pos, 1);
            }
            if (u.docChanged) changed.current(u.state.doc.toString());
            if (u.docChanged || u.selectionSet) {
              const selected = u.state.selection.main;
              selectionChanged.current?.({
                from: selected.from,
                to: selected.to,
                text: u.state.sliceDoc(selected.from, selected.to),
              });
            }
            if (u.docChanged || u.selectionSet)
              cursor.current?.(u.state.doc.lineAt(u.state.selection.main.head).number);
            if (u.docChanged || u.selectionSet)
              setActiveKey([...activeFormats(u.state)].sort().join(","));
            if (u.selectionSet || u.focusChanged || u.geometryChanged || u.viewportChanged)
              setTick((n) => n + 1);
          }),
        ],
      }),
    });
    viewRef.current = view;
    const scrolled = () => setTick((n) => n + 1);
    view.scrollDOM.addEventListener("scroll", scrolled, { passive: true });
    // On an entry page the title and text scroll together in the page's box, not the editor's.
    const page = view.dom.closest<HTMLElement>(".pr-page-scroll");
    const pane = view.dom.closest<HTMLElement>(".pe-editor");
    const readingLine = () => {
      if (!reading.current) return;
      // The box that scrolls now: the page, or (on a writing surface) the editor's own pane.
      const r = scrollBoxOf(view).getBoundingClientRect();
      const x = view.contentDOM.getBoundingClientRect().left + 40;
      const pos = view.posAtCoords({ x, y: r.top + r.height * 0.3 }, false);
      reading.current(view.state.doc.lineAt(pos).number);
    };
    const pageScrolled = () => {
      scrolled();
      readingLine();
    };
    page?.addEventListener("scroll", pageScrolled, { passive: true });
    pane?.addEventListener("scroll", pageScrolled, { passive: true });
    view.scrollDOM.addEventListener("scroll", readingLine, { passive: true });
    const first = requestAnimationFrame(readingLine);
    return () => {
      cancelAnimationFrame(first);
      page?.removeEventListener("scroll", pageScrolled);
      pane?.removeEventListener("scroll", pageScrolled);
      view.scrollDOM.removeEventListener("scroll", readingLine);
      view.scrollDOM.removeEventListener("scroll", scrolled);
      viewRef.current = null;
      view.destroy();
    };
    // value is the starting text only; readOnly changes rebuild the editor.
  }, [readOnly]);

  useEffect(() => {
    viewRef.current?.dispatch({ effects: focusCompartment.reconfigure(focusWriting(!!focus)) });
  }, [focus, readOnly]);

  useEffect(() => {
    const view = viewRef.current;
    if (!revealLine || !view) return;
    const doc = view.state.doc;
    const at = doc.line(Math.min(Math.max(1, Math.floor(revealLine.line)), doc.lines)).from;
    view.dispatch({
      selection: { anchor: at },
      effects: EditorView.scrollIntoView(at, { y: "start", yMargin: 96 }),
    });
    // A heading you jump to lands near the top, where you start reading, not mid-page. On an entry
    // page the title and text scroll in the page's box, so settle it there once the line is laid out.
    const page = view.dom.closest<HTMLElement>(".pr-page-scroll");
    const settle = requestAnimationFrame(() => {
      const c = view.coordsAtPos(at);
      if (page && c) page.scrollTop += c.top - (page.getBoundingClientRect().top + 96);
    });
    view.focus();
    flashLine(view, at);
    // readOnly rebuilds the editor, which must show the line again.
    return () => cancelAnimationFrame(settle);
  }, [revealLine, readOnly]);

  useEffect(() => {
    const view = viewRef.current;
    if (focusEnd == null || !view) return;
    const end = view.state.doc.length;
    view.dispatch({
      selection: { anchor: end },
      effects: EditorView.scrollIntoView(end, { y: "end", yMargin: 48 }),
    });
    view.focus();
  }, [focusEnd, readOnly]);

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

  // A host asks for text at the cursor; the same insert the media picker uses.
  useEffect(() => {
    if (!insertRequest || readOnly) return;
    insert(insertRequest.text);
    // Only a new request inserts; the insert closure is current for this render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [insertRequest]);

  const choosePicker = useRef(pickMedia);
  choosePicker.current = pickMedia;
  const openMedia = (attachment = false) => {
    const input = attachment ? attachmentInput : fileInput;
    const view = viewRef.current;
    const pick = choosePicker.current;
    if (!view || !pick) return input.current?.click();
    pick({
      attachment,
      upload: () => input.current?.click(),
      insert: (c) => {
        const md = attachment
          ? attachmentLink(c.name, c.url)
          : `![${c.alt || altFromName(c.name)}](${c.url})`;
        const { from, to } = view.state.selection.main;
        view.dispatch({
          changes: { from, to, insert: md },
          selection: { anchor: from + md.length },
        });
        view.focus();
      },
    });
  };
  const chosen = (list: FileList | null) => {
    const view = viewRef.current;
    const files = imageFiles(list);
    if (!view || !upload.current || files.length === 0) return;
    startUploads(view, files, view.state.selection.main.head, upload.current, failed.current);
    view.focus();
  };

  // The palette's list: what the toolbar and the menu offer, run on the editor's selection.
  const hasImage = !!uploadImage;
  const hasAttach = !!uploadAttachment;
  const hasRefs = !!references;
  const opener = useRef({ openMedia, file: () => fileInput.current?.click() });
  opener.current = { openMedia, file: () => fileInput.current?.click() };
  const pickable = !!pickMedia;
  useEffect(() => {
    if (!onActions) return;
    if (readOnly) {
      onActions([]);
      return;
    }
    const on = (f: (v: EditorView) => void) => () => {
      const v = viewRef.current;
      if (v) f(v);
    };
    const fmt: EditorCommand[] = [...inlineActions, ...blockActions].map((a) => ({
      id: `editor.${a.id}`,
      title: a.label,
      group: "Format",
      active: active.has(a.id),
      run: on(a.run),
    }));
    const ins: EditorCommand[] = [
      ...(hasImage
        ? [
            {
              id: "editor.image",
              title: pickable ? "Insert image from media…" : "Insert image…",
              group: "Insert" as const,
              run: () => (pickable ? opener.current.openMedia() : opener.current.file()),
            },
          ]
        : []),
      ...(hasImage && pickable
        ? [
            {
              id: "editor.image-upload",
              title: "Upload image…",
              group: "Insert" as const,
              run: () => opener.current.file(),
            },
          ]
        : []),
      ...(hasAttach
        ? [
            {
              id: "editor.attach",
              title: "Insert attachment…",
              group: "Insert" as const,
              run: () =>
                pickable ? opener.current.openMedia(true) : attachmentInput.current?.click(),
            },
          ]
        : []),
      ...(hasRefs
        ? [
            {
              id: "editor.reference",
              title: "Insert reference from Library…",
              group: "Insert" as const,
              run: () => setPicking(true),
            },
          ]
        : []),
      {
        id: "editor.hr",
        title: "Insert divider",
        group: "Insert",
        run: on((v) => {
          const at = v.state.doc.lineAt(v.state.selection.main.head);
          const insert = (at.length ? "\n\n" : "") + "---\n\n";
          const pos = at.to;
          v.dispatch({
            changes: { from: pos, insert },
            selection: { anchor: pos + insert.length },
          });
          v.focus();
        }),
      },
      {
        id: "editor.table",
        title: "Insert table",
        group: "Insert",
        run: on((v) => {
          const t = "| Column | Column |\n| --- | --- |\n| | |\n";
          const at = v.state.doc.lineAt(v.state.selection.main.head);
          const insert = (at.length ? "\n\n" : "") + t;
          v.dispatch({
            changes: { from: at.to, insert },
            selection: {
              anchor: at.to + insert.indexOf("Column"),
              head: at.to + insert.indexOf("Column") + 6,
            },
          });
          v.focus();
        }),
      },
    ];
    onActions([...fmt, ...ins]);
  }, [onActions, readOnly, hasImage, hasAttach, hasRefs, pickable, active]);
  useEffect(() => () => onActions?.([]), [onActions]);

  return (
    <div
      className="pe-editor-wrap"
      data-toolbar-position={toolbarPosition}
      data-writing-surface={writingSurface ? "true" : undefined}
    >
      {!readOnly && persistentToolbar && (
        <div className="pe-toolbar" role="toolbar" aria-label="Formatting">
          <button
            type="button"
            aria-label="Bold"
            aria-pressed={active.has("bold")}
            title="Bold (⌘B)"
            aria-keyshortcuts="Meta+B Control+B"
            onClick={() => viewRef.current && toggleWrap(viewRef.current, "**")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M7 5h6a3 3 0 0 1 0 6H7zM7 11h7a3 3 0 0 1 0 6H7z" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="Italic"
            aria-pressed={active.has("italic")}
            title="Italic (⌘I)"
            aria-keyshortcuts="Meta+I Control+I"
            onClick={() => viewRef.current && toggleWrap(viewRef.current, "*")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M10 4h8M6 20h8M14 4l-4 16" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="Heading"
            aria-pressed={active.has("h2")}
            title="Heading"
            onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "## ")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M6 4v16M18 4v16M6 12h12" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="Link"
            aria-pressed={active.has("link")}
            title="Link"
            onClick={() => viewRef.current && insertLink(viewRef.current)}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="List"
            aria-pressed={active.has("list")}
            title="List"
            onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "- ")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M9 6h12M9 12h12M9 18h12M4 6h.01M4 12h.01M4 18h.01" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="Block quote"
            aria-pressed={active.has("quote")}
            title="Quote"
            onClick={() => viewRef.current && toggleLinePrefix(viewRef.current, "> ")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M10 8H6v5h4zM10 13c0 3-1 4-3 5M18 8h-4v5h4zM18 13c0 3-1 4-3 5" />
            </svg>
          </button>
          <button
            type="button"
            aria-label="Code"
            aria-pressed={active.has("code")}
            title="Code"
            onClick={() => viewRef.current && toggleWrap(viewRef.current, "`")}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
              <path d="M8 8l-4 4 4 4M16 8l4 4-4 4M14 5l-4 14" />
            </svg>
          </button>
          {uploadAttachment && (
            <button
              type="button"
              aria-label="Attach file"
              title="Attach a file (PDF, text, CSV, zip)"
              onClick={() => (pickMedia ? openMedia(true) : attachmentInput.current?.click())}
            >
              <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
                <path d="M20 11.5l-7.8 7.8a5 5 0 0 1-7-7l8.5-8.5a3.3 3.3 0 0 1 4.7 4.7l-8.5 8.5a1.7 1.7 0 0 1-2.4-2.4l7.8-7.8" />
              </svg>
            </button>
          )}
          {uploadImage && (
            <button
              type="button"
              aria-label="Add image"
              title="Add image"
              onClick={() => (pickMedia ? openMedia() : fileInput.current?.click())}
            >
              <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
                <rect x="3" y="4" width="18" height="16" rx="2" />
                <circle cx="9" cy="10" r="1.6" />
                <path d="M21 16l-5-5-8 9" />
              </svg>
            </button>
          )}
          {references && (
            <button
              type="button"
              aria-label="Reference"
              title="Reference"
              onClick={() => setPicking(true)}
              aria-keyshortcuts="Meta+Shift+K Control+Shift+K"
            >
              <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
                <path d="M6 4h12v17l-6-4-6 4z" />
              </svg>
            </button>
          )}
        </div>
      )}
      <input
        ref={attachmentInput}
        type="file"
        accept=".pdf,.txt,.csv,.zip"
        hidden
        aria-label="Choose attachment to upload"
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = "";
          const view = viewRef.current;
          if (!file || !view || !uploadAttachment || readOnly) return;
          const pending = { view, pos: view.state.selection.main.head };
          pendingAttachments.current.add(pending);
          void uploadAttachment(file)
            .then(
              (url) => {
                if (viewRef.current === view)
                  view.dispatch({
                    changes: { from: pending.pos, insert: attachmentLink(file.name, url) },
                  });
              },
              (error) => {
                if (viewRef.current === view)
                  (onAttachmentError ?? failed.current)?.(
                    error instanceof Error ? error.message : String(error),
                  );
              },
            )
            .finally(() => pendingAttachments.current.delete(pending));
          view.focus();
        }}
      />
      <input
        ref={fileInput}
        type="file"
        accept="image/*"
        multiple
        hidden
        aria-label="Choose images to add"
        onChange={(e) => {
          chosen(e.target.files);
          e.target.value = "";
        }}
      />
      <div className="pe-editor" ref={host} />
      {!readOnly && !menu && (
        <SelectionBar view={viewRef.current} tick={tick} dragging={dragging} active={active} />
      )}
      {menu && viewRef.current && (
        <ContextMenu
          view={viewRef.current}
          x={menu.x}
          y={menu.y}
          readOnly={readOnly}
          inserts={[
            ...(uploadImage
              ? [
                  {
                    id: "image",
                    label: "Image…",
                    run: () => (pickMedia ? openMedia() : fileInput.current?.click()),
                  } as MenuExtra,
                ]
              : []),
            ...(uploadAttachment
              ? [
                  {
                    id: "attach",
                    label: "Attachment…",
                    run: () => (pickMedia ? openMedia(true) : attachmentInput.current?.click()),
                  } as MenuExtra,
                ]
              : []),
            ...(references
              ? [
                  {
                    id: "ref",
                    label: "Reference…",
                    keys: "⇧⌘K",
                    run: () => setPicking(true),
                  } as MenuExtra,
                ]
              : []),
          ]}
          onClose={() => setMenu(null)}
        />
      )}
      {picking && references && (
        <ReferencePicker
          source={references}
          onInsert={insert}
          onClose={() => {
            setPicking(false);
            viewRef.current?.focus();
          }}
        />
      )}
    </div>
  );
}
