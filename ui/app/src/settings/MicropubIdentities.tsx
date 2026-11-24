import { Button, Notice, toast } from "@pressroom/components";
import { useEffect, useId, useState } from "react";
import { errorText, type Bridge, type MicropubIdentity, type SiteSummary } from "@pressroom/bridge";
import { AccountRowView, type AccountRow } from "./AccountSection";
import { SkelRows } from "../loading";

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
  const [open, setOpen] = useState(false);
  const id = useId();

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
      setOpen(false);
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
      toast({ title: errorText(e), kind: "error" });
    }
  };

  if (!items)
    return error ? (
      <Notice kind="error">{error}</Notice>
    ) : (
      <SkelRows n={2} tile trail card label="Loading accounts" />
    );
  const row = (x: MicropubIdentity): AccountRow => ({
    id: x.id,
    name: x.label,
    sub: x.endpoint,
    avatar: "µ",
    sites: sites
      .filter((s) => s.micropubEndpoint === x.endpoint)
      .map((s) => ({ id: s.id, name: s.name })),
    blocked: {
      text: "A site posts to this account.",
      help: "Turn Micropub off in that site's settings first, then you can remove it.",
    },
    keeps: "The token is deleted here. Nothing on the server changes.",
    ...(x.signedOut
      ? {
          reauth: {
            value: x.endpoint,
            label: "Signed out",
            note: "The token is missing or was refused. Add it again below.",
          },
        }
      : {}),
  });
  const formShown = items.length === 0 || open;
  return (
    <>
      <div className="pr-module pr-acct">
        {items.length > 0 && (
          <ul className="pr-acct-list">
            {items.map((x) => (
              <AccountRowView
                key={x.id}
                row={row(x)}
                onOpenSite={onOpenSite}
                pill={
                  <span className={`pr-chip ${x.signedOut ? "pr-chip-warn" : "pr-chip-ok"}`}>
                    {x.signedOut ? "Signed out" : "Connected"}
                  </span>
                }
                actions={
                  <button
                    type="button"
                    className={x.signedOut ? "pr-primary" : undefined}
                    aria-label={`Replace the token for ${x.label}`}
                    title="Paste a new token for this endpoint. The account and its sites stay as they are."
                    onClick={() => {
                      setEndpoint(x.endpoint);
                      setOpen(true);
                    }}
                  >
                    Replace token
                  </button>
                }
                confirming={removing === x.id}
                removeError={error}
                onAskRemove={() => {
                  setRemoving(x.id);
                  setError("");
                }}
                onCancelRemove={() => setRemoving(null)}
                onConfirmRemove={() => void remove(x)}
              />
            ))}
          </ul>
        )}
        {formShown && (
          <div className="pr-acct-foot">
            <form
              className="pr-acct-form"
              onSubmit={(ev) => {
                ev.preventDefault();
                void add();
              }}
            >
              <p className="pr-acct-foot-title">Add an account</p>
              <label htmlFor={`${id}-ep`}>Micropub endpoint</label>
              <input
                id={`${id}-ep`}
                value={endpoint}
                onChange={(ev) => setEndpoint(ev.target.value)}
                placeholder="https://micro.blog/micropub"
                autoComplete="off"
              />
              <label htmlFor={`${id}-tok`}>Access token</label>
              <input
                id={`${id}-tok`}
                type="password"
                value={token}
                onChange={(ev) => setToken(ev.target.value)}
                autoComplete="off"
              />
              <span className="pr-acct-actions">
                <Button
                  variant="primary"
                  type="submit"
                  disabled={busy || !endpoint.trim() || !token.trim()}
                >
                  Add account
                </Button>
                {items.length > 0 && (
                  <Button
                    onPress={() => {
                      setOpen(false);
                      setError("");
                    }}
                  >
                    Cancel
                  </Button>
                )}
              </span>
              <p className="pr-muted pr-acct-help">
                Create a token in your server's settings (Micro.blog calls it an app token). The app
                checks it with the server and keeps it in the system keychain.
              </p>
              {error && removing === null && <Notice kind="error">{error}</Notice>}
            </form>
          </div>
        )}
      </div>
      {items.length > 0 && !formShown && (
        <div className="pr-acct-add">
          <Button onPress={() => setOpen(true)}>Add a Micropub account</Button>
        </div>
      )}
    </>
  );
}
