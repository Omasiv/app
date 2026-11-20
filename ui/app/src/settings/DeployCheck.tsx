import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Chip, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type BuildMarker, type SiteSummary } from "@pressroom/bridge";

/** Settings > Site > Deploy check: a file every publish rewrites that the live site serves, so the app can see the deploy land on any host (ADR 0050). */
export function DeployCheck({ bridge, site, onChanged }: { bridge: Bridge; site: SiteSummary; onChanged?(): void }) {
  const [m, setM] = useState<BuildMarker | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [address, setAddress] = useState(site.liveUrl ?? "");
  const [savedAddress, setSavedAddress] = useState(false);
  const [kept, setKept] = useState(site.liveUrl ?? "");
  const online = useOnline();
  const load = useCallback(async () => {
    try { setM(await bridge.getBuildMarker(site.id)); } catch (e) { setError(errorText(e)); }
  }, [bridge, site.id]);
  useEffect(() => { void load(); }, [load]);

  if (!m) return error ? <Note tone="r" role="alert">{error}</Note> : null;
  const toggle = async () => {
    setBusy(true);
    setError("");
    try { setM(await bridge.saveBuildMarker(site.id, !m.on)); } catch (e) { setError(explain(e, "Changing the deploy check")); } finally { setBusy(false); }
  };
  const saveAddress = async (value: string) => {
    setBusy(true);
    setError("");
    setSavedAddress(false);
    try {
      await bridge.setLiveUrl(site.id, value);
      setM(await bridge.getBuildMarker(site.id));
      setAddress(value.trim());
      setKept(value.trim());
      setSavedAddress(true);
      onChanged?.(); // the SEO and feed settings offer this address too
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  const changed = address.trim() !== kept;
  return (
    <Sec title="Deploy check" desc="Shows when a publish is live, on any host. Each publish rewrites a small file the site serves; the app waits for the live site to serve the new one.">
      {error && <Note tone="r" role="alert">{error}</Note>}
      <OfflineNote online={online} needs="Changing the deploy check" />
      <Card>
        <Row
          sub={m.supported ? <>Served at <span className="ss-mono">{m.path}</span>, kept in <span className="ss-mono">{m.file}</span></> : "The app can't place a file like this for this kind of site."}
          action={m.supported && <button type="button" className="ss-self" disabled={busy || !online} onClick={() => void toggle()}>{m.on ? "Turn off" : "Turn on"}</button>}
        >
          <b>Build marker</b> <Chip tone={m.on ? "g" : "n"}>{m.on ? "On" : "Off"}</Chip>
        </Row>
        <div className="ss-rw dc-address">
          <label htmlFor="dc-live">Live site address</label>
          <span className="dc-field">
            <input id="dc-live" className="ss-inp m" value={address} placeholder={m.configUrl || "https://example.com/"} onChange={(e) => { setAddress(e.target.value); setSavedAddress(false); }} />
            <button type="button" className="ss-self" disabled={busy || !changed} onClick={() => void saveAddress(address)}>Save</button>
          </span>
          <small role={savedAddress ? "status" : undefined}>
            {savedAddress ? "Saved on this device."
              : m.siteUrl ? (address.trim() ? "Used for the deploy check on this device. Empty goes back to the site's config." : <>Using the site's config: <span className="ss-mono">{m.configUrl}</span></>)
              : m.supported && m.on ? "Set the address the site is served from, or the app can't see when a publish is live." : "The site's config has no address. Set one so the app can look at the live site."}
          </small>
        </div>
      </Card>
    </Sec>
  );
}
