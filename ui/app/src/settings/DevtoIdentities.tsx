import { useEffect, useId, useState } from "react";
import { errorText, type Bridge, type DevtoIdentity, type SiteSummary } from "@pressroom/bridge";
import { AccountRowView, type AccountRow } from "./AccountSection";

/** The dev.to account on this device: an API key from dev.to's settings. */
export function DevtoIdentities({
  bridge,
  sites = [],
  onOpenSite,
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
  onOpenSite?(siteId: string): void;
}) {
  const [items, setItems] = useState<DevtoIdentity[] | null>(null);
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [removing, setRemoving] = useState<string | null>(null);
  const [open, setOpen] = useState(false);
  const id = useId();

  useEffect(() => {
    let live = true;
    void bridge
      .listDevto()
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
      const x = await bridge.addDevto(key);
      setItems([x]);
      setKey("");
      setOpen(false);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const remove = async (x: DevtoIdentity) => {
    setError("");
    try {
      await bridge.removeDevto(x.id);
      setItems([]);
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
  const row = (x: DevtoIdentity): AccountRow => ({
    id: x.id,
    name: x.label,
    sub: "dev.to API key",
    avatar: "D",
    sites: sites.filter((s) => s.devtoOn).map((s) => ({ id: s.id, name: s.name })),
    blocked: {
      text: "A site posts to dev.to.",
      help: "Turn dev.to off in that site's settings first, then you can remove it.",
    },
    keeps: "The key is deleted here. Nothing on dev.to changes.",
    ...(x.signedOut
      ? {
          reauth: {
            value: "",
            label: "Signed out",
            note: "The key is missing or was refused. Add it again below.",
          },
        }
      : {}),
  });
  const formShown = items.length === 0 || open || items.some((x) => x.signedOut);
  return (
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
      {items.length > 0 && !formShown && (
        <button type="button" className="pr-add-row" onClick={() => setOpen(true)}>
          Replace the API key
        </button>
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
            <p className="pr-acct-foot-title">
              {items.length ? "Add the key again" : "Add an account"}
            </p>
            <label htmlFor={`${id}-key`}>API key</label>
            <input
              id={`${id}-key`}
              type="password"
              value={key}
              onChange={(ev) => setKey(ev.target.value)}
              autoComplete="off"
            />
            <span className="pr-acct-actions">
              <button type="submit" className="pr-primary" disabled={busy || !key.trim()}>
                Add account
              </button>
              {items.length > 0 && open && (
                <button
                  type="button"
                  onClick={() => {
                    setOpen(false);
                    setError("");
                  }}
                >
                  Cancel
                </button>
              )}
            </span>
            <p className="pr-muted pr-acct-help">
              Create a key in dev.to under Settings › Extensions › DEV Community API Keys. The app
              checks it with dev.to and keeps it in the system keychain.
            </p>
            {error && removing === null && (
              <p role="alert" className="pr-error">
                {error}
              </p>
            )}
          </form>
        </div>
      )}
    </div>
  );
}
