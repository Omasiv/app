import { useCallback, useEffect, useState } from "react";
import type { AtprotoIdentity, Bridge, ReactionState, ReplyResult } from "@pressroom/bridge";
import { Icon } from "./icons";
import { Busy } from "../loading";

const MAX = 300;
const AS_KEY = "pressroom.reactAs";
const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

const count = (s: string): number => {
  const Seg = (
    Intl as unknown as { Segmenter?: new () => { segment(s: string): Iterable<unknown> } }
  ).Segmenter;
  return Seg ? [...new Seg().segment(s)].length : [...s].length;
};
const remembered = () => {
  try {
    return localStorage.getItem(AS_KEY) ?? "";
  } catch {
    return "";
  }
};

export interface ReactionsProps {
  bridge: Bridge;
  sourceId: string;
  itemId: string;
  onOpenSettings?(): void;
}

/** Like and Comment on a Bluesky or Standard.site post, as one of your atproto accounts. */
export function Reactions({ bridge, sourceId, itemId, onOpenSettings }: ReactionsProps) {
  const [st, setSt] = useState<ReactionState | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [composing, setComposing] = useState(false);
  const [text, setText] = useState("");
  const [sent, setSent] = useState<ReplyResult | null>(null);
  const [asId, setAsId] = useState(remembered);

  const load = useCallback(
    () => bridge.getReactions(sourceId, itemId).then(setSt, (e) => setError(message(e))),
    [bridge, sourceId, itemId],
  );
  useEffect(() => void load(), [load]);

  if (!st)
    return error ? (
      <p role="alert" className="rd-react-note err">
        {error}
      </p>
    ) : (
      <div className="rd-react" aria-busy="true" />
    );

  const usable = st.identities.filter((x) => x.canReact !== false);
  const me: AtprotoIdentity | undefined = usable.find((x) => x.id === asId) ?? usable[0];
  const run = async (f: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await f();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  };
  const chooseAccount = (id: string) => {
    setAsId(id);
    try {
      localStorage.setItem(AS_KEY, id);
    } catch {
      // A remembered account is a convenience only.
    }
  };
  const allow = (who: AtprotoIdentity) =>
    run(async () => {
      const si = await bridge.startAtprotoSignIn(who.handle);
      await bridge.openUrl(si.authUrl);
      await bridge.waitAtprotoSignIn(si.id);
      await load();
    });
  const like = () =>
    me && run(async () => setSt(await bridge.likeFeedItem(sourceId, itemId, me.id, !st.liked)));
  const reply = () =>
    me &&
    run(async () => {
      const r = await bridge.replyToFeedItem(sourceId, itemId, me.id, text);
      setSent(r);
      setText("");
      setComposing(false);
    });

  const n = count(text.trim());
  const over = n > MAX;
  let gate: React.ReactNode = null;
  if (!st.available) gate = <p className="rd-react-note">{st.reason}</p>;
  else if (st.identities.length === 0) {
    gate = (
      <p className="rd-react-note">
        Sign in with an atproto account to like or reply.{" "}
        {onOpenSettings && (
          <button type="button" className="ctl-btn sm" onClick={onOpenSettings}>
            Open Settings
          </button>
        )}
      </p>
    );
  } else if (!me) {
    const who = st.identities[0]!;
    gate = (
      <p className="rd-react-note">
        Allow likes and replies as <b>@{who.handle}</b>. It needs one more sign-in.{" "}
        <button
          type="button"
          className="ctl-btn sm"
          disabled={busy}
          onClick={() => void allow(who)}
        >
          <Busy
            busy={!!busy}
            busyLabel="Waiting for the browser…"
            label="Allow likes and replies"
          />
        </button>
      </p>
    );
  }

  return (
    <div className="rd-react" role="group" aria-label="Reactions">
      <div className="rd-react-row">
        <button
          type="button"
          className="ctl-btn"
          aria-pressed={st.liked}
          disabled={!!gate || busy}
          onClick={() => void like()}
        >
          <Icon name="like" /> {st.liked ? "Liked" : "Like"}
        </button>
        <button
          type="button"
          className="ctl-btn"
          aria-expanded={composing}
          disabled={!!gate || busy}
          onClick={() => {
            setComposing((v) => !v);
            setSent(null);
          }}
        >
          <Icon name="reply" /> Comment
        </button>
        {usable.length > 1 && me && (
          <label className="rd-react-as">
            <span>As</span>
            <select
              className="ctl-inp"
              value={me.id}
              onChange={(e) => chooseAccount(e.target.value)}
            >
              {usable.map((x) => (
                <option key={x.id} value={x.id}>
                  @{x.handle}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>
      {gate}
      {error && (
        <p role="alert" className="rd-react-note err">
          {error}
        </p>
      )}
      {sent && (
        <p role="status" className="rd-react-note">
          Reply posted.{" "}
          <button
            type="button"
            className="ctl-btn sm"
            onClick={() => void bridge.openUrl(sent.url).catch(() => {})}
          >
            View on Bluesky <Icon name="open" />
          </button>
        </p>
      )}
      {composing && me && (
        <form
          className="rd-compose"
          onSubmit={(e) => {
            e.preventDefault();
            if (!over && n > 0) void reply();
          }}
        >
          <label className="ctl-flab" htmlFor="rd-reply">
            Reply as @{me.handle}
          </label>
          <textarea
            id="rd-reply"
            className="ctl-ta"
            rows={3}
            value={text}
            onChange={(e) => setText(e.target.value)}
            autoFocus
            aria-describedby="rd-reply-n"
          />
          <div className="rd-compose-foot">
            <span id="rd-reply-n" className={`rd-count${over ? " over" : ""}`}>
              {n}/{MAX}
            </span>
            <span className="ex-grow" />
            <button
              type="button"
              className="ctl-btn"
              onClick={() => {
                setComposing(false);
                setText("");
              }}
            >
              Cancel
            </button>
            <button type="submit" className="ctl-cta" disabled={busy || over || n === 0}>
              <Busy busy={!!busy} busyLabel="Sending…" label="Reply" />
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
