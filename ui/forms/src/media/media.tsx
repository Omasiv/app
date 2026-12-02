import { createContext, useContext, useEffect, useId, useRef, useState } from "react";
import type { Field } from "@omasiv/bridge";

/** How the form adds and shows images. Without it, image fields are plain text. */
export interface MediaHooks {
  /** Stores the file (in the named media target; absent = the default) and resolves with the URL to put in the field. Rejects with a message to show. */
  upload(file: File, media?: string, attachment?: boolean): Promise<string>;
  /** A URL the app can display for src (e.g. a data: URL); undefined if it cannot. */
  resolve(src: string): Promise<string | undefined>;
  /** Opens the site's media library (only the named target when given). Resolves with the URL to put in the field, "upload" when the person asked for the computer's file picker instead, or undefined when they closed it. */
  pick(media?: string): Promise<string | "upload" | undefined>;
}

export const MediaContext = createContext<MediaHooks | null>(null);

const external = (s: string) => /^(https?:)?\/\//i.test(s) || s.startsWith("data:");

/** Shows src through the media hooks; external URLs load directly. */
export function useResolved(src: string): string | undefined {
  const media = useContext(MediaContext);
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    let live = true;
    setUrl(undefined);
    if (!src) return;
    if (external(src)) {
      setUrl(src);
      return;
    }
    media?.resolve(src).then(
      (u) => live && setUrl(u),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [src, media]);
  return url;
}

export function ImageField({
  field,
  value,
  readOnly,
  onChange,
}: {
  field: Field;
  value: unknown;
  readOnly: boolean;
  onChange(v: unknown): void;
}) {
  const id = useId();
  const media = useContext(MediaContext);
  const src = typeof value === "string" ? value : "";
  const shown = useResolved(src);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const input = useRef<HTMLInputElement>(null);
  const label = field.label || field.name;

  const choose = async (file: File | undefined) => {
    if (!file || !media) return;
    setBusy(true);
    setError("");
    try {
      onChange(await media.upload(file, field.media));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
      if (input.current) input.current.value = "";
    }
  };

  const open = async () => {
    if (!media) return;
    setError("");
    try {
      const picked = await media.pick(field.media);
      if (picked === "upload") input.current?.click();
      else if (picked) onChange(picked);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  return (
    <div className="pf-field pf-image">
      <label htmlFor={id}>
        {label}
        {field.required && (
          <span className="pf-req" aria-hidden="true">
            {" "}
            *
          </span>
        )}
      </label>
      {shown && <img className="pf-thumb" src={shown} alt={`${label} preview`} />}
      <input
        type="text"
        id={id}
        disabled={readOnly}
        value={src}
        onChange={(e) =>
          onChange(e.target.value === "" && value === undefined ? undefined : e.target.value)
        }
      />
      {media && !readOnly && (
        <span className="pf-image-actions">
          <input
            ref={input}
            type="file"
            accept="image/*"
            aria-label={`Choose image for ${label}`}
            className="pf-visually-hidden"
            onChange={(e) => void choose(e.target.files?.[0])}
          />
          <button type="button" disabled={busy} onClick={() => void open()}>
            {busy ? "Uploading…" : "Choose image…"}
          </button>
          {src && (
            <button type="button" disabled={busy} onClick={() => onChange(undefined)}>
              Remove
            </button>
          )}
        </span>
      )}
      {error && (
        <span role="alert" className="pf-error">
          {error}
        </span>
      )}
    </div>
  );
}
