import { Badge, Button } from "@pressroom/components";
import { Icon } from "./icons";

const host = (url: string) => {
  try {
    return new URL(url).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
};

/**
 * A post that links elsewhere and has a discussion (Lobsters, Tildes): where it links, its tags,
 * and the two ways in: read the article here, or open the discussion in the browser.
 */
export function LinkCard({
  url,
  comments,
  tags,
  votes,
  replies,
  onArticle,
  onDiscussion,
}: {
  url: string;
  comments: string;
  tags: string[];
  /** The score and comment count when the feed says (0 = unknown). */
  votes: number;
  replies: number;
  onArticle(): void;
  onDiscussion(): void;
}) {
  const where = host(url);
  const here = host(comments);
  return (
    <div className="rd-link">
      {where && where !== here && <span className="rd-hn-host">{where}</span>}
      {(votes > 0 || replies > 0) && (
        <div className="rd-hn-stats">
          {votes > 0 && (
            <span>
              <b>{votes}</b> {votes === 1 ? "vote" : "votes"}
            </span>
          )}
          {replies > 0 && (
            <span>
              <b>{replies}</b> {replies === 1 ? "comment" : "comments"}
            </span>
          )}
        </div>
      )}
      {tags.length > 0 && (
        <ul className="rd-link-tags" aria-label="Tags">
          {tags.map((t) => (
            <li key={t}>
              <Badge state="neutral">{t}</Badge>
            </li>
          ))}
        </ul>
      )}
      <div className="rd-hn-go">
        {where !== here && (
          <Button variant="primary" icon={<Icon name="globe" />} onPress={onArticle}>
            Read the article
          </Button>
        )}
        <Button icon={<Icon name="comment" />} onPress={onDiscussion}>
          {`Discussion${here ? ` on ${here}` : ""}`}
        </Button>
      </div>
    </div>
  );
}
