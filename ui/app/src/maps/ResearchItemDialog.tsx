import { useEffect, useRef, useState } from "react";
import { ActionBar, Button, Dialog, Notice } from "@omasiv/components";
import { errorText, type Bridge, type Highlight } from "@omasiv/bridge";
import type { Screen } from "../shell/nav";
import { collectionFor, parseEntryKey, PLAN_WORDS, type PlanResearchItem } from "./planDraft";
import { isWebUrl } from "./mapOps";

export interface ResearchItemDialogProps {
  bridge: Bridge;
  /** The research item to read, or null when the dialog is closed. */
  item: PlanResearchItem | null;
  onClose(): void;
  /** Opens the item's own screen (the Library, notes or the entry). Not offered for links. */
  onOpenPage?(screen: Screen): void;
  /** Inserts a quote (Markdown) into the entry being written. Omitted where nothing can take it. */
  onInsertQuote?(markdown: string): void;
}

/** What an item's own file holds: a note's body, a saved item's copy and highlights. */
interface ItemText {
  body: string;
  copy: string;
  highlights: Highlight[];
}

const NO_TEXT: ItemText = { body: "", copy: "", highlights: [] };

/** Notes, entries and saved items keep their text in files, so it is read when the dialog opens. */
function hasFile(item: PlanResearchItem): boolean {
  return (
    item.key.startsWith("note:") || item.key.startsWith("entry:") || item.key.startsWith("saved:")
  );
}

async function readText(bridge: Bridge, item: PlanResearchItem): Promise<ItemText> {
  const id = item.key.slice(item.key.indexOf(":") + 1);
  if (item.key.startsWith("note:")) {
    return { ...NO_TEXT, body: (await bridge.getNote(id)).body };
  }
  if (item.key.startsWith("saved:")) {
    const saved = await bridge.getSaved(id);
    return { ...NO_TEXT, copy: saved.copyText, highlights: saved.highlightList };
  }
  const parts = parseEntryKey(item.key);
  if (!parts) throw new Error(PLAN_WORDS.openFailed);
  const schema = await bridge.getSchema(parts.siteId);
  const c = collectionFor(parts.path, schema.collections);
  if (!c) throw new Error(PLAN_WORDS.openFailed);
  const entry = await bridge.getEntry(parts.siteId, { collection: c.name, path: parts.path });
  return { ...NO_TEXT, body: entry.body };
}

/** The screen an item's page is on. Links have no screen: they open in the browser. */
async function pageOf(bridge: Bridge, item: PlanResearchItem): Promise<Screen> {
  const id = item.key.slice(item.key.indexOf(":") + 1);
  if (item.key.startsWith("note:")) return { kind: "library-notes", noteId: id };
  if (item.key.startsWith("saved:")) return { kind: "library", item: id };
  const parts = parseEntryKey(item.key);
  const schema = parts ? await bridge.getSchema(parts.siteId) : null;
  const c = parts && schema ? collectionFor(parts.path, schema.collections) : undefined;
  if (!parts || !c) throw new Error(PLAN_WORDS.openFailed);
  return { kind: "entry", siteId: parts.siteId, ref: { collection: c.name, path: parts.path } };
}

/**
 * A quote as Markdown: the text as a blockquote, with its source under it. The editor starts a
 * quote on its own paragraph, so no leading blank line is needed.
 */
export function quoteMarkdown(text: string, source: { title: string; url?: string }): string {
  const lines = text
    .trim()
    .split("\n")
    .map((line) => (line.trim() ? `> ${line.trim()}` : ">"));
  const cite = source.url ? `[${source.title}](${source.url})` : source.title;
  return `${lines.join("\n")}\n>\n> — ${cite}\n`;
}

/** A link on its own as a quote: the title, linked to where it goes. */
export function linkQuoteMarkdown(title: string, url: string): string {
  return `> [${title}](${url})\n`;
}

/** The label of the item's page button, named for what the item is. */
function pageLabel(item: PlanResearchItem): string {
  if (item.key.startsWith("note:")) return PLAN_WORDS.openNotePage;
  if (item.key.startsWith("saved:")) return PLAN_WORDS.openLibraryPage;
  if (item.key.startsWith("entry:")) return PLAN_WORDS.openEntryPage;
  return PLAN_WORDS.openLinkAction;
}

/**
 * Reads a research item without leaving the writing: a note's text, a saved item's note, copy and
 * highlights, an entry's text, or a link's address. Text can be quoted into the entry being written.
 */
export function ResearchItemDialog({
  bridge,
  item,
  onClose,
  onOpenPage,
  onInsertQuote,
}: ResearchItemDialogProps) {
  return (
    <Dialog
      open={item !== null}
      onOpenChange={(o) => !o && onClose()}
      title={item?.title ?? ""}
      description={item?.label}
      width={560}
    >
      {item && (
        <ItemBody
          key={item.key}
          bridge={bridge}
          item={item}
          onClose={onClose}
          onOpenPage={onOpenPage}
          onInsertQuote={onInsertQuote}
        />
      )}
    </Dialog>
  );
}

