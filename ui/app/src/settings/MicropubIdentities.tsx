import { useEffect, useState } from "react";
import { errorText, type Bridge, type MicropubIdentity, type SiteSummary } from "@pressroom/bridge";
import { siteNames } from "./AccountSection";

/** Micropub accounts on this device: an endpoint and the access token the server gave you. */
export function MicropubIdentities({
  bridge,
  sites = [],
  onOpenSite,
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
  onOpenSite?(siteId: string): void;
}) {
  const [items, setItems] = useState<MicropubIdentity[] | null>(null);
  const [endpoint, setEndpoint] = useState("");
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [removing, setRemoving] = useState<string | null>(null);

  useEffect(() => {
    let live = true;
    void bridge
      .listMicropub()
      .then((l) => live && setItems(l))
      .catch((e) => live && setError(errorText(e)));
    return () => {
      live = false;
    };
  }, [bridge]);

  const add = async () => {
    setBusy(true);
    setError("");
    try {
      const x = await bridge.addMicropub(endpoint, token);
      setItems((l) => [...(l ?? []).filter((y) => y.id !== x.id), x]);
      setEndpoint("");
      setToken("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const remove = async (x: MicropubIdentity) => {
    setError("");
    try {
      await bridge.removeMicropub(x.id);
      setItems((l) => (l ?? []).filter((y) => y.id !== x.id));
      setRemoving(null);
    } catch (e) {
      setError(errorText(e));
    }
  };

  if (!items)
    return error ? (
      <p role="alert" className="pr-error">
        {error}
      </p>
    ) : (
      <p className="pr-status">Loading…</p>
    );
  return (
    <div>
      <ul className="pr-acct-list">
        {items.map((x) => {
          const users = sites.filter((s) => s.micropubEndpoint === x.endpoint);
          return (
            <li key={x.id} className="pr-acct-row">
              <span className="pr-avatar pr-avatar-md pr-avatar-at" aria-hidden="true">
                µ
              </span>
              <span className="pr-acct-main">
                <strong>{x.label}</strong>
                <span className="pr-sub">{x.endpoint}</span>
                <span className="pr-acct-uses">
                  {users.length ? `Used by ${siteNames(users)}` : "Not used by any site yet"}
                </span>
                {x.signedOut && (
                  <span className="pr-acct-uses pr-acct-warn">
                    The token is missing or was refused. Add it again below.
                  </span>
                )}
              </span>
              <button
                type="button"
                aria-label={`Remove ${x.label}`}
                onClick={() => setRemoving(x.id)}
              >
                Remove
              </button>
              {removing === x.id && (
                <div role="group" aria-label={`Remove ${x.label}`} className="pr-acct-strip">
                  {users.length ? (
                    <>
                      <p>{`${siteNames(users)} ${users.length === 1 ? "posts" : "post"} with this account.`}</p>
                      <p>
                        Turn Micropub off in each site's settings first, then you can remove it.
                      </p>
                      <span className="pr-acct-strip-actions">
                        {onOpenSite && (
                          <button type="button" onClick={() => onOpenSite(users[0]!.id)}>
                            {`Open ${users[0]!.name} settings`}
                          </button>
                        )}
                        <button type="button" onClick={() => setRemoving(null)}>
                          OK
                        </button>
                      </span>
                    </>
                  ) : (
                    <>
                      <p>{`Remove ${x.label} from this device?`}</p>
                      <p>The token is deleted here. Nothing on the server changes.</p>
                      <span className="pr-acct-strip-actions">
                        <button type="button" onClick={() => setRemoving(null)}>
                          Cancel
                        </button>
                        <button type="button" className="pr-danger" onClick={() => void remove(x)}>
                          Remove
                        </button>
                      </span>
                    </>
                  )}
                </div>
              )}
            </li>
          );
        })}
      </ul>
      <form
        className="pr-acct-form"
        onSubmit={(ev) => {
          ev.preventDefault();
          void add();
        }}
      >
        <label>
          Micropub endpoint
          <input
            className="ss-inp m"
            value={endpoint}
            placeholder="https://micro.blog/micropub"
            autoComplete="off"
            onChange={(ev) => setEndpoint(ev.target.value)}
          />
        </label>
        <label>
          Access token
          <input
            className="ss-inp m"
            type="password"
            value={token}
            autoComplete="off"
            onChange={(ev) => setToken(ev.target.value)}
          />
        </label>
        <p className="pr-muted">
          Create a token in your server's settings (Micro.blog calls it an app token). The app
          checks it with the server and keeps it in the system keychain.
        </p>
        {error && (
          <p role="alert" className="pr-error">
            {error}
          </p>
        )}
        <button
          type="submit"
          className="pr-primary"
          disabled={busy || !endpoint.trim() || !token.trim()}
        >
          Add account
        </button>
      </form>
    </div>
  );
}
