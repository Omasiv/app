import {
  Button,
  CheckIcon,
  CloseIcon,
  Dialog,
  IconButton,
  Notice,
  OrderedList,
  RowButton,
  Select,
  TextField,
} from "@omasiv/components";
import { useContext, useState } from "react";
import { useCommands } from "@omasiv/commands";
import { PageHeader } from "../shell/PageHeader";
import { EditorContext, useHeaderEditor } from "./headerSave";
import type { Bridge, Collection, CollectionEdit, Format } from "@omasiv/bridge";
import { COLLECTION_ICONS, collectionIcon } from "../shell/collectionIcon";
import { listColumns } from "../content/list/query";
import { CollectionLinks } from "./CollectionLinks";
import { linkedFrom } from "./collectionRefs";
import { FieldsEditor, FORMATS, IconPicker, hasToken, keyOf, listableField } from "./Collections";

export interface CollectionPageProps {
  entry: CollectionEdit;
  index: number;
  isNew: boolean;
  /** The schema's copy of this collection, for the folder-changed check. */
  original: Collection | undefined;
  media: string[];
  collections: string[];
  /** The saved collections, for the links to this one. */
  saved: Collection[];
  bridge: Bridge;
  focusUrl: boolean;
  dirty: boolean;
  onChange(c: Collection): void;
  /** Resolves false when validation or the save failed; the page stays open. */
  onDone(): Promise<boolean>;
  /** Collections reverts to the snapshot. */
  onCancel(): void;
}

