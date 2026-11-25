import {
  Button,
  Panel,
  Field,
  Notice,
  Section,
  StatusBadge,
  Switch,
  toast,
} from "@pressroom/components";
import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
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
  const [kept, setKept] = useState(site.liveUrl ?? "");
  if (!m) return error ? <Notice kind="error">{error}</Notice> : null;
  const save = async (value: string) => {
    setBusy(true);
    setError("");
    try {
      await bridge.setLiveUrl(site.id, value);
      setM(await bridge.getBuildMarker(site.id));
      setAddress(value.trim());
      setKept(value.trim());
      toast({ title: "Live address saved", kind: "success" });
      // A new address is a new site icon; best effort.
      if (value.trim()) await bridge.refreshSiteIcon(site.id).catch(() => undefined);
      onChanged?.(); // the SEO and feed settings offer this address too
    } catch (e) {
      toast({ title: errorText(e), kind: "error" });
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
          }}
        />
        <Button disabled={busy || !changed} onPress={() => void save(address)}>
          Save
        </Button>
      </span>
      <small>
        {m.siteUrl ? (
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
      {bare && error && <Notice kind="error">{error}</Notice>}
    </div>
  );
  if (bare)
    return (
      <Field
        label="Live site"
        help={
          "The deploy check, feed check, SEO and the icon use it. Empty goes back to the site's config."
        }
        action={
          <Button disabled={busy || !changed} onPress={() => void save(address)}>
            Save
          </Button>
        }
      >
        <input
          aria-label="Live site address"
          className="ss-inp m"
          value={address}
          placeholder={m.configUrl || "https://example.com/"}
          onChange={(e) => {
            setAddress(e.target.value);
          }}
        />
        {error && <Notice kind="error">{error}</Notice>}
      </Field>
    );
  return (
    <Section
      title="Live site"
      description="Where the deployed site is served from. The deploy check, the feed check and SEO use it. Kept on this device."
    >
      {error && <Notice kind="error">{error}</Notice>}
      <Panel>{row}</Panel>
    </Section>
  );
}

/** Settings > Deploy > Build marker: a file every publish rewrites that the live site serves, so the app can see the deploy land on any host (ADR 0050). */
export function BuildMarkerCard({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const { m, setM, error, setError } = useMarker(bridge, site.id);
  const [busy, setBusy] = useState(false);
  const online = useOnline();
  if (!m) return error ? <Notice kind="error">{error}</Notice> : null;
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
    <Section
      title="Deploy check"
      description="Shows when a publish is live, on any host. Each publish rewrites a small file the site serves; the app waits for the live site to serve the new one."
    >
      {error && <Notice kind="error">{error}</Notice>}
      <OfflineNote online={online} needs="Changing the deploy check" />
      <Panel>
        <Field
          help={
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
              <Switch
                label="Build marker"
                hideLabel
                checked={m.on}
                disabled={busy || !online}
                onChange={() => void toggle()}
              />
            )
          }
        >
          <span className="pr-name-line">
            <b>Build marker</b>
            <StatusBadge state={m.on ? "published" : "neutral"}>{m.on ? "On" : "Off"}</StatusBadge>
          </span>
        </Field>
        {m.supported && !m.siteUrl && m.on && (
          <Field>
            <span className="pr-muted">
              Set the live site address in General so the app can see the marker.
            </span>
          </Field>
        )}
      </Panel>
    </Section>
  );
}
