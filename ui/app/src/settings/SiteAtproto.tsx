import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Note, Row, Sec, Toggle } from "./ss";
import {
  errorText,
  type AtprotoCollection,
  type AtprotoIdentity,
  type AtprotoSiteStatus,
  type Bridge,
  type LiveCheck,
  type SiteSummary,
} from "@pressroom/bridge";

/** Settings > This site > Atproto: turn publishing to Standard.site on, change it, or off. */
export function SiteAtproto({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [status, setStatus] = useState<AtprotoSiteStatus | null>(null);
  const [identities, setIdentities] = useState<AtprotoIdentity[]>([]);
  const [identityId, setIdentityId] = useState("");
  const [url, setUrl] = useState("");
  const [name, setName] = useState(site.name);
  const [description, setDescription] = useState("");
  const [collections, setCollections] = useState<Record<string, AtprotoCollection>>({});
  const [live, setLive] = useState<LiveCheck | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const online = useOnline();

  const show = useCallback((st: AtprotoSiteStatus) => {
    setStatus(st);
    const a = st.settings ?? st.suggestion;
    setUrl(a.url);
    setCollections(a.collections);
    if (st.name) setName(st.name);
    setDescription(st.description ?? "");
  }, []);
  useEffect(() => {
    void Promise.all([bridge.atprotoStatus(site.id), bridge.listAtproto()]).then(
      ([st, ids]) => {
        show(st);
        setIdentities(ids);
        setIdentityId((cur) => cur || ids[0]?.id || "");
      },
      (e) => setError(errorText(e)),
    );
  }, [bridge, site.id, show]);

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(explain(e, "Changing the atproto settings"));
    } finally {
      setBusy(false);
    }
  };
  const input = () => ({ identityId, url, name, description, collections });
  const on = status?.settings;

  const [setup, setSetup] = useState(false);
  const [confirmOff, setConfirmOff] = useState(false);
  const turnOff = () => {
    setConfirmOff(false);
    void run(async () => {
      await bridge.disableAtproto(site.id);
      show(await bridge.atprotoStatus(site.id));
      setLive(null);
      setSetup(false);
      onChanged();
    });
  };

  if (!status)
    return (
      <Sec title="Publish to atproto">
        {error ? (
          <Note tone="r" role="alert">
            {error}
          </Note>
        ) : (
          <Card>
            <Row>
              <span className="pr-muted">Loading…</span>
            </Row>
          </Card>
        )}
      </Sec>
    );
  const showForm = !!on || setup;
  return (
    <Sec
      title="Publish to atproto"
      desc="Write a Standard.site document for each post you publish from this site."
    >
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <OfflineNote online={online} needs="Changing the atproto settings" />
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
                  show(await bridge.atprotoStatus(site.id));
                  onChanged();
                })
              }
            >
              Turn off atproto
            </button>
          }
        >
          This site's atproto settings are invalid, so nothing is published to atproto:{" "}
          {status.error}
        </Note>
      )}
      <Card>
        <Row
          sub={
            on
              ? `On. Each publish also writes a record to your PDS${status.handle ? ` as @${status.handle}` : ""}.`
              : identities.length === 0
                ? "Off. Sign in with an atproto account in the atproto tab first."
                : "Off. Publishing only pushes to the host."
          }
          action={
            <Toggle
              on={showForm}
              label="Publish to atproto"
              disabled={busy || !online || (!on && identities.length === 0)}
              onChange={(v) => (v ? setSetup(true) : on ? setConfirmOff(true) : setSetup(false))}
            />
          }
        >
          <b>Standard.site documents</b>
        </Row>
        {on && !status.identityId && (
          <Row>
            <span className="pr-muted">
              Sign in as this account in the atproto tab to publish from this device.
            </span>
          </Row>
        )}
        {showForm && (
          <form
            onSubmit={(ev) => {
              ev.preventDefault();
              void run(async () => {
                show(
                  on
                    ? await bridge.updateAtproto(site.id, input())
                    : await bridge.enableAtproto(site.id, input()),
                );
                onChanged();
                setSetup(false);
              });
            }}
          >
            <div className="ss-grid2">
              {!on && (
                <label>
                  Account
                  <select
                    className="ss-inp"
                    value={identityId}
                    onChange={(ev) => setIdentityId(ev.target.value)}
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
                  value={url}
                  onChange={(ev) => setUrl(ev.target.value)}
                  placeholder="https://example.com"
                />
              </label>
              <label>
                Name
                <input
                  className="ss-inp"
                  value={name}
                  onChange={(ev) => setName(ev.target.value)}
                />
              </label>
              <label>
                Description
                <input
                  className="ss-inp"
                  value={description}
                  onChange={(ev) => setDescription(ev.target.value)}
                />
              </label>
            </div>
            {Object.entries(collections).map(([c, v]) => (
              <Row key={c} k={c}>
                <span className="ss-inline-pair">
                  <select
                    className="ss-inp"
                    aria-label={`Publish ${c}`}
                    value={v.publish}
                    onChange={(ev) =>
                      setCollections({
                        ...collections,
                        [c]: { ...v, publish: ev.target.value as AtprotoCollection["publish"] },
                      })
                    }
                  >
                    <option value="all">every published entry</option>
                    <option value="explicit">only entries that opt in</option>
                  </select>
                  <input
                    className="ss-inp m"
                    aria-label={`Address for ${c}`}
                    value={v.url}
                    onChange={(ev) =>
                      setCollections({ ...collections, [c]: { ...v, url: ev.target.value } })
                    }
                  />
                </span>
              </Row>
            ))}
            <Row
              action={
                <button
                  type="submit"
                  className="pr-primary"
                  disabled={busy || !online || (!on && !identityId)}
                >
                  {on ? "Save atproto settings" : "Turn on atproto"}
                </button>
              }
            >
              <span className="pr-muted">
                {on
                  ? "Changes are committed with the site."
                  : "Turning it on commits a publication record."}
              </span>
            </Row>
          </form>
        )}
      </Card>
      {on && (
        <>
          <Card>
            <Row
              sub={
                <>
                  The app commits <code>{on.wellKnown}</code>, which your site serves as{" "}
                  <code>/.well-known/site.standard.publication</code>. Each entry page should carry
                  this tag in its <code>&lt;head&gt;</code>:
                </>
              }
            >
              <b>Link your site to the publication</b>
            </Row>
            <pre className="ss-pre">{`<link rel="site.standard.document" href="{{ .Params.${on.key}.uri }}">`}</pre>
            <Row
              action={
                <button
                  type="button"
                  disabled={busy || !online}
                  onClick={() =>
                    void run(async () => setLive(await bridge.checkAtprotoLive(site.id)))
                  }
                >
                  Check live site
                </button>
              }
            >
              {live ? (
                <span role="status">
                  {live.ok ? "✓ " : "✗ "}
                  {live.url}: {live.detail}
                </span>
              ) : (
                <span className="pr-muted">Confirm the live site serves it.</span>
              )}
            </Row>
          </Card>
        </>
      )}
      {confirmOff && (
        <div
          role="alertdialog"
          aria-labelledby="pr-atp-off"
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setConfirmOff(false)}
        >
          <p id="pr-atp-off">
            Stop publishing this site to atproto? The publication record is deleted; documents
            already published stay.
          </p>
          <button type="button" autoFocus onClick={() => setConfirmOff(false)}>
            Cancel
          </button>
          <button type="button" className="pr-danger" onClick={turnOff}>
            Turn off atproto
          </button>
        </div>
      )}
    </Sec>
  );
}
