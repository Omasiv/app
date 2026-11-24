import { Button, Notice, toast } from "@pressroom/components";
import { useEffect, useId, useState } from "react";
import { errorText, type Bridge, type DevtoIdentity, type SiteSummary } from "@pressroom/bridge";
import { AccountRowView, type AccountRow } from "./AccountSection";
import { SkelRows } from "../loading";

/** The dev.to accounts on this device: an API key each, from dev.to's settings. A site's settings pick one. */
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
  const [name, setName] = useState("");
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
      const x = await bridge.addDevto(key, name);
      setItems((l) => [...(l ?? []).filter((o) => o.id !== x.id), x]);
      setKey("");
      setName("");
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
      setItems((l) => (l ?? []).filter((o) => o.id !== x.id));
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
  const row = (x: DevtoIdentity): AccountRow => ({
    id: x.id,
    name: x.label,
    sub: "dev.to API key",
    avatar: "D",
    sites: sites
      .filter(
        (s) =>
          s.devtoOn &&
          (s.devtoAccount
            ? s.devtoAccount.toLowerCase() === x.username.toLowerCase()
            : items?.length === 1),
      )
      .map((s) => ({ id: s.id, name: s.name })),
    blocked: {
      text: "A site posts to dev.to as this account.",
      help: "Pick another account in that site's settings, or turn dev.to off there, then you can remove it.",
    },
    keeps: "The key is deleted here. Nothing on dev.to changes.",
    ...(x.signedOut
      ? {
          reauth: {
            value: "",
            label: "Signed out",
            note: "The key is missing or was refused. Replace it with a new one.",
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
                    title="Paste a new key for this account. Its sites stay as they are."
                    onClick={() => {
                      setOpen(true);
                      setError("");
                    }}
                  >
                    Replace key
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
              <p className="pr-acct-foot-title">Add an account, or a new key for one</p>
              <label htmlFor={`${id}-key`}>API key</label>
              <input
                id={`${id}-key`}
                type="password"
                value={key}
                onChange={(ev) => setKey(ev.target.value)}
                autoComplete="off"
              />
              <label htmlFor={`${id}-name`}>Name</label>
              <input
                id={`${id}-name`}
                value={name}
                placeholder="optional, e.g. Work"
                onChange={(ev) => setName(ev.target.value)}
                autoComplete="off"
              />
              <span className="pr-acct-actions">
                <Button variant="primary" type="submit" disabled={busy || !key.trim()}>
                  Add account
                </Button>
                {items.length > 0 && open && (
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
                Create a key in dev.to under Settings › Extensions › DEV Community API Keys. The app
                checks it with dev.to and keeps it in the system keychain.
              </p>
              {error && removing === null && <Notice kind="error">{error}</Notice>}
            </form>
          </div>
        )}
      </div>
      {items.length > 0 && !formShown && (
        <div className="pr-acct-add">
          <Button onPress={() => setOpen(true)}>Add a dev.to account</Button>
        </div>
      )}
    </>
  );
}
