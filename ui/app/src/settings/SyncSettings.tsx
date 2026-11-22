import type { ReactNode } from "react";
import { Chip, Row } from "./ss";

/** One of the page's three cards, its title and description inside it. */
function SyncCard({ title, desc, children }: { title: string; desc: string; children: ReactNode }) {
  return (
    <section aria-label={title} className="pr-module pr-sync-card">
      <header>
        <h3>{title}</h3>
        <p>{desc}</p>
      </header>
      <div className="pr-sync-body">{children}</div>
    </section>
  );
}
import { CADENCES, type SyncCadenceId } from "../sync/cadence";

export interface SyncSettingsProps {
  cadence: SyncCadenceId;
  onCadence(id: SyncCadenceId): void;
}

/**
 * Settings > Sync & offline (this device). Two kinds of change go to the host differently: drafts
 * sync in the background by the cadence (ADR 0032); changes to the live site wait until you push
 * or publish, so a site with CI builds once (ADR 0062).
 */
export function SyncSettings({ cadence, onCadence }: SyncSettingsProps) {
  return (
    <section aria-label="Sync" className="pr-sync-settings">
      <div className="pr-sync-grid">
        <SyncCard title="Drafts" desc="Kept on this device, sent to your host in the background.">
          <div role="radiogroup" aria-label="Background sync" className="pr-sync-opts">
            {Object.values(CADENCES).map((c) => (
              <label key={c.id} className={`pr-sync-opt${cadence === c.id ? " on" : ""}`}>
                <input
                  type="radio"
                  name="sync-cadence"
                  checked={cadence === c.id}
                  onChange={() => onCadence(c.id)}
                />
                <span className="pr-sync-txt">
                  <strong>{c.label}</strong>
                  <span className="pr-muted">{c.description}</span>
                </span>
              </label>
            ))}
          </div>
        </SyncCard>
        <SyncCard
          title="Changes to your live site"
          desc="Direct saves, settings, media and links. They wait, so your site builds once."
        >
          <Row
            k="Sent"
            sub="Everything waiting goes out together, in one push. Background sync never sends them."
          >
            When you press Push changes, or publish an entry
          </Row>
          <Row k="Waiting" sub="Click it to see what's waiting, push it, or discard it.">
            Shown in the corner as <Chip tone="a">↑ 2</Chip> next to the sync status
          </Row>
          <Row
            k="Others' edits"
            sub="If someone changed the same file, you choose: keep yours or use theirs."
          >
            Each sync brings in changes made elsewhere and keeps yours on top
          </Row>
        </SyncCard>
        <SyncCard title="Offline" desc="What works without a connection.">
          <Row k="Works">Saving drafts, direct saves and settings changes</Row>
          <Row k="Waits" sub="It goes when you're back online.">
            Publish
          </Row>
          <Row k="Needs a connection">Push changes</Row>
        </SyncCard>
      </div>
      <p className="pr-muted">These settings apply to this device only.</p>
    </section>
  );
}
