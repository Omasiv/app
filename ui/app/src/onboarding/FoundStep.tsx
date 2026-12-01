import { useCommands } from "@omasiv/commands";
import { Button, Kbd, Notice } from "@omasiv/components";
import { useEffect, useRef, useState } from "react";
import {
  errorText,
  type Bridge,
  type Collection,
  type Schema,
  type SiteSummary,
} from "@omasiv/bridge";
import { StepActions } from "./StepActions";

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
  // Enter opens the site, as the hint on the button says, once the result or the error is shown.
  useCommands([
    {
      id: "onboarding.found.open",
      title: `Open ${site.name}`,
      keys: "Enter",
      palette: false,
      enabled: Boolean(found || error),
      run: onOpen,
    },
  ]);

  if (error) {
    return (
      <section className="as-step" aria-labelledby="as-found-title">
        <h1 id="as-found-title" ref={head} tabIndex={-1} className="as-focus">
          {site.name} is ready
        </h1>
        <Notice kind="error">
          We couldn't read the site's setup: {error}. You can still open it and set it up in
          Settings.
        </Notice>
        <StepActions>
          <Button variant="primary" onPress={onOpen}>
            Open {site.name} <Kbd>↵</Kbd>
          </Button>
        </StepActions>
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
          <StepActions className="as-split">
            <Button onPress={onChooseFolder}>Choose a folder</Button>
            <Button variant="primary" onPress={onOpen}>
              Start with a blank setup
            </Button>
          </StepActions>
        </>
      ) : (
        <>
          <h1 id="as-found-title" ref={head} tabIndex={-1} className="as-focus">
            {site.name} is ready
          </h1>
          <p>Here's what we found{gen ? `: a ${gen} site` : ""}.</p>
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
          <StepActions>
            <Button variant="primary" onPress={onOpen}>
              Open {site.name} <Kbd>↵</Kbd>
            </Button>
          </StepActions>
        </>
      )}
    </section>
  );
}
