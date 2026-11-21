import { useEffect, useRef, useState } from "react";
import {
  errorText,
  type Bridge,
  type Collection,
  type Schema,
  type SiteSummary,
} from "@pressroom/bridge";

const GENERATORS: Record<string, string> = {
  hugo: "Hugo",
  zola: "Zola",
  jekyll: "Jekyll",
  astro: "Astro",
  eleventy: "Eleventy",
};

interface Found {
  feed: string;
  schema: Schema;
  counts: Record<string, number | undefined>;
}

export interface FoundStepProps {
  bridge: Bridge;
  site: SiteSummary;
  onOpen(): void;
  /** Wrong folder: remove this site again and choose another. */
  onChooseFolder(): void;
}

/** What the core found in the copy, to confirm before opening the site. Nothing here is final: Settings changes it. */
export function FoundStep({ bridge, site, onOpen, onChooseFolder }: FoundStepProps) {
  const [found, setFound] = useState<Found | null>(null);
  const [error, setError] = useState("");
  const head = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    let live = true;
    (async () => {
      try {
        const schema = await bridge.getSchema(site.id);
        const counts: Found["counts"] = {};
        // The feed is a bonus: not finding one is not an error.
        const feed = await bridge.getFeed(site.id).then(
          (f) =>
            f.kind === "builtin" || f.kind === "app" || f.kind === "custom"
              ? f.feedPath || "feed"
              : "",
          () => "",
        );
        await Promise.all(
          schema.collections.map(async (c) => {
            try {
              counts[c.name] = (await bridge.listEntries(site.id, c.name)).entries.length;
            } catch {
              counts[c.name] = undefined;
            }
          }),
        );
        if (live) setFound({ feed, schema, counts });
      } catch (e) {
        if (live) setError(errorText(e));
      }
    })();
    return () => {
      live = false;
    };
  }, [bridge, site.id]);
  useEffect(() => head.current?.focus(), [found, error]);

  if (error) {
    return (
      <section className="as-step" aria-labelledby="as-found-title">
        <h1 id="as-found-title" ref={head} tabIndex={-1} className="as-focus">
          {site.name} is ready
        </h1>
        <p role="alert" className="as-fail">
          We couldn't read the site's setup: {error}. You can still open it and set it up in
          Settings.
        </p>
        <div className="as-actions">
          <button type="button" className="pr-primary" onClick={onOpen}>
            Open {site.name} <kbd>↵</kbd>
          </button>
        </div>
      </section>
    );
  }
  if (!found)
    return (
      <p className="pr-status as-step" role="status">
        <span className="as-bar" aria-hidden="true" />
        Looking through {site.name}…
      </p>
    );

  const { schema, counts, feed } = found;
  const gen = schema.generator
    ? (GENERATORS[schema.generator.toLowerCase()] ?? schema.generator)
    : "";
  const cols = schema.collections;
  const media = schema.media?.[0];
  const nothing = !gen && cols.length === 0;
  const label = (c: Collection) => c.label || c.name;
  return (
    <section className="as-step" aria-labelledby="as-found-title">
      {nothing ? (
        <>
          <h1 id="as-found-title" ref={head} tabIndex={-1} className="as-focus">
            We couldn't tell what kind of site this is
          </h1>
          <p>
            No Hugo, Zola, Jekyll, Astro or Eleventy config was found, and no folders of Markdown
            files. You can set it up yourself.
          </p>
          <p className="as-foot">
            Wrong folder? Sites in a repository with several projects need the folder set when
            adding.
          </p>
          <div className="as-actions as-split">
            <button type="button" onClick={onChooseFolder}>
              Choose a folder
            </button>
            <button type="button" className="pr-primary" onClick={onOpen}>
              Start with a blank setup
            </button>
          </div>
        </>
      ) : (
        <>
          <p className="as-kicker">{site.name} is ready</p>
          <h1 id="as-found-title" ref={head} tabIndex={-1} className="as-focus">
            Here's what we found
          </h1>
          <p>
            {gen ? `${gen} site, ` : ""}
            {cols.length} {cols.length === 1 ? "collection" : "collections"}
            {cols.length > 0 && ` (${cols.map(label).join(", ")})`}
            {media ? `, images in ${media.input || media.storage}` : ""}.
          </p>
          <div className="as-found">
            {cols.length > 0 && (
              <>
                <h2>Collections</h2>
                <ul aria-label="Collections">
                  {cols.map((c) => (
                    <li key={c.name}>
                      <strong>{label(c)}</strong>
                      <code>{c.path}</code>
                      <span>{counts[c.name] ?? ""}</span>
                    </li>
                  ))}
                </ul>
              </>
            )}
            {(media || feed) && (
              <>
                <h2>Media and feed</h2>
                <ul aria-label="Media and feed">
                  {media && (
                    <li>
                      <strong>Images</strong>
                      <code>{media.input || "object storage"}</code>
                    </li>
                  )}
                  {feed && (
                    <li>
                      <strong>RSS feed</strong>
                      <code>{feed}</code>
                    </li>
                  )}
                </ul>
              </>
            )}
          </div>
          <p className="as-foot">You can change any of this later in Settings › Collections.</p>
          <div className="as-actions">
            <button type="button" className="pr-primary" onClick={onOpen}>
              Open {site.name} <kbd>↵</kbd>
            </button>
          </div>
        </>
      )}
    </section>
  );
}
