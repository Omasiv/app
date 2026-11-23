import { useEffect, useState } from "react";
import type { Bridge, EntryRef, PostImage } from "@pressroom/bridge";

const web = (s: string) => /^https?:\/\//.test(s);

/** One image a post will carry: a URL shows as is; a site file is read through the bridge. */
function Thumb({
  bridge,
  siteId,
  entryRef,
  image,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  image: PostImage;
}) {
  const [src, setSrc] = useState(web(image.src) ? image.src : "");
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (web(image.src) || image.problem) return;
    let live = true;
    bridge.getMedia(siteId, entryRef, image.src).then(
      (m) => live && setSrc(`data:${m.mime};base64,${m.data}`),
      () => live && setFailed(true),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entryRef, image.src, image.problem]);
  const name = image.src.split("/").pop() ?? image.src;
  return (
    <li className={`pp-thumb${image.problem ? " bad" : ""}`} title={image.problem || name}>
      {src && !failed && !image.problem ? (
        <img src={src} alt={image.alt ?? ""} onError={() => setFailed(true)} />
      ) : (
        <span className="pp-thumb-ph" aria-hidden="true">
          {image.problem ? "!" : "…"}
        </span>
      )}
      <span className={`pp-alt${image.alt ? "" : " none"}`}>
        {image.problem ? "Left out" : image.alt ? "ALT" : "No alt"}
      </span>
    </li>
  );
}

/** The images a post will carry, as thumbnails, with what is wrong with any of them. */
export function PostImages({
  bridge,
  siteId,
  entryRef,
  images,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  images: PostImage[];
}) {
  const problems = images.filter((i) => i.problem);
  const noAlt = images.filter((i) => !i.problem && !i.alt).length;
  return (
    <div className="pp-images">
      <ul aria-label="Images">
        {images.map((im) => (
          <Thumb key={im.src} bridge={bridge} siteId={siteId} entryRef={entryRef} image={im} />
        ))}
      </ul>
      {problems.map((p) => (
        <p key={p.src} className="pp-warn" role="status">
          ! {p.problem}
        </p>
      ))}
      {noAlt > 0 && (
        <p className="pp-hint">
          {noAlt === 1 ? "1 image has" : `${noAlt} images have`} no alt text. Add it in the entry (
          <code>![what it shows](…)</code>) so people using screen readers know what it shows.
        </p>
      )}
    </div>
  );
}

/** What the link card will look like: the entry's title, description and address. */
export function LinkCardPreview({
  bridge,
  siteId,
  entryRef,
  link,
  title,
  description,
  image,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  link: string;
  title: string;
  description: string;
  image?: string;
}) {
  const [thumb, setThumb] = useState("");
  useEffect(() => {
    if (!image) return;
    let live = true;
    bridge.getMedia(siteId, entryRef, `/${image}`).then(
      (m) => live && setThumb(`data:${m.mime};base64,${m.data}`),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entryRef, image]);
  let host = link;
  try {
    host = new URL(link).host;
  } catch {
    // shown as is
  }
  return (
    <div className="pp-card" aria-label="Link card preview">
      {thumb && <img src={thumb} alt="" />}
      <div className="pp-card-text">
        <span className="pp-card-host">{host}</span>
        <b>{title}</b>
        {description && <span className="pp-card-desc">{description}</span>}
      </div>
    </div>
  );
}
