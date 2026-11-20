import { useState } from "react";
import { errorText, type Bridge, type SaveHistory, type SiteSummary } from "@pressroom/bridge";
import { Card, Row, Sec } from "./ss";
import { CADENCES, type SyncCadenceId } from "../sync/cadence";

const HISTORY: { id: SaveHistory; label: string; description: string }[] = [
  { id: "each", label: "Keep every save", description: "Every save becomes a commit on your host, so a file's history shows each change. The default." },
  { id: "squash", label: "One commit per sync", description: "Saves that have not been sent yet replace each other, so a sync sends one commit however many saves there were. A tidier history, less detail." },
];

export interface SyncSettingsProps {
  bridge: Bridge;
  site?: SiteSummary;
  cadence: SyncCadenceId;
  onCadence(id: SyncCadenceId): void;
  /** The site's choice changed; reload the sites. */
  onSitesChanged(): void;
}

/** Settings > Sync: how often the app syncs in the background, and how a site's saves are kept. */
export function SyncSettings({ bridge, site, cadence, onCadence, onSitesChanged }: SyncSettingsProps) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const history = site?.saveHistory ?? "each";
  const choose = async (mode: SaveHistory) => {
    if (!site || mode === history) return;
    setBusy(true);
    setError("");
    try {
      await bridge.setSaveHistory(site.id, mode);
      onSitesChanged();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-label="Sync">
      <p>Your saves are kept on this device first and sent to your host in the background, so saving is instant and works offline.</p>
      <fieldset role="radiogroup" aria-label="Background sync" className="pr-group">
        <legend>Background sync</legend>
        {Object.values(CADENCES).map((c) => (
          <label key={c.id} className="pr-radio">
            <input type="radio" name="sync-cadence" checked={cadence === c.id} onChange={() => onCadence(c.id)} />
            <strong>{c.label}</strong>
            <span className="pr-muted">{c.description}</span>
          </label>
        ))}
        <p className="pr-muted">This applies to this device. Publishing always goes to your host straight away.</p>
      </fieldset>
      {site && (
        <fieldset role="radiogroup" aria-label="How saves are kept" className="pr-group" disabled={busy}>
          <legend>How saves are kept</legend>
          {HISTORY.map((h) => (
            <label key={h.id} className="pr-radio">
              <input type="radio" name="save-history" checked={history === h.id} onChange={() => void choose(h.id)} />
              <strong>{h.label}</strong>
              <span className="pr-muted">{h.description}</span>
            </label>
          ))}
          <p className="pr-muted">For {site.name}, on this device. Saves already sent are never rewritten.</p>
          {error && <p role="alert" className="pr-error">{error}</p>}
        </fieldset>
      )}
      <Sec title="Offline" desc="What happens without a connection.">
        <Card>
          <Row>Saves are always local and work offline. Publish is the one action that talks to your host; when you're offline it waits and goes when you're back.</Row>
        </Card>
      </Sec>
    </section>
  );
}
