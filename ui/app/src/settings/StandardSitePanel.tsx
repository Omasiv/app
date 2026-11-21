import { useEffect, useMemo, useState } from "react";
import {
  type AtprotoCollection,
  type AtprotoIdentity,
  type AtprotoSiteStatus,
  type Bridge,
  type LiveCheck,
  type SiteSummary,
} from "@pressroom/bridge";
import { explain, OfflineNote, useOnline } from "../sync";
import { Note } from "./ss";

/** Open web > Publish > Standard.site documents: turn publishing on, change it, or turn it off. */
export function StandardSitePanel({
  bridge,
  site,
  status,
  identities,
  onSaved,
  onOpenServices,
  onDirty,
}: {
  bridge: Bridge;
  site: SiteSummary;
  status: AtprotoSiteStatus;
  identities: AtprotoIdentity[];
  onSaved(): Promise<void>;
  onOpenServices(): void;
  onDirty(dirty: boolean): void;
}) {
  const online = useOnline();
  const on = status.settings;
  const start = useMemo(() => {
    const a = status.settings ?? status.suggestion;
    return {
      identityId: identities[0]?.id ?? "",
      url: a.url,
      name: status.name ?? site.name,
      description: status.description ?? "",
      collections: a.collections,
    };
  }, [status, identities, site.name]);
  const [form, setForm] = useState(start);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [confirmOff, setConfirmOff] = useState(false);
  const dirty = JSON.stringify(form) !== JSON.stringify(start);
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  useEffect(() => () => onDirty(false), [onDirty]);
  const set = (patch: Partial<typeof form>) => setForm((f) => ({ ...f, ...patch }));
  const setColl = (c: string, v: AtprotoCollection) =>
    set({ collections: { ...form.collections, [c]: v } });

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(explain(e, "Changing the Standard.site settings"));
    } finally {
      setBusy(false);
    }
  };

  if (!on && identities.length === 0) {
    return (
      <div className="ow-body">
        <Note
          tone="a"
          action={
            <button type="button" onClick={onOpenServices}>
              Sign in in Settings › Services
            </button>
          }
        >
          No Bluesky account on this device. Sign in once in Settings, then pick it here.
        </Note>
      </div>
    );
  }
  return (
    <form
      className="ow-body"
      onSubmit={(ev) => {
        ev.preventDefault();
        void run(async () => {
          if (on) await bridge.updateAtproto(site.id, form);
          else await bridge.enableAtproto(site.id, form);
          await onSaved();
        });
      }}
    >
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      {status.error && (
        <Note
          tone="a"
          action={
            <button
              type="button"
              disabled={busy || !online}
              onClick={() =>
                void run(async () => {
                  await bridge.disableAtproto(site.id);
                  await onSaved();
                })
              }
            >
              Turn off Standard.site
            </button>
          }
        >
          This site's Standard.site settings are invalid, so nothing is published: {status.error}
        </Note>
      )}
      <OfflineNote online={online} needs="Changing the Standard.site settings" />
      {on && !status.identityId && (
        <Note tone="a">Sign in as this account in Services to publish from this device.</Note>
      )}
      <div className="ow-grid">
        {!on && (
          <label>
            Account
            <select
              className="ss-inp"
              value={form.identityId}
              onChange={(ev) => set({ identityId: ev.target.value })}
            >
              {identities.map((x) => (
                <option key={x.id} value={x.id}>
                  @{x.handle}
                </option>
              ))}
            </select>
          </label>
        )}
        <label>
          Site address
          <input
            className="ss-inp m"
            value={form.url}
            placeholder="https://example.com"
            onChange={(ev) => set({ url: ev.target.value })}
          />
        </label>
        <label>
          Name
          <input
            className="ss-inp"
            value={form.name}
            onChange={(ev) => set({ name: ev.target.value })}
          />
        </label>
        <label>
          Description
          <input
            className="ss-inp"
            value={form.description}
            onChange={(ev) => set({ description: ev.target.value })}
          />
        </label>
      </div>
      <fieldset className="ow-colls">
        <legend>Collections</legend>
        {Object.entries(form.collections).map(([c, v]) => (
          <div key={c} className="ow-coll ow-coll-wide">
            <span>{c}</span>
            <select
              className="ss-inp"
              aria-label={`Publish ${c}`}
              value={v.publish}
              onChange={(ev) =>
                setColl(c, { ...v, publish: ev.target.value as AtprotoCollection["publish"] })
              }
            >
              <option value="all">Every published entry</option>
              <option value="explicit">Only entries I choose</option>
            </select>
            <input
              className="ss-inp m"
              aria-label={`Address for ${c}`}
              value={v.url}
              onChange={(ev) => setColl(c, { ...v, url: ev.target.value })}
            />
          </div>
        ))}
      </fieldset>
      <div className="ow-foot">
        <span className="pr-muted">
          {dirty ? "Unsaved changes. " : ""}
          {on
            ? "Changes are committed with the site."
            : "Turning it on commits a publication record."}
        </span>
        {on && (
          <button type="button" className="ow-turnoff" onClick={() => setConfirmOff(true)}>
            Turn off
          </button>
        )}
        {dirty && on && (
          <button type="button" onClick={() => setForm(start)}>
            Discard
          </button>
        )}
        <button
          type="submit"
          className="pr-primary"
          disabled={busy || !online || (on ? !dirty : !form.identityId)}
        >
          {on ? "Save" : "Turn on Standard.site"}
        </button>
      </div>
      {confirmOff && (
        <div
          role="alertdialog"
          aria-labelledby="ow-off-std"
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setConfirmOff(false)}
        >
          <p id="ow-off-std">
            Stop publishing this site to Standard.site? The publication record is deleted; documents
            already published stay.
          </p>
          <button type="button" autoFocus onClick={() => setConfirmOff(false)}>
            Cancel
          </button>
          <button
            type="button"
            className="pr-danger"
            onClick={() => {
              setConfirmOff(false);
              void run(async () => {
                await bridge.disableAtproto(site.id);
                await onSaved();
              });
            }}
          >
            Turn off Standard.site
          </button>
        </div>
      )}
    </form>
  );
}

/** Open web > Publish > Link your site to the publication: the file the app commits and the tag to add. */
export function LinkPanel({
  bridge,
  site,
  wellKnown,
  keyName,
}: {
  bridge: Bridge;
  site: SiteSummary;
  wellKnown: string;
  keyName: string;
}) {
  const online = useOnline();
  const [live, setLive] = useState<LiveCheck | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const tag = `<link rel="site.standard.document" href="{{ .Params.${keyName}.uri }}">`;
  return (
    <div className="ow-body">
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <p className="pr-muted">
        The app commits <code>{wellKnown}</code>, which your site serves as{" "}
        <code>/.well-known/site.standard.publication</code>. Each entry page should carry this tag
        in its <code>&lt;head&gt;</code>:
      </p>
      <pre className="ss-pre">{tag}</pre>
      <div className="ow-foot">
        {live ? (
          <span role="status">
            {live.ok ? "✓ " : "✗ "}
            {live.url}: {live.detail}
          </span>
        ) : (
          <span className="pr-muted">Confirm the live site serves it.</span>
        )}
        <button type="button" onClick={() => void navigator.clipboard?.writeText(tag)}>
          Copy tag
        </button>
        <button
          type="button"
          disabled={busy || !online}
          onClick={() => {
            setBusy(true);
            setError("");
            bridge
              .checkAtprotoLive(site.id)
              .then(setLive, (e) => setError(explain(e, "Checking the live site")))
              .finally(() => setBusy(false));
          }}
        >
          Check live site
        </button>
      </div>
    </div>
  );
}
