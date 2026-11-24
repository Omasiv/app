import { Notice } from "@pressroom/components";
import { useEffect, useState } from "react";
import { errorText, isOffline, type Bridge, type ReadableArticle } from "@pressroom/bridge";
import { Preview } from "@pressroom/editor";
import { Icon } from "./icons";
import { Spinner } from "../loading";

/**
 * The original page, read in the app: the core fetches it and keeps its main content, so it works
 * for sites that refuse to be shown inside another app. The browser is one click away.
 */
export function OriginalPage({
  bridge,
  url,
  onLink,
}: {
  bridge: Bridge;
  url: string;
  onLink(url: string): void;
}) {
  const [page, setPage] = useState<ReadableArticle | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    bridge.readArticle(url).then(
      (a) => live && setPage(a),
      (e) =>
        live &&
        setError(
          isOffline(e)
            ? "Reading the original page needs a connection."
            : `This page couldn't be read here: ${errorText(e)}`,
        ),
    );
    return () => {
      live = false;
    };
  }, [bridge, url]);

  return (
    <div className="rd-ascroll rd-orig" aria-label="Original page">
      {error ? (
        <div className="rd-center">
          <p role="alert">{error}</p>
          <button type="button" className="ctl-cta" onClick={() => onLink(url)}>
            <Icon name="open" /> Open in your browser
          </button>
        </div>
      ) : !page ? (
        <Notice kind="info">
          <Spinner /> Reading {hostOf(url)}…
        </Notice>
      ) : (
        <>
          <header className="rd-ahead">
            <div className="rd-orig-src">
              {page.site || hostOf(page.url)}
              {page.byline && <> · {page.byline}</>}
            </div>
            {page.title && <h1>{page.title}</h1>}
          </header>
          <div className="rd-body">
            {page.markdown.trim() ? (
              <Preview source={page.markdown} onLink={onLink} />
            ) : (
              <p>This page has no article text to show here. Open it in your browser.</p>
            )}
          </div>
        </>
      )}
    </div>
  );
}

const hostOf = (u: string) => {
  try {
    return new URL(u).hostname.replace(/^www\./, "");
  } catch {
    return u;
  }
};