/** The text picked in the card, and where its toolbar sits in the card. */
interface Picked {
  text: string;
  x: number;
  y: number;
}

function ItemBody({
  bridge,
  item,
  onClose,
  onOpenPage,
  onInsertQuote,
}: {
  bridge: Bridge;
  item: PlanResearchItem;
  onClose(): void;
  onOpenPage?(screen: Screen): void;
  onInsertQuote?(markdown: string): void;
}) {
  const [text, setText] = useState<ItemText | null>(null);
  const [error, setError] = useState("");
  const [picked, setPicked] = useState<Picked | null>(null);
  const cardRef = useRef<HTMLDivElement | null>(null);
  const source = { title: item.title, url: item.url };
  const isSaved = item.key.startsWith("saved:");
  const isLink = item.key.startsWith("url:");
  const isEntry = item.key.startsWith("entry:");
  const canQuote = !!onInsertQuote && !isEntry && !isLink;
  const shown = text ?? NO_TEXT;
  const bodyText = isSaved ? shown.copy : shown.body;
  const waiting = hasFile(item) && !text && !error;

  useEffect(() => {
    if (!hasFile(item)) return;
    let live = true;
    readText(bridge, item).then(
      (t) => live && setText(t),
      (e: unknown) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, item]);

  // Read the selection when the pointer or keys let go, as the Library does: the toolbar
  // appears once picking is finished, not while the text is still being selected.
  const readSelection = () => {
    const box = cardRef.current;
    const sel = window.getSelection();
    if (!box || !sel || sel.rangeCount === 0 || sel.isCollapsed) return setPicked(null);
    const range = sel.getRangeAt(0);
    const selected = sel.toString().trim();
    if (!selected || !box.contains(range.commonAncestorContainer)) return setPicked(null);
    const r = range.getBoundingClientRect();
    const b = box.getBoundingClientRect();
    setPicked({
      text: selected,
      x: Math.max(0, r.left - b.left),
      y: Math.max(0, r.top - b.top - 40),
    });
  };

  const insert = (markdown: string) => {
    onInsertQuote?.(markdown);
    onClose();
  };

  const openPage = async () => {
    if (isLink) {
      // Only web addresses leave the app; a link to anything else is not opened.
      if (item.url && isWebUrl(item.url)) await bridge.openUrl(item.url);
      return;
    }
    try {
      const screen = await pageOf(bridge, item);
      onClose();
      onOpenPage?.(screen);
    } catch (e) {
      setError(errorText(e));
    }
  };

  return (
    <div className="pr-map-form">
      {item.url && <p className="pr-research-address">{item.url}</p>}
      {item.note && (
        <div className="pr-research-section">
          <p className="pr-research-label">{PLAN_WORDS.mapNoteLabel}</p>
          <p className="pr-research-body">{item.note}</p>
        </div>
      )}
      {error && <Notice kind="error">{error}</Notice>}
      {waiting && <p className="pr-status">{PLAN_WORDS.loadingItem}</p>}
      {!waiting && bodyText && (
        <div className="pr-research-section">
          {isSaved && <p className="pr-research-label">{PLAN_WORDS.savedCopyLabel}</p>}
          <div
            ref={cardRef}
            className="pr-research-card"
            onMouseUp={readSelection}
            onKeyUp={readSelection}
          >
            <div className="pr-research-body">{bodyText}</div>
            {canQuote && picked && (
              // Pressing a button keeps the text selected (no mousedown focus change).
              <div onMouseDown={(e) => e.preventDefault()}>
                <ActionBar label={PLAN_WORDS.selectionLabel} at={{ x: picked.x, y: picked.y }}>
                  <Button
                    size="small"
                    variant="primary"
                    onPress={() => insert(quoteMarkdown(picked.text, source))}
                  >
                    {PLAN_WORDS.quoteSelection}
                  </Button>
                </ActionBar>
              </div>
            )}
          </div>
        </div>
      )}
      {!waiting && isSaved && shown.highlights.length > 0 && (
        <div className="pr-research-section">
          <p className="pr-research-label">{PLAN_WORDS.highlightsLabel}</p>
          {shown.highlights.map((h, i) => (
            <div key={`${i}-${h.added}`} className="pr-research-highlight">
              <p className="pr-research-body">{h.text}</p>
              {h.note && <p className="pr-muted">{h.note}</p>}
              {onInsertQuote && (
                <Button size="small" onPress={() => insert(quoteMarkdown(h.text, source))}>
                  {PLAN_WORDS.insertQuote}
                </Button>
              )}
            </div>
          ))}
        </div>
      )}
      {!waiting && !error && !bodyText && !item.note && !isLink && (
        <p className="pr-muted">{PLAN_WORDS.itemNoText}</p>
      )}
      <div className="pr-map-actions pr-research-foot">
        <Button onPress={() => void openPage()}>{pageLabel(item)}</Button>
        {(isSaved || isLink) && item.url && onInsertQuote && (
          <Button onPress={() => insert(linkQuoteMarkdown(item.title, item.url ?? ""))}>
            {PLAN_WORDS.insertLinkQuote}
          </Button>
        )}
      </div>
    </div>
  );
}
