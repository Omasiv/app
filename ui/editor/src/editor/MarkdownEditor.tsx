import { SelectionBar } from "./SelectionBar";
import { EditorPill, type AddItem, type FormatGroup } from "./EditorPill";
import {
  EDITOR_PREF_DEFAULTS,
  familyStack,
  type EditorPrefs,
  type LineNumbers,
} from "./editorPrefs";
import { AttachIcon, DividerIcon, MediaIcon, ReferenceIcon, TableIcon } from "@omasiv/components";
import { activeFormats, blocks as blockActions, inline as inlineActions } from "./actions";
import { ContextMenu, type MenuExtra } from "./ContextMenu";
import { useEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import { Compartment, EditorState, Prec } from "@codemirror/state";
import {
  EditorView,
  highlightActiveLineGutter,
  keymap,
  lineNumbers as gutterNumbers,
  placeholder as placeholderText,
} from "@codemirror/view";
import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { markdown } from "@codemirror/lang-markdown";
import { ReferencePicker } from "../references/ReferencePicker";
import type { ReferenceSource } from "../references/references";
import { codeLanguages } from "./languages";
import { markdownHighlight } from "./highlight";
import { flashLine, lineFlash } from "./flash";
import { toggleWrap } from "./format";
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

/** The Format list: the inline actions, then the blocks. Shared with the selection bar's icons. */
const formatGroups: FormatGroup[] = [
  { title: "Text", items: inlineActions },
  { title: "Blocks", items: blockActions },
];

/** Inserts text at the cursor, starting on a fresh line when the cursor is mid-line. */
function insertText(view: EditorView, text: string) {
  const at = view.state.selection.main.from;
  const before = at > 0 ? view.state.doc.sliceString(at - 1, at) : "\n";
  view.dispatch(view.state.replaceSelection((before === "\n" ? "" : "\n") + text));
  view.focus();
}

/** The mask for the sides of an unwrapped line with more text out of view. The left fade starts after
 * the line-number column (gw px wide), which stays clear. */
function fadeAcross(left: boolean, right: boolean, gw: number): string {
  const leftStop = `#000 ${gw}px, transparent ${gw}px, #000 ${gw + 24}px`;
  if (left && right) {
    return `linear-gradient(to right, ${leftStop}, #000 calc(100% - 24px), transparent)`;
  }
  if (left) return `linear-gradient(to right, ${leftStop})`;
  return "linear-gradient(to right, #000 calc(100% - 24px), transparent)";
}

const gutterCompartment = new Compartment();
/** The gutter is always there, so the text keeps its place in every mode: "never" hides the numbers
 * with CSS, and "hover" and "focus" fade them in and out. */
const gutterFor = (_mode: LineNumbers) => [gutterNumbers(), highlightActiveLineGutter()];

const wrapCompartment = new Compartment();
const wrapFor = (wrap: boolean) => (wrap ? EditorView.lineWrapping : []);

export interface MarkdownEditorProps {
  /** The text to start from. The editor is uncontrolled after mount; change `key` to reset it. */
  value: string;
  readOnly: boolean;
  /** The text area's accessible name; "Body" when the host has no better one. */
  label?: string;
  /** Shown while the text is empty: a line to start from, and a help line under it. */
  placeholder?: { start: string; help: string };
  /** Place the shared formatting pill at the text's top or above the editor footer. */
  /** Show the formatting bar all the time. Off, formatting comes from the selection bar only. */
  persistentToolbar?: boolean;
  /** The editor's settings from its cog; the defaults when the host has none. */
  prefs?: EditorPrefs;
  /** Set when the host keeps the settings; without it there is no cog. */
  onPrefsChange?(next: EditorPrefs): void;
  /** The fonts installed on this computer, for the font picker. */
  installedFonts?: readonly string[];
  /** The focus action in the pill; absent when the host has no focus mode. */
  focusAction?: { active: boolean; onToggle(): void };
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

/** The start-line copy for an empty entry body: the host passes it, so every entry says the same. */
export const ENTRY_PLACEHOLDER = { start: "Start writing", help: "Type / for options" };

/** The placeholder as two lines: the start, and a muted help line under it. */
function placeholderNode({ start, help }: { start: string; help: string }) {
  const el = document.createElement("span");
  el.className = "pe-placeholder";
  const first = document.createElement("span");
  first.className = "pe-placeholder-start";
  first.textContent = start;
  const second = document.createElement("span");
  second.className = "pe-placeholder-help";
  second.textContent = help;
  el.append(first, second);
  return el;
}

/** CodeMirror 6 on the raw body text; it never rewrites what the user did not type. */
export function MarkdownEditor({
  value,
  readOnly,
  label = "Body",
  placeholder,
  persistentToolbar = true,
  prefs = EDITOR_PREF_DEFAULTS,
  onPrefsChange,
  installedFonts,
  focusAction,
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
  const { lineNumbers, size, family, wrap, spellcheck, dimOthers } = prefs;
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
          ...(placeholder ? [placeholderText(placeholderNode(placeholder))] : []),
          wrapCompartment.of(wrapFor(wrap)),
          gutterCompartment.of(gutterFor(lineNumbers)),
          focusCompartment.of([]),
          EditorState.readOnly.of(readOnly),
          EditorView.editable.of(!readOnly),
          EditorView.contentAttributes.of({
            "aria-label": label,
            "aria-multiline": "true",
            role: "textbox",
            spellcheck: spellcheck ? "true" : "false",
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
    // The boxes that can scroll the text: the editor's own scroller, its pane, and the entry page.
    const scrollers = [
      view.scrollDOM,
      view.dom.closest<HTMLElement>(".pe-editor"),
      view.dom.closest<HTMLElement>(".pr-page-scroll"),
    ].filter((el): el is HTMLElement => !!el);
    // Which sides have more text out of view, and the fades that show them. The fades sit on the box
    // that really scrolls, so they stay at its edges while the text moves under them, and the line
    // numbers (fixed at the left) stay clear of the left fade.
    const sideways = () => {
      const wrapper = view.dom.closest<HTMLElement>(".pe-editor-wrap");
      if (!wrapper) return;
      const across = scrollers.find((el) => el.scrollWidth > el.clientWidth + 1) ?? view.scrollDOM;
      const down = scrollBoxOf(view);
      const max = across.scrollWidth - across.clientWidth;
      const left = across.scrollLeft > 1;
      const right = across.scrollLeft < max - 1;
      const top = down.scrollTop > 1;
      wrapper.dataset.more = left && right ? "both" : left ? "left" : right ? "right" : "none";
      wrapper.dataset.moreY = top ? "top" : "none";
      // The left fade starts after the number column only while the numbers show. Hidden, the fade
      // starts at the edge, so there is no gap.
      const mode = wrapper.dataset.lineNumbers;
      const showing =
        mode === "always" ||
        (mode === "hover" && wrapper.matches(":hover")) ||
        (mode === "focus" && wrapper.matches(":focus-within"));
      const gw = showing
        ? (view.dom.querySelector<HTMLElement>(".cm-gutters")?.offsetWidth ?? 0)
        : 0;
      const x =
        wrapper.dataset.wrap === "off" && (left || right) ? fadeAcross(left, right, gw) : "";
      const y = top ? "linear-gradient(to bottom, transparent, #000 24px)" : "";
      for (const el of scrollers) {
        const layers = [el === across ? x : "", el === down ? y : ""].filter(Boolean);
        if (layers.length === 0 && !el.dataset.fades) continue;
        el.dataset.fades = layers.length ? "on" : "";
        const mask = layers.join(", ");
        el.style.maskImage = mask;
        el.style.webkitMaskImage = mask;
        el.style.maskComposite = layers.length > 1 ? "intersect" : "";
        el.style.webkitMaskComposite = layers.length > 1 ? "source-in" : "";
      }
    };
    const scrolledAcross = () => {
      scrolled();
      sideways();
    };
    for (const el of scrollers) el.addEventListener("scroll", scrolledAcross, { passive: true });
    // Hovering or focusing the editor shows the numbers in those modes, so the fade follows.
    const wrapperEl = view.dom.closest<HTMLElement>(".pe-editor-wrap");
    const showChanged = () => sideways();
    const showEvents = ["mouseenter", "mouseleave", "focusin", "focusout"] as const;
    for (const type of showEvents) wrapperEl?.addEventListener(type, showChanged);
    sideways();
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
      for (const el of scrollers) el.removeEventListener("scroll", scrolledAcross);
      for (const type of showEvents) wrapperEl?.removeEventListener(type, showChanged);
      viewRef.current = null;
      view.destroy();
    };
    // value is the starting text only; readOnly changes rebuild the editor.
  }, [readOnly]);

  useEffect(() => {
    viewRef.current?.dispatch({
      effects: focusCompartment.reconfigure(focusWriting(!!focus, dimOthers)),
    });
  }, [focus, readOnly, dimOthers]);

  useEffect(() => {
    viewRef.current?.dispatch({ effects: gutterCompartment.reconfigure(gutterFor(lineNumbers)) });
  }, [lineNumbers]);

  useEffect(() => {
    viewRef.current?.dispatch({ effects: wrapCompartment.reconfigure(wrapFor(wrap)) });
  }, [wrap]);

  useEffect(() => {
    if (viewRef.current) viewRef.current.contentDOM.spellcheck = spellcheck;
  }, [spellcheck]);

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

  const addItems: AddItem[] = [
    ...(uploadImage
      ? [
          pickMedia
            ? { id: "media", label: "Media", icon: MediaIcon, run: () => openMedia() }
            : {
                id: "image",
                label: "Add image",
                icon: MediaIcon,
                run: () => fileInput.current?.click(),
              },
        ]
      : []),
    ...(uploadAttachment
      ? [
          {
            id: "attach",
            label: "Attach file",
            icon: AttachIcon,
            run: () => (pickMedia ? openMedia(true) : attachmentInput.current?.click()),
          },
        ]
      : []),
    ...(references
      ? [
          {
            id: "reference",
            label: "Reference",
            icon: ReferenceIcon,
            run: () => setPicking(true),
          },
        ]
      : []),
    {
      id: "table",
      label: "Table",
      icon: TableIcon,
      run: (v: EditorView) => insertText(v, "| Column | Column |\n| --- | --- |\n|  |  |\n"),
    },
    {
      id: "divider",
      label: "Divider",
      icon: DividerIcon,
      run: (v: EditorView) => insertText(v, "---\n"),
    },
  ];

  return (
    <div
      className="pe-editor-wrap"
      data-writing-surface={writingSurface ? "true" : undefined}
      data-line-numbers={lineNumbers}
      data-wrap={wrap ? "on" : "off"}
      style={
        {
          "--editor-size": `${size}px`,
          "--editor-family": familyStack(family),
        } as CSSProperties
      }
    >
      {!readOnly && persistentToolbar && (
        <EditorPill
          getView={() => viewRef.current}
          active={active}
          groups={formatGroups}
          add={addItems}
          focus={focusAction}
          settings={
            onPrefsChange
              ? {
                  prefs,
                  fonts: installedFonts,
                  onChange: onPrefsChange,
                }
              : undefined
          }
        />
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
