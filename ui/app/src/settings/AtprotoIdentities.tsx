import { useEffect, useRef, useState } from "react";
import { errorText, type AtprotoIdentity, type Bridge, type SiteSummary } from "@pressroom/bridge";

/** Atproto accounts on this device: sign in with a handle, list, remove. */
export function AtprotoIdentities({ bridge, sites = [] }: { bridge: Bridge; sites?: SiteSummary[] }) {
  const [list, setList] = useState<AtprotoIdentity[]>([]);
  const [handle, setHandle] = useState("");
  const [waiting, setWaiting] = useState<{ id: string; authUrl: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const live = useRef(true);

  useEffect(() => {
    live.current = true;
    void bridge.listAtproto().then(setList, (e) => setError(errorText(e)));
    return () => {
      live.current = false;
    };
  }, [bridge]);

  const signIn = async () => {
    setBusy(true);
    setError("");
    try {
      const si = await bridge.startAtprotoSignIn(handle);
      if (!live.current) return;
      setWaiting(si);
      void bridge.openUrl(si.authUrl).catch(() => {});
      const x = await bridge.waitAtprotoSignIn(si.id);
      if (!live.current) return;
      setList((l) => [...l.filter((y) => y.id !== x.id), x]);
      setHandle("");
    } catch (e) {
      if (live.current) setError(errorText(e));
    } finally {
      if (live.current) {
        setWaiting(null);
        setBusy(false);
      }
    }
  };
  const remove = async (id: string) => {
    setError("");
    try {
      await bridge.removeAtproto(id);
      setList((l) => l.filter((y) => y.id !== id));
    } catch (e) {
      setError(errorText(e));
    }
  };

  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error pr-row-note">{error}</p>}
      {list.length === 0 && <p className="pr-row-note pr-muted">No atproto accounts yet. Sign in to publish sites to Standard.site and post to Bluesky.</p>}
      <ul className="pr-identity-list">
        {list.map((x) => (
          <li key={x.id}>
            <span className="pr-avatar pr-avatar-md pr-avatar-at" aria-hidden="true">@</span>
            <span className="pr-row-main"><strong>@{x.handle}</strong><span className="pr-sub">{x.did}</span></span>
            <span className="pr-uses">{sites.filter((s) => s.atprotoDid === x.did).map((s) => s.name).join(", ") || "No sites"}</span>
            <span className="pr-chip pr-chip-ok">Connected</span>
            <button type="button" onClick={() => void remove(x.id)} aria-label={`Remove @${x.handle}`}>Remove</button>
          </li>
        ))}
      </ul>
      {waiting ? (
        <p className="pr-row-note">
          Finish signing in in your browser.{" "}
          <button type="button" onClick={() => void bridge.openUrl(waiting.authUrl).catch(() => {})}>Open again</button>{" "}
          <button type="button" onClick={() => void bridge.cancelAtprotoSignIn(waiting.id)}>Cancel</button>
        </p>
      ) : (
        <form className="pr-row-form pr-inline-form" onSubmit={(ev) => { ev.preventDefault(); void signIn(); }} aria-label="Sign in with atproto">
          <label>Handle <input value={handle} onChange={(ev) => setHandle(ev.target.value)} placeholder="alice.bsky.social" autoComplete="username" /></label>
          <button type="submit" className="pr-primary" disabled={busy || !handle.trim()}>Sign in</button>
          <p className="pr-muted pr-form-wide">Uses a development sign-in for now, so you may need to sign in again more often.</p>
        </form>
      )}
    </div>
  );
}