/** One collection's editor as a full page: header with Cancel and Done, then Details, List page and Fields. */
export function CollectionPage({
  entry,
  isNew,
  original,
  media,
  collections,
  saved,
  bridge,
  focusUrl,
  onChange,
  onDone,
  onCancel,
}: CollectionPageProps) {
  const c = entry.collection;
  const id = keyOf(entry);
  const [confirming, setConfirming] = useState(false);
  const unsaved = isNew || JSON.stringify(c) !== JSON.stringify(original);
  // The page has no Escape handler: the Dialog closes itself, and Escape otherwise does nothing here.
  useCommands([
    {
      id: "collection.done",
      title: "Save collections",
      keys: "$mod+s",
      group: "Edit",
      allowInInputs: true,
      // Saving behind the discard dialog would keep the edits the user is about to throw away.
      run: () => {
        if (!confirming) void onDone();
      },
    },
  ]);
  const renamed = !!entry.was && c.name !== entry.was;
  const links = renamed ? linkedFrom(entry.was!, saved) : [];
  const moved = !!entry.was && c.path !== original?.path;
  // The settings header shows the editor's title, Cancel and Done while it is open.
  const title = isNew ? "New collection" : `Edit ${c.label || c.name}`;
  const subtitle = isNew ? "A folder of entries with the same fields" : c.path;
  const doneLabel = isNew ? "Add collection" : "Done";
  const cancel = () => (unsaved ? setConfirming(true) : onCancel());
  const done = () => void onDone();
  useHeaderEditor({ title, subtitle, doneLabel, back: done, cancel, done });
  const inShell = useContext(EditorContext) !== null;
  return (
    <div className="cp-page">
      {!inShell && (
        <header>
          <PageHeader
            title={title}
            info={
              <>
                <Button variant="ghost" size="small" onPress={done}>
                  Collections
                </Button>
                <span className={isNew ? "ss-hint" : "ss-mono"}>{subtitle}</span>
              </>
            }
            actions={
              <>
                <IconButton label="Cancel" size="pill" tone="filled" onPress={cancel}>
                  <CloseIcon size={16} />
                </IconButton>
                <IconButton label={doneLabel} size="pill" tone="primary" onPress={done}>
                  <CheckIcon size={16} />
                </IconButton>
              </>
            }
          />
        </header>
      )}
      <Dialog
        open={confirming}
        onOpenChange={setConfirming}
        alert
        focusAction="first"
        title={`Discard changes to ${c.label || c.name || "this collection"}?`}
        actions={
          <>
            <Button onPress={() => setConfirming(false)}>Keep editing</Button>
            <Button
              variant="primary"
              onPress={() => {
                setConfirming(false);
                onCancel();
              }}
            >
              Discard
            </Button>
          </>
        }
      >
        Your edits to this collection will be lost.
      </Dialog>
      <div className="ss-panel-body" aria-label={`Collection ${c.name || "(new)"}`} role="group">
        <section className="ss-sec" aria-label="Details">
          <h3 className="ss-sec-title">Details</h3>
          <div className="ss-grid2">
            <div className="ss-icon-label">
              <div className="ss-icon-slot">
                <IconPicker
                  value={COLLECTION_ICONS.find((n) => n === c.icon)}
                  auto={collectionIcon({ ...c, icon: undefined })}
                  onChange={(icon) => onChange({ ...c, icon })}
                />
              </div>
              <TextField
                label="Label"
                value={c.label ?? ""}
                onChange={(v) => onChange({ ...c, label: v || undefined })}
              />
            </div>
            <TextField
              label="Name"
              value={c.name}
              onChange={(v) => onChange({ ...c, name: v })}
              input={{ spellCheck: false }}
            />
            <TextField
              label="Folder"
              changed={moved}
              value={c.path}
              onChange={(v) => onChange({ ...c, path: v })}
              placeholder="content/posts"
              input={{ spellCheck: false }}
            />
            <TextField
              label="New file names"
              help={hasToken(c.filename) ? undefined : "Needs a token like {slug}"}
              value={c.filename}
              onChange={(v) => onChange({ ...c, filename: v })}
              placeholder="{slug}.md"
              input={{ spellCheck: false, "aria-invalid": !hasToken(c.filename) || undefined }}
            />
            <div className="ss-cell">
              <TextField
                label="Page address"
                value={c.url ?? ""}
                onChange={(v) => onChange({ ...c, url: v || undefined })}
                placeholder={c.urlGuess ? "Not set" : "/posts/{slug}/"}
                input={{ autoFocus: focusUrl, spellCheck: false }}
              />
              {!c.url && c.urlGuess && (
                <div className="ss-guess-menu">
                  <RowButton
                    appearance="suggestion"
                    title="Use this address"
                    // Pressed before the field loses focus, which would close the menu and swallow the click.
                    onMouseDown={(ev) => {
                      ev.preventDefault();
                      onChange({ ...c, url: c.urlGuess });
                    }}
                    onPress={() => onChange({ ...c, url: c.urlGuess })}
                  >
                    <small>Guessed from the folder</small>
                    <span className="ss-guess-row">
                      <code>{c.urlGuess}</code>
                      <span>Use it</span>
                    </span>
                  </RowButton>
                </div>
              )}
            </div>
            <Select
              label="Format"
              fill
              value={c.format}
              onChange={(picked) => onChange({ ...c, format: picked as Format })}
            >
              {FORMATS.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.label}
                </option>
              ))}
              {!FORMATS.some((f) => f.id === c.format) && (
                <option value={c.format}>{c.format}</option>
              )}
            </Select>
          </div>
          {links.length > 0 && (
            <div className="ss-pad">
              <Notice kind="warn">
                {entry.was} is linked from these fields. They keep the old name until you change
                them, and Health will report them.
                <CollectionLinks links={links} collections={saved} self={entry.was!} />
              </Notice>
            </div>
          )}
          {entry.was && (entry.was !== c.name || moved) && (
            <div className="ss-pad">
              <Notice kind="warn">
                Renaming or moving a collection doesn't move its files; move them in the repository
                yourself.
              </Notice>
            </div>
          )}
        </section>
        <section className="ss-sec" aria-label="List page">
          <h3 className="ss-sec-title">List page</h3>
          <div className="ss-grid2">
            <div className="ss-list-cols">
              <span className="ss-listed-head">Columns in the entry list</span>
              <OrderedList
                label="Columns in the entry list"
                items={listColumns(c).map((n) => ({
                  id: n,
                  label: c.fields.find((f) => f.name === n)?.label || n,
                }))}
                minItems={1}
                onReorder={(from, to) => {
                  const names = [...listColumns(c)];
                  const [m] = names.splice(from, 1);
                  names.splice(to, 0, m);
                  onChange({ ...c, view: { ...c.view, fields: names } });
                }}
                onRemove={(name) =>
                  onChange({
                    ...c,
                    view: { ...c.view, fields: listColumns(c).filter((n) => n !== name) },
                  })
                }
              />
              <Select
                label="Add a column"
                value=""
                onChange={(name) =>
                  name && onChange({ ...c, view: { ...c.view, fields: [...listColumns(c), name] } })
                }
              >
                <option value="">Choose a field…</option>
                {c.fields
                  .filter(
                    (f) =>
                      f.name &&
                      f.name !== "title" &&
                      listableField(f) &&
                      !listColumns(c).includes(f.name),
                  )
                  .map((f) => (
                    <option key={f.name} value={f.name}>
                      {f.label || f.name}
                    </option>
                  ))}
              </Select>
            </div>
          </div>
        </section>
        <section className="ss-sec" aria-label="Fields">
          <h3 className="ss-sec-title">Fields</h3>
          <FieldsEditor
            bridge={bridge}
            fields={c.fields}
            media={media}
            collections={collections}
            path={`c${id}`}
            onChange={(fields) => onChange({ ...c, fields })}
          />
          <p className="ss-hint">
            A markdown field named <code>body</code> is the file's body.
          </p>
        </section>
      </div>
    </div>
  );
}
