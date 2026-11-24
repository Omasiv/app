import { Badge, Field } from "@pressroom/components";
import type { ReactNode } from "react";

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
          <Field
            label="Sent"
            help="Everything waiting goes out together, in one push. Background sync never sends them."
          >
            When you press Push changes, or publish an entry
          </Field>
          <Field label="Waiting" help="Click it to see what's waiting, push it, or discard it.">
            Shown in the corner as <Badge state="warn">↑ 2</Badge> next to the sync status
          </Field>
          <Field
            label="Others' edits"
            help="If someone changed the same file, you choose: keep yours or use theirs."
          >
            Each sync brings in changes made elsewhere and keeps yours on top
          </Field>
        </SyncCard>
        <SyncCard title="Offline" desc="What works without a connection.">
          <Field label="Works">Saving drafts, direct saves and settings changes</Field>
          <Field label="Waits" help="It goes when you're back online.">
            Publish
          </Field>
          <Field label="Needs a connection">Push changes</Field>
        </SyncCard>
      </div>
      <p className="pr-muted">These settings apply to this device only.</p>
    </section>
  );
}
