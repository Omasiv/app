import { Button, Chip, StatusBadge, TextField, toast } from "@omasiv/components";
import { useEffect, useState } from "react";
import { errorText, type Bridge, type MicropubIdentity, type SiteSummary } from "@omasiv/bridge";
import { AccountRowView, type AccountRow } from "./AccountSection";
import { AddDialog, AddStep } from "./AddDialog";
import { ServicePage } from "./ServicePage";

const MICROBLOG = "https://micro.blog/micropub";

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
  const [loadError, setLoadError] = useState("");
  const [endpoint, setEndpoint] = useState("");
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [removing, setRemoving] = useState<string | null>(null);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    let live = true;
    void bridge
      .listMicropub()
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
  const list = items ?? [];
  const closeDialog = () => {
    setOpen(false);
    setError("");
  };
  return (
    <>
      <ServicePage
        title="Micropub"
        help="Micro.blog and other Micropub servers, for posting entries with an access token."
        addLabel="Add account"
        onAdd={() => {
          setEndpoint("");
          setToken("");
          setOpen(true);
        }}
        emptyTitle="No Micropub account yet"
        emptyText="Add a Micropub endpoint and an access token, from Micro.blog or another Micropub server, to post entries to it from this device."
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
                  aria-label={`Replace the token for ${x.label}`}
                  title="Paste a new token for this endpoint. The account and its sites stay as they are."
                  onPress={() => {
                    setEndpoint(x.endpoint);
                    setToken("");
                    setOpen(true);
                  }}
                >
                  Replace token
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
        title="Add a Micropub account"
        description="Micro.blog and other Micropub servers, for posting entries."
        primaryLabel={busy ? "Checking the endpoint…" : "Add account"}
        needs="Checking the endpoint"
        primaryDisabled={!endpoint.trim() || !token.trim()}
        busy={busy}
        error={error || undefined}
        onSubmit={() => void add()}
        onClose={closeDialog}
      >
        <AddStep n={1} title="Your server's Micropub endpoint" done={!!endpoint.trim()}>
          <TextField
            label="Micropub endpoint"
            value={endpoint}
            onChange={setEndpoint}
            placeholder="https://…/micropub"
            help="Your server's docs list it. Often found in your site's <link rel=&quot;micropub&quot;>."
            input={{ autoComplete: "off" }}
          />
          {!endpoint.trim() && (
            <div className="svc-chips" role="group" aria-label="Fill in a common value">
              <Chip onPress={() => setEndpoint(MICROBLOG)}>Use micro.blog</Chip>
            </div>
          )}
        </AddStep>
        <AddStep n={2} title="Paste an access token" done={!!token.trim()}>
          <p className="svc-step-text">
            Create one in your server's settings. Micro.blog calls it an app token.
          </p>
          <TextField
            label="Access token"
            type="password"
            value={token}
            onChange={setToken}
            input={{ autoComplete: "off" }}
          />
        </AddStep>
      </AddDialog>
    </>
  );
}
