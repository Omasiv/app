import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Note, Row, Sec, Toggle } from "./ss";
import {
  errorText,
  type Bridge,
  type FediverseCollection,
  type FediverseIdentity,
  type FediverseSiteStatus,
  type SiteSummary,
} from "@pressroom/bridge";

/** Settings > This site > Publishing: post entries to a fediverse account, per collection. */
export function SiteFediverse({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [status, setStatus] = useState<FediverseSiteStatus | null>(null);
  const [identities, setIdentities] = useState<FediverseIdentity[]>([]);
  const [identityId, setIdentityId] = useState("");
  const [url, setUrl] = useState("");
  const [collections, setCollections] = useState<Record<string, FediverseCollection>>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [setup, setSetup] = useState(false);
  const [confirmOff, setConfirmOff] = useState(false);
  const online = useOnline();

  const show = useCallback((st: FediverseSiteStatus) => {
    setStatus(st);
    const f = st.settings ?? st.suggestion;
    setUrl(f.url);
    setCollections(f.collections);
  }, []);
  useEffect(() => {
    void Promise.all([bridge.getFediverseSettings(site.id), bridge.listFediverse()]).then(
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
      setError(explain(e, "Changing the fediverse settings"));
    } finally {
      setBusy(false);
    }
  };
  const on = status?.settings;
  const turnOff = () => {
    setConfirmOff(false);
    void run(async () => {
      await bridge.disableFediverse(site.id);
      show(await bridge.getFediverseSettings(site.id));
      setSetup(false);
      onChanged();
    });
  };

  if (!status)
    return (
      <Sec title="Post to the fediverse">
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
      title="Post to the fediverse"
      desc="Post a published entry to your account on Mastodon or a compatible server, and see its replies."
    >
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <OfflineNote online={online} needs="Changing the fediverse settings" />
      {status.problem && (
        <Note
          tone="a"
          action={
            <button
              type="button"
              disabled={busy || !online}
              onClick={() =>
                void run(async () => {
                  await bridge.disableFediverse(site.id);
                  show(await bridge.getFediverseSettings(site.id));
                  onChanged();
                })
              }
            >
              Turn off fediverse posting
            </button>
          }
        >
          This site's fediverse settings are invalid, so nothing is posted: {status.problem}
        </Note>
      )}
      <Card>
        <Row
          sub={
            on
              ? `On. You choose when to post an entry${status.identity ? `, as ${status.identity.acct}` : ""}.`
              : identities.length === 0
                ? "Off. Sign in with a fediverse account in Services first."
                : "Off. Nothing is posted."
          }
          action={
            <Toggle
              on={showForm}
              label="Post to the fediverse"
              disabled={busy || !online || (!on && identities.length === 0)}
              onChange={(v) => (v ? setSetup(true) : on ? setConfirmOff(true) : setSetup(false))}
            />
          }
        >
          <b>Posts on your account</b>
        </Row>
        {on && !status.identity && (
          <Row>
            <span className="pr-muted">
              Sign in as {on.acct} in Services to post from this device.
            </span>
          </Row>
        )}
        {showForm && (
          <form
            onSubmit={(ev) => {
              ev.preventDefault();
              void run(async () => {
                show(
                  await bridge.saveFediverseSettings(site.id, {
                    identityId: on ? "" : identityId,
                    url,
                    collections,
                  }),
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
                        {x.acct}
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
            </div>
            {Object.entries(collections).map(([c, v]) => (
              <Row key={c} k={c}>
                <span className="ss-inline-pair">
                  <select
                    className="ss-inp"
                    aria-label={`Post ${c}`}
                    value={v.post}
                    onChange={(ev) =>
                      setCollections({
                        ...collections,
                        [c]: { ...v, post: ev.target.value as FediverseCollection["post"] },
                      })
                    }
                  >
                    <option value="off">don't post</option>
                    <option value="explicit">post entries I choose</option>
                  </select>
                  <select
                    className="ss-inp"
                    aria-label={`Visibility for ${c}`}
                    value={v.visibility}
                    onChange={(ev) =>
                      setCollections({
                        ...collections,
                        [c]: {
                          ...v,
                          visibility: ev.target.value as FediverseCollection["visibility"],
                        },
                      })
                    }
                  >
                    <option value="public">public</option>
                    <option value="unlisted">unlisted</option>
                  </select>
                  <input
                    className="ss-inp m"
                    aria-label={`Address for ${c}`}
                    value={v.url}
                    onChange={(ev) =>
                      setCollections({ ...collections, [c]: { ...v, url: ev.target.value } })
                    }
                  />
                  <input
                    className="ss-inp m"
                    aria-label={`Template for ${c}`}
                    value={v.template.replace(/\n/g, "\\n")}
                    onChange={(ev) =>
                      setCollections({
                        ...collections,
                        [c]: { ...v, template: ev.target.value.replace(/\\n/g, "\n") },
                      })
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
                  {on ? "Save fediverse settings" : "Turn on fediverse posting"}
                </button>
              }
            >
              <span className="pr-muted">
                Templates use {"{title} {url} {summary} {tags}"}; {"{url}"} is required. Changes are
                committed with the site.
              </span>
            </Row>
          </form>
        )}
      </Card>
      {confirmOff && (
        <div
          role="alertdialog"
          aria-labelledby="pr-fed-off"
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setConfirmOff(false)}
        >
          <p id="pr-fed-off">
            Stop posting this site's entries to the fediverse? Posts already made stay, and entries
            keep their links to them.
          </p>
          <button type="button" autoFocus onClick={() => setConfirmOff(false)}>
            Cancel
          </button>
          <button type="button" className="pr-danger" onClick={turnOff}>
            Turn off posting
          </button>
        </div>
      )}
    </Sec>
  );
}
