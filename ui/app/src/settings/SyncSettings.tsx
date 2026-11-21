import { Card, Row, Sec } from "./ss";
import { CADENCES, type SyncCadenceId } from "../sync/cadence";

export interface SyncSettingsProps {
  cadence: SyncCadenceId;
  onCadence(id: SyncCadenceId): void;
}

/** Settings > Sync & offline: how often the app syncs in the background (this device). */
export function SyncSettings({ cadence, onCadence }: SyncSettingsProps) {
  return (
    <section aria-label="Sync">
      <p>
        Your saves are kept on this device first and sent to your host in the background, so saving
        is instant and works offline.
      </p>
      <fieldset role="radiogroup" aria-label="Background sync" className="pr-group">
        <legend>Background sync</legend>
        {Object.values(CADENCES).map((c) => (
          <label key={c.id} className="pr-radio">
            <input
              type="radio"
              name="sync-cadence"
              checked={cadence === c.id}
              onChange={() => onCadence(c.id)}
            />
            <strong>{c.label}</strong>
            <span className="pr-muted">{c.description}</span>
          </label>
        ))}
        <p className="pr-muted">
          This applies to this device. Publishing always goes to your host straight away.
        </p>
      </fieldset>
      <Sec title="Offline" desc="What happens without a connection.">
        <Card>
          <Row>
            Saves are always local and work offline. Publish is the one action that talks to your
            host; when you're offline it waits and goes when you're back.
          </Row>
        </Card>
      </Sec>
    </section>
  );
}
