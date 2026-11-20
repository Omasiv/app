import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Chip, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type BuildMarker, type SiteSummary } from "@pressroom/bridge";

/** Settings > Site > Deploy check: a file every publish rewrites that the live site serves, so the app can see the deploy land on any host (ADR 0050). */
export function DeployCheck({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const [m, setM] = useState<BuildMarker | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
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
        {m.supported && !m.siteUrl && <Row><span className="pr-muted">The site's address isn't in its config, so the app can't look at the live site yet.</span></Row>}
      </Card>
    </Sec>
  );
}
