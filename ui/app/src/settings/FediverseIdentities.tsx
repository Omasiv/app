import { useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type FediverseIdentity, type FediverseSignIn, type SiteSummary } from "@pressroom/bridge";

/** Fediverse accounts on this device: sign in with a server address, list, remove. */
export function FediverseIdentities({ bridge, sites = [] }: { bridge: Bridge; sites?: SiteSummary[] }) {
  const [list, setList] = useState<FediverseIdentity[]>([]);
  const [instance, setInstance] = useState("");
  const [waiting, setWaiting] = useState<FediverseSignIn | null>(null);
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const live = useRef(true);

  useEffect(() => {
    live.current = true;
    void bridge.listFediverse().then(setList, (e) => setError(errorText(e)));
    return () => {
      live.current = false;
    };
  }, [bridge]);

  const finish = async (si: FediverseSignIn) => {
    try {
      const x = await bridge.waitFediverseSignIn(si.id);
      if (!live.current) return;
      setList((l) => [...l.filter((y) => y.id !== x.id), x]);
      setInstance("");
      setCode("");
      setWaiting(null);
    } catch (e) {
      if (live.current) {
        setError(errorText(e));
        setWaiting(null);
      }
    } finally {
      if (live.current) setBusy(false);
    }
  };
  const signIn = async () => {
    setBusy(true);
    setError("");
    try {
      const si = await bridge.startFediverseSignIn(instance);
      if (!live.current) {
        // The screen closed while the server was answering: nobody will finish this sign-in.
        void bridge.cancelFediverseSignIn(si.id).catch(() => {});
        return;
      }
      setWaiting(si);
      void bridge.openUrl(si.authUrl).catch(() => {});
      // With a pasted code the user finishes below; otherwise the browser calls back.
      if (!si.needsCode) await finish(si);
    } catch (e) {
      if (live.current) {
        setError(errorText(e));
        setBusy(false);
      }
    }
  };
  const submitCode = async () => {
    if (!waiting) return;
    setError("");
    try {
      await bridge.submitFediverseCode(waiting.id, code);
      await finish(waiting);
    } catch (e) {
      if (live.current) setError(errorText(e));
    }
  };
  const cancel = async () => {
    if (!waiting) return;
    await bridge.cancelFediverseSignIn(waiting.id).catch(() => {});
    setWaiting(null);
    setBusy(false);
    setCode("");
  };
  const remove = async (id: string) => {
    setError("");
    try {
      await bridge.removeFediverse(id);
      setList((l) => l.filter((y) => y.id !== id));
    } catch (e) {
      setError(errorText(e));
    }
  };

  return (
    <div className="pr-module pr-rows">
      {error && <p role="alert" className="pr-error pr-row-note">{error}</p>}
      {list.length === 0 && <p className="pr-row-note pr-muted">No fediverse accounts yet. Sign in to post entries to your account on Mastodon or a compatible server.</p>}
      <ul className="pr-identity-list">
        {list.map((x) => (
          <li key={x.id}>
            <span className="pr-avatar pr-avatar-md pr-avatar-at" aria-hidden="true">@</span>
            <span className="pr-row-main"><strong>{x.acct}</strong><span className="pr-sub">{x.displayName ? `${x.displayName} · ` : ""}{x.instance}</span></span>
            <span className="pr-uses">{sites.filter((s) => s.fediverseAcct === x.acct).map((s) => s.name).join(", ") || "No sites"}</span>
            <span className="pr-chip pr-chip-ok">Connected</span>
            <button type="button" onClick={() => void remove(x.id)} aria-label={`Remove ${x.acct}`}>Remove</button>
          </li>
        ))}
      </ul>
      {waiting ? (
        <div className="pr-row-note">
          <p>
            Finish signing in in your browser.{" "}
            <button type="button" onClick={() => void bridge.openUrl(waiting.authUrl).catch(() => {})}>Open again</button>{" "}
            <button type="button" onClick={() => void cancel()}>Cancel</button>
          </p>
          {waiting.needsCode && (
            <form className="pr-row-form pr-inline-form" onSubmit={(ev) => { ev.preventDefault(); void submitCode(); }} aria-label="Paste the sign-in code">
              <label>Code <input value={code} onChange={(ev) => setCode(ev.target.value)} autoComplete="off" /></label>
              <button type="submit" className="pr-primary" disabled={!code.trim()}>Finish sign-in</button>
            </form>
          )}
        </div>
      ) : (
        <form className="pr-row-form pr-inline-form" onSubmit={(ev) => { ev.preventDefault(); void signIn(); }} aria-label="Sign in to the fediverse">
          <label>Server <input value={instance} onChange={(ev) => setInstance(ev.target.value)} placeholder="mastodon.social" autoComplete="off" /></label>
          <button type="submit" className="pr-primary" disabled={busy || !instance.trim()}>Sign in</button>
        </form>
      )}
    </div>
  );
}
