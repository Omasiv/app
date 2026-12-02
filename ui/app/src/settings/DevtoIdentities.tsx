import { Button, StatusBadge, TextField, toast } from "@omasiv/components";
import { useEffect, useState } from "react";
import { errorText, type Bridge, type DevtoIdentity, type SiteSummary } from "@omasiv/bridge";
import { AccountRowView, type AccountRow } from "./AccountSection";
import { AddDialog, AddMore, AddStep } from "./AddDialog";
import { ServicePage } from "./ServicePage";

const DEVTO_KEY_PAGE = "https://dev.to/settings/extensions";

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
  const [loadError, setLoadError] = useState("");
  const [error, setError] = useState("");
  const [removing, setRemoving] = useState<string | null>(null);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    let live = true;
    void bridge
      .listDevto()
      .then((l) => live && setItems(l))
      .catch((e) => live && setLoadError(errorText(e)));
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
  const list = items ?? [];
  const closeDialog = () => {
    setOpen(false);
    setError("");
  };
  return (
    <>
      <ServicePage
        title="dev.to"
        help="Copy entries to dev.to as articles, with a link back to your site. Uses an API key."
        addLabel="Add account"
        onAdd={() => {
          setKey("");
          setName("");
          setOpen(true);
        }}
        emptyTitle="No dev.to account yet"
        emptyText="Add a dev.to API key to copy published entries to dev.to as articles, with a link back to your site. The key stays in the system keychain."
        count={list.length}
        loaded={items !== null}
        error={loadError || undefined}
      >
        <ul className="pr-acct-list">
          {list.map((x) => (
            <AccountRowView
              key={x.id}
              row={row(x)}
              onOpenSite={onOpenSite}
              pill={
                <StatusBadge state={x.signedOut ? "warn" : "published"}>
                  {x.signedOut ? "Signed out" : "Connected"}
                </StatusBadge>
              }
              actions={
                <Button
                  variant={x.signedOut ? "primary" : "default"}
                  title="Paste a new key for this account. Its sites stay as they are."
                  onPress={() => {
                    setKey("");
                    setOpen(true);
                  }}
                >
                  Replace key
                </Button>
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
      </ServicePage>
      <AddDialog
        open={open}
        title="Add a dev.to account"
        description="Paste an API key from dev.to's settings."
        primaryLabel={busy ? "Checking the key…" : "Add account"}
        needs="Checking the key"
        primaryDisabled={!key.trim()}
        busy={busy}
        error={error || undefined}
        onSubmit={() => void add()}
        onClose={closeDialog}
      >
        <AddStep n={1} title="Create a key on dev.to">
          <p className="svc-step-text">
            Settings › Extensions › DEV Community API Keys. Give it any description, then Generate.
          </p>
          <Button variant="link" onPress={() => void bridge.openUrl(DEVTO_KEY_PAGE)}>
            Open dev.to extensions ↗
          </Button>
        </AddStep>
        <AddStep n={2} title="Paste the API key" done={!!key.trim()}>
          <TextField
            label="API key"
            type="password"
            value={key}
            onChange={setKey}
            input={{ autoComplete: "off" }}
          />
        </AddStep>
        <AddMore summary="Name">
          <TextField
            label="Name"
            value={name}
            placeholder="e.g. Work"
            help="Shown in Services. Leave empty to use your dev.to username."
            onChange={setName}
            input={{ autoComplete: "off" }}
          />
        </AddMore>
      </AddDialog>
    </>
  );
}
