import { Button, Dialog } from "@pressroom/components";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { explain } from "../sync/offline";
import {
  conflictOf,
  errorText,
  isOffline,
  type Bridge,
  type DraftRef,
  type SchemaFile,
  type SiteFile,
} from "@pressroom/bridge";
import { EntryForm, formDiff } from "@pressroom/forms";
import { MarkdownEditor, Preview } from "@pressroom/editor";
import { useCommands } from "@pressroom/commands";
import { PageHeader } from "../shell/PageHeader";
import { useDirtyGuard } from "../shell/dirty";
import { DeployStatus } from "../content/DeployStatus";
import { librarySource } from "../library/source";
import { Busy, SkelEditor } from "../loading";

const isData = (f: SchemaFile) => f.format === "yaml" || f.format === "toml" || f.format === "json";

export interface FileScreenProps {
  bridge: Bridge;
  siteId: string;
  file: SchemaFile;
  onDirty(dirty: boolean): void;
  /** After a save, publish or discard, so counts refresh. */
  onChanged?(): void;
  /** Goes up after each background sync: an unchanged screen reloads. */
  generation?: number;
  onBusy?(busy: boolean): void;
}

/** Edit a single file (ADR 0021): a page, or a data or config file. Saves go to a draft, like entries. */
export function FileScreen({
  bridge,
  siteId,
  file,
  onDirty,
  onChanged,
  generation = 0,
  onBusy,
}: FileScreenProps) {
  const references = useMemo(() => librarySource(bridge), [bridge]);
  const [doc, setDoc] = useState<SiteFile | null>(null);
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [body, setBody] = useState("");
  const [bodyTouched, setBodyTouched] = useState(false);
  const [editorKey, setEditorKey] = useState(0);
  const [tab, setTab] = useState<"write" | "preview">("write");
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [status, setStatus] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [deployRev, setDeployRev] = useState("");
  // The file changed on the publish branch since the draft began.
  const [diverged, setDiverged] = useState(false);
  const page = !isData(file);

  const load = useCallback(async () => {
    try {
      const d = await bridge.getFile(siteId, file.name);
      setDoc(d);
      setValues(structuredClone(d.fields));
      setBody(d.body);
      setBodyTouched(false);
      setEditorKey((k) => k + 1);
      setError("");
      setStale(false);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, siteId, file.name]);
  useEffect(() => {
    void load();
  }, [load]);

  const diff = useMemo(
    () => (doc ? formDiff(doc.fields, values) : { fields: {}, delete: [] }),
    [doc, values],
  );
  const bodyChanged = page && bodyTouched && !!doc && body !== doc.body;
  const dirty = Object.keys(diff.fields).length > 0 || diff.delete.length > 0 || bodyChanged;
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(() => onBusy?.(busy), [busy, onBusy]);
  useEffect(() => () => onBusy?.(false), [onBusy]);
  // A sync may have changed the file: reload when nothing is unsaved.
  useEffect(() => {
    if (generation > 0 && !dirty && !busy) void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [generation]);

  const draftRef = (): DraftRef | null =>
    doc?.source === "draft" && doc.draft
      ? { name: doc.draft, rev: doc.base, entry: { collection: "", path: doc.path } }
      : null;

  const run = async (what: string, fn: () => Promise<void>, needs = "This") => {
    setBusy(true);
    setError("");
    setStatus("");
    setConfirm(false);
    try {
      await fn();
      onChanged?.();
    } catch (e) {
      const c = conflictOf(e);
      if (c?.kind === "path" && draftRef()) setDiverged(true);
      else {
        setError(isOffline(e) ? explain(e, needs) : `${what}: ${errorText(e)}`);
        setStale(!!c);
      }
    } finally {
      setBusy(false);
    }
  };

  const saved = useRef(false);
  const save = () => {
    if (!doc || !dirty || busy) return Promise.resolve();
    saved.current = false;
    return run("Save failed", async () => {
      const r = await bridge.saveFile(siteId, {
        name: file.name,
        base: doc.base,
        fields: diff.fields,
        delete: diff.delete,
        body: bodyChanged ? body : undefined,
      });
      await load();
      setStatus(r.changed ? "Draft saved" : "Nothing to save");
      saved.current = true;
    });
  };
  useDirtyGuard(`file:${file.name}`, {
    dirty,
    label: file.label || file.name,
    save: async () => {
      if (!dirty) return true;
      await save();
      return saved.current;
    },
  });
  const publish = () => {
    const d = draftRef();
    if (!d || dirty) return;
    void run("Publish failed", async () => {
      const r = await bridge.publish(siteId, d);
      if (r.queued) {
        setStatus("Will publish when you're back online");
        return;
      }
      setDeployRev(r.mainRev);
      await load();
      setStatus("Published");
    });
  };
  const discard = () => {
    const d = draftRef();
    if (!d) return;
    void run(
      "Discard failed",
      async () => {
        await bridge.discardDraft(siteId, d);
        await load();
        setStatus("Draft discarded");
      },
      "Discarding a draft that is on your host",
    );
  };

  useCommands([
    {
      id: "save",
      title: "Save",
      keys: "$mod+s",
      group: "Edit",
      allowInInputs: true,
      run: () => save(),
    },
  ]);

  if (!doc)
    return error ? (
      <p role="alert" className="pr-error">
        {error}
      </p>
    ) : (
      <SkelEditor label="Loading the file" />
    );
  const title = file.label || file.name;
  const onDraft = doc.source === "draft";
  return (
    <section className="pr-entry" aria-label={title}>
      <PageHeader
        title={title}
        info={
          <>
            <span className="pr-badge">
              {onDraft ? "Draft" : doc.exists ? "Published" : "New file"}
            </span>
            {status && (
              <span role="status" className="pr-header-note">
                {status}
              </span>
            )}
            {deployRev && <DeployStatus bridge={bridge} siteId={siteId} rev={deployRev} />}
            {dirty && <span className="pr-header-note pr-header-dirty">Unsaved changes</span>}
          </>
        }
        actions={
          !doc.readOnly && (
            <>
              {onDraft && (
                <button type="button" onClick={() => setConfirm(true)} disabled={busy}>
                  Discard draft
                </button>
              )}
              <button
                type="button"
                className={onDraft ? undefined : "pr-primary"}
                onClick={save}
                disabled={!dirty || busy}
                title="Save draft (⌘S)"
              >
                <Busy busy={!!busy} busyLabel="Saving…" label="Save draft" />
              </button>
              {onDraft && (
                <button
                  type="button"
                  className="pr-primary"
                  onClick={publish}
                  disabled={dirty || busy}
                  title={dirty ? "Save first" : "Publish this draft"}
                >
                  Publish
                </button>
              )}
            </>
          )
        }
      />
      <p className="pr-path">
        {doc.path}
        {file.section ? ` › ${file.section}` : ""}
      </p>
      {error && (
        <div role="alert" className="pr-error">
          <p>{error}</p>
          {stale && (
            <button type="button" onClick={() => void load()}>
              Reload (discards your changes)
            </button>
          )}
        </div>
      )}
      {diverged && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setDiverged(false)}
          title={`${doc.path} changed on the published site`}
          description="It changed since this draft began. Keep your draft (publishing it replaces those changes), or discard it to start again from the published file."
          actions={
            <>
              <Button onPress={() => setDiverged(false)}>Cancel</Button>
              <Button
                variant="danger"
                disabled={busy}
                onPress={() => {
                  setDiverged(false);
                  discard();
                }}
              >
                Discard my draft
              </Button>
              <Button
                variant="primary"
                disabled={busy}
                onPress={() => {
                  const d = draftRef();
                  if (!d) return;
                  setDiverged(false);
                  void run("Keep draft failed", async () => {
                    await bridge.restartDraft(siteId, d, doc.mainRev);
                    await load();
                    setStatus("Your draft is kept; publish it now");
                  });
                }}
              >
                Keep my draft
              </Button>
            </>
          }
        />
      )}
      {confirm && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setConfirm(false)}
          title="Discard this draft?"
          description="Its changes are deleted for every device."
          actions={
            <>
              <Button onPress={() => setConfirm(false)}>Cancel</Button>
              <Button variant="danger" onPress={discard}>
                Discard draft
              </Button>
            </>
          }
        />
      )}
      {doc.readOnly && (
        <p className="pr-warning">{doc.why || "This file can be read here but not edited."}</p>
      )}
      {!doc.exists && (
        <p className="pr-muted">The site doesn't have {doc.path} yet: saving creates it.</p>
      )}
      {doc.notes?.map((n) => (
        <p key={n} className="pr-muted">
          {n}
        </p>
      ))}
      {file.fields.length === 0 && (
        <p className="pr-muted">No fields to edit were found in this file.</p>
      )}
      <EntryForm
        fields={file.fields}
        values={values}
        keys={doc.keys}
        readOnly={doc.readOnly}
        onChange={setValues}
        hidden={[]}
      />
      {page && (
        <>
          <div className="pr-tabs" role="group" aria-label="Body view">
            <button type="button" aria-pressed={tab === "write"} onClick={() => setTab("write")}>
              Write
            </button>
            <button
              type="button"
              aria-pressed={tab === "preview"}
              onClick={() => setTab("preview")}
            >
              Preview
            </button>
          </div>
          <div className={`pr-body pr-body-${tab}`}>
            <MarkdownEditor
              key={editorKey}
              value={doc.body}
              readOnly={doc.readOnly}
              references={references}
              onChange={(v) => {
                setBody(doc.body.includes("\r\n") ? v.replace(/\r?\n/g, "\r\n") : v);
                setBodyTouched(true);
              }}
            />
            <Preview source={body} onLink={(url) => void bridge.openUrl(url).catch(() => {})} />
          </div>
        </>
      )}
    </section>
  );
}
