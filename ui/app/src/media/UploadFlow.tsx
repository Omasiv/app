import { Button, Dialog, Notice, Select, TextField, toast } from "@omasiv/components";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  errorText,
  type Bridge,
  type StorageIdentity,
  type Media,
  type MediaItem,
  type MediaRef,
} from "@omasiv/bridge";
import { fileFromBase64, formatSize } from "./mediaFacts";
import { fileToBase64 } from "../content/media";
import { ImageEditor } from "./ImageEditor";

export const isImageFile = (f: File) =>
  f.type.startsWith("image/") || /\.(jpe?g|png|gif|webp|avif|svg|heic)$/i.test(f.name);

export { fileToBase64 as toBase64 } from "../content/media";

export interface UploadOptions {
  media: string;
  folder: string;
}

/** Choose where a batch of files goes: the media source and, for a repository folder, a subfolder. */
export function AddMediaDialog({
  bridge,
  siteId,
  files: given,
  items,
  onCancel,
  onStart,
}: {
  bridge: Bridge;
  siteId: string;
  files: File[];
  items: MediaItem[];
  onCancel(): void;
  onStart(files: File[], options: UploadOptions): void;
}) {
  // The files to add; an image edited here replaces its original in this list.
  const [files, setFiles] = useState<File[]>(given);
  const [originals, setOriginals] = useState<Map<File, File>>(new Map());
  const [editing, setEditing] = useState<number | null>(null);
  // An edit made in the image editor window: the file it is for, and the result when it comes back.
  const windowEditor = bridge.imageEditor;
  const pending = useRef<number | null>(null);
  const applyEdit = (index: number, edited: File) => {
    const old = files[index]!;
    const first = originals.get(old) ?? old;
    setFiles((l) => l.map((x, j) => (j === index ? edited : x)));
    setOriginals((m) => {
      const n = new Map(m);
      n.delete(old);
      n.set(edited, first);
      return n;
    });
  };
  const applyRef = useRef(applyEdit);
  applyRef.current = applyEdit;
  useEffect(
    () =>
      windowEditor?.onResult((result) => {
        if (result.kind !== "used" || !result.edited || pending.current === null) return;
        const index = pending.current;
        pending.current = null;
        const e = result.edited;
        applyRef.current(index, fileFromBase64(e.data, e.name, e.mime));
      }),
    [windowEditor],
  );
  const editFile = (index: number) => {
    const file = files[index];
    if (!file) return;
    if (!windowEditor) {
      setEditing(index);
      return;
    }
    pending.current = index;
    void fileToBase64(file)
      .then((data) =>
        windowEditor.open({ kind: "file", siteId, name: file.name, mime: file.type, data }),
      )
      .catch((e: unknown) =>
        toast({ title: "Could not open the image editor", body: errorText(e), kind: "error" }),
      );
  };
  const [targets, setTargets] = useState<Media[] | null>(null);
  const [error, setError] = useState("");
  const [media, setMedia] = useState("");
  const [folder, setFolder] = useState("");
  useEffect(() => {
    let live = true;
    bridge.getSchema(siteId).then(
      (s) => {
        if (!live) return;
        setTargets(s.media ?? []);
        setMedia(s.media?.[0]?.name ?? "");
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId]);

  const target = targets?.find((t) => t.name === media);
  const folders = useMemo(() => {
    if (!target || target.storage !== "repo") return [];
    const out = new Set<string>();
    for (const i of items) {
      if (i.source !== "repo" || !i.path.startsWith(`${target.input}/`)) continue;
      const dir = i.path
        .slice(target.input.length + 1)
        .split("/")
        .slice(0, -1)
        .join("/");
      if (dir) out.add(dir);
    }
    return [...out].sort();
  }, [items, target]);
  const dir = [target?.input, folder.trim().replace(/^\/|\/$/g, "")].filter(Boolean).join("/");

  return (
    <>
      <Dialog
        open={editing === null}
        width={560}
        onOpenChange={(o) => !o && editing === null && onCancel()}
        title={`Add ${files.length} ${files.length === 1 ? "file" : "files"}`}
      >
        {error && <Notice kind="error">{error}</Notice>}
        {targets && targets.length === 0 && (
          <Notice kind="warn">
            This site has no media source yet. Add one in Settings &gt; Media first.
          </Notice>
        )}
        <ul className="md-files" aria-label="Files to add">
          {files.map((f, i) => {
            const was = originals.get(f);
            return (
              <li key={`${f.name}${i}`}>
                <span>
                  {f.name}
                  {was && <em className="md-edited"> edited</em>}
                </span>
                <small>
                  {was ? `${formatSize(was.size)} → ${formatSize(f.size)}` : formatSize(f.size)}
                </small>
                {isImageFile(f) && f.type !== "image/svg+xml" && !/\.svg$/i.test(f.name) && (
                  <Button variant="link" aria-label={`Edit ${f.name}`} onPress={() => editFile(i)}>
                    Edit
                  </Button>
                )}
                {was && (
                  <Button
                    variant="link"
                    aria-label={`Undo edit of ${f.name}`}
                    onPress={() => {
                      setFiles((l) => l.map((x, j) => (j === i ? was : x)));
                      setOriginals((m) => {
                        const n = new Map(m);
                        n.delete(f);
                        return n;
                      });
                    }}
                  >
                    Undo
                  </Button>
                )}
              </li>
            );
          })}
        </ul>
        {targets && targets.length > 0 && (
          <>
            {
              <label className="md-field">
                Save to
                <Select
                  bare
                  label="Media source"
                  value={media}
                  onChange={(picked) => setMedia(picked)}
                >
                  {targets.map((t) => (
                    <option key={t.name} value={t.name}>
                      {t.name} · {t.storage === "s3" ? "object storage" : t.input}
                    </option>
                  ))}
                </Select>
                {targets.length === 1 && (
                  <small className="md-hint">
                    Only one media source is set up. Add more in Settings &gt; Media.
                  </small>
                )}
              </label>
            }
            {target?.storage === "repo" ? (
              <div className="md-field">
                <TextField
                  label="Folder"
                  input={{ list: "md-folders", spellCheck: false }}
                  value={folder}
                  onChange={setFolder}
                  placeholder="Optional, like 2026/travel"
                />
                <datalist id="md-folders">
                  {folders.map((f) => (
                    <option key={f} value={f} />
                  ))}
                </datalist>
                {folders.length > 0 && (
                  <span className="md-folders" role="group" aria-label="Existing folders">
                    <Button aria-pressed={folder === ""} onPress={() => setFolder("")}>
                      {target.input}
                    </Button>
                    {folders.slice(0, 12).map((f) => (
                      <Button key={f} aria-pressed={folder === f} onPress={() => setFolder(f)}>
                        {f}
                      </Button>
                    ))}
                  </span>
                )}
                <small className="md-hint">
                  Saved in <span className="md-mono">{dir}/</span>.{" "}
                  {files.some(isImageFile) && (
                    <>
                      Large images are resized to {target.maxWidth || 2000}px wide and stripped of
                      location data.
                    </>
                  )}
                </small>
              </div>
            ) : (
              <p className="md-hint">
                Uploaded to the {target?.s3?.bucket} bucket
                {target?.s3?.prefix ? `, in ${target.s3.prefix}` : ""}.
              </p>
            )}
            {target?.storage === "repo" && (
              <p className="md-hint">
                Repository uploads are saved to {`the publish branch`} straight away; they are not
                held in a draft.
              </p>
            )}
          </>
        )}
        <div className="md-dfoot">
          <Button onPress={onCancel}>Cancel</Button>
          <Button
            variant="primary"
            disabled={!target || files.length === 0}
            onPress={() =>
              onStart(files, { media, folder: target?.storage === "repo" ? folder : "" })
            }
          >
            {`Add ${files.length} ${files.length === 1 ? "file" : "files"}`}
          </Button>
        </div>
      </Dialog>
      {editing !== null && files[editing] && (
        <ImageEditor
          bridge={bridge}
          siteId={siteId}
          online
          file={files[editing]}
          onClose={() => setEditing(null)}
          onUse={(edited) => {
            applyEdit(editing, edited);
            setEditing(null);
          }}
        />
      )}
    </>
  );
}

export interface UploadRow {
  options?: UploadOptions;
  id: number;
  file: File;
  state: "waiting" | "working" | "done" | "failed";
  message?: string;
  /** The media source that has no storage chosen on this device. */
  unbound?: string;
  ref?: MediaRef;
}

/** One line per file: waiting, adding, added (with what became of it) or failed (with a retry). */
export function UploadProgress({
  rows,
  identities,
  onRetry,
  onBind,
  onDismiss,
}: {
  rows: UploadRow[];
  identities: StorageIdentity[];
  onRetry(row: UploadRow): void;
  onBind(row: UploadRow, storageId: string): void;
  onDismiss(): void;
}) {
  const [pick, setPick] = useState("");
  const left = rows.filter((r) => r.state === "waiting" || r.state === "working").length;
  const failed = rows.filter((r) => r.state === "failed").length;
  return (
    <div className="md-upr" role="status" aria-label="Adding media">
      <div className="md-uph">
        <b>
          {left > 0
            ? `Adding ${rows.length} ${rows.length === 1 ? "file" : "files"}…`
            : failed > 0
              ? `${rows.length - failed} added, ${failed} failed`
              : `Added ${rows.length} ${rows.length === 1 ? "file" : "files"}`}
        </b>
        {left === 0 && <Button onPress={onDismiss}>Dismiss</Button>}
      </div>
      {rows.map((r) => (
        <div key={r.id} className={`md-upl ${r.state}`}>
          <span className="n">{r.file.name}</span>
          <span className="bar" aria-hidden="true">
            <i />
          </span>
          <span className="s">
            {r.state === "waiting"
              ? "Waiting"
              : r.state === "working"
                ? "Adding…"
                : r.state === "done"
                  ? r.ref?.width && r.ref.height
                    ? `Added · ${r.ref.width}×${r.ref.height}`
                    : "Added"
                  : r.message}
            {r.state === "failed" && !r.unbound && (
              <Button variant="link" onPress={() => onRetry(r)}>
                Retry
              </Button>
            )}
          </span>
          {r.state === "failed" && r.unbound && (
            <span className="md-bindrow">
              <span className="md-bind-picker">
                <Select
                  fill
                  bare
                  label={`Storage for ${r.unbound}`}
                  value={pick}
                  onChange={(picked) => setPick(picked)}
                >
                  <option value="">
                    {identities.length === 0
                      ? "No saved storage. Add one in Settings > Object storage"
                      : "Choose the storage to use"}
                  </option>
                  {identities.map((x) => (
                    <option key={x.id} value={x.id}>
                      {x.label} · {x.endpoint}
                    </option>
                  ))}
                </Select>
              </span>
              <Button disabled={!pick} onPress={() => onBind(r, pick)}>
                Use it and retry
              </Button>
            </span>
          )}
          {r.state === "done" &&
            r.ref?.warnings?.map((w) => (
              <small key={w} className="md-hint w">
                {w}
              </small>
            ))}
        </div>
      ))}
    </div>
  );
}
