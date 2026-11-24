import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Chip, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type BuildMarker, type SiteSummary } from "@pressroom/bridge";

function useMarker(bridge: Bridge, siteId: string) {
  const [m, setM] = useState<BuildMarker | null>(null);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      setM(await bridge.getBuildMarker(siteId));
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, siteId]);
  useEffect(() => {
    void load();
  }, [load]);
  return { m, setM, error, setError, load };
}

/** Settings > General > Live site address: where the deployed site is served from. Used by the deploy check, the feed and SEO (ADR 0050). */
export function LiveAddress({
  bridge,
  site,
  onChanged,
  bare,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged?(): void;
  /** Only the address row, for a card that holds other rows too. */
  bare?: boolean;
}) {
  const { m, setM, error, setError } = useMarker(bridge, site.id);
  const [busy, setBusy] = useState(false);
  const [address, setAddress] = useState(site.liveUrl ?? "");
  const [saved, setSaved] = useState(false);
  const [kept, setKept] = useState(site.liveUrl ?? "");
  if (!m)
    return error ? (
      <Note tone="r" role="alert">
        {error}
      </Note>
    ) : null;
  const save = async (value: string) => {
    setBusy(true);
    setError("");
    setSaved(false);
    try {
      await bridge.setLiveUrl(site.id, value);
      setM(await bridge.getBuildMarker(site.id));
      setAddress(value.trim());
      setKept(value.trim());
      setSaved(true);
      // A new address is a new site icon; best effort.
      if (value.trim()) await bridge.refreshSiteIcon(site.id).catch(() => undefined);
      onChanged?.(); // the SEO and feed settings offer this address too
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const changed = address.trim() !== kept;
  const row = (
    <div className="ss-rw dc-address">
      <label htmlFor="dc-live">Live site address</label>
      <span className="dc-field">
        <input
          id="dc-live"
          className="ss-inp m"
          value={address}
          placeholder={m.configUrl || "https://example.com/"}
          onChange={(e) => {
            setAddress(e.target.value);
            setSaved(false);
          }}
        />
        <button
          type="button"
          className="ss-self"
          disabled={busy || !changed}
          onClick={() => void save(address)}
        >
          Save
        </button>
      </span>
      <small role={saved ? "status" : undefined}>
        {saved ? (
          "Saved on this device."
        ) : m.siteUrl ? (
          address.trim() ? (
            "The deploy check, feed check, SEO and the site's icon use it. Empty goes back to the site's config."
          ) : (
            <>
              Using the site's config: <span className="ss-mono">{m.configUrl}</span>
            </>
          )
        ) : m.supported && m.on ? (
          "Set the address the site is served from, or the app can't see when a publish is live."
        ) : (
          "The site's config has no address. Set one so the app can look at the live site."
        )}
      </small>
      {bare && error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
    </div>
  );
  if (bare)
    return (
      <Row
        k="Live site"
        sub={
          saved
            ? "Saved on this device."
            : "The deploy check, feed check, SEO and the icon use it. Empty goes back to the site's config."
        }
        action={
          <button
            type="button"
            className="ss-self"
            disabled={busy || !changed}
            onClick={() => void save(address)}
          >
            Save
          </button>
        }
      >
        <input
          aria-label="Live site address"
          className="ss-inp m"
          value={address}
          placeholder={m.configUrl || "https://example.com/"}
          onChange={(e) => {
            setAddress(e.target.value);
            setSaved(false);
          }}
        />
        {error && (
          <Note tone="r" role="alert">
            {error}
          </Note>
        )}
      </Row>
    );
  return (
    <Sec
      title="Live site"
      desc="Where the deployed site is served from. The deploy check, the feed check and SEO use it. Kept on this device."
    >
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <Card>{row}</Card>
    </Sec>
  );
}

/** Settings > Deploy > Build marker: a file every publish rewrites that the live site serves, so the app can see the deploy land on any host (ADR 0050). */
export function BuildMarkerCard({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const { m, setM, error, setError } = useMarker(bridge, site.id);
  const [busy, setBusy] = useState(false);
  const online = useOnline();
  if (!m)
    return error ? (
      <Note tone="r" role="alert">
        {error}
      </Note>
    ) : null;
  const toggle = async () => {
    setBusy(true);
    setError("");
    try {
      setM(await bridge.saveBuildMarker(site.id, !m.on));
    } catch (e) {
      setError(explain(e, "Changing the deploy check"));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Sec
      title="Deploy check"
      desc="Shows when a publish is live, on any host. Each publish rewrites a small file the site serves; the app waits for the live site to serve the new one."
    >
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <OfflineNote online={online} needs="Changing the deploy check" />
      <Card>
        <Row
          sub={
            m.supported ? (
              <>
                Served at <span className="ss-mono">{m.path}</span>, kept in{" "}
                <span className="ss-mono">{m.file}</span>
              </>
            ) : (
              "The app can't place a file like this for this kind of site."
            )
          }
          action={
            m.supported && (
              <button
                type="button"
                className="ss-self"
                disabled={busy || !online}
                onClick={() => void toggle()}
              >
                {m.on ? "Turn off" : "Turn on"}
              </button>
            )
          }
        >
          <b>Build marker</b> <Chip tone={m.on ? "g" : "n"}>{m.on ? "On" : "Off"}</Chip>
        </Row>
        {m.supported && !m.siteUrl && m.on && (
          <Row>
            <span className="pr-muted">
              Set the live site address in General so the app can see the marker.
            </span>
          </Row>
        )}
      </Card>
    </Sec>
  );
}
