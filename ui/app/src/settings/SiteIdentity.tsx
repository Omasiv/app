import { useEffect, useState } from "react";
import { errorText, type Bridge, type SiteSummary } from "@pressroom/bridge";
import { Card, Field, Section, toast } from "@pressroom/components";
import { LiveAddress } from "./DeployCheck";

/** Settings > General: what the site is called in the app, and its icon from the live address. */
export function SiteIdentity({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [name, setName] = useState(site.name);
  useEffect(() => setName(site.name), [site.name]);
  const [busy, setBusy] = useState(false);
  const saveName = () => {
    const v = name.trim();
    if (!v || v === site.name) return setName(site.name);
    void bridge.setSiteName(site.id, v).then(
      () => {
        toast({ title: "Name saved", kind: "success" });
        onChanged();
      },
      (e) => toast({ title: errorText(e), kind: "error" }),
    );
  };
  const refresh = () => {
    setBusy(true);
    void bridge
      .refreshSiteIcon(site.id)
      .then(
        () => {
          toast({ title: "Icon updated", kind: "success" });
          onChanged();
        },
        (e) => toast({ title: errorText(e), kind: "error" }),
      )
      .finally(() => setBusy(false));
  };
  return (
    <Section
      title="Site"
      description="How the site shows in the app and where it's served from. Kept on this device."
    >
      <Card>
        <Field label="Name">
          <input
            aria-label="Site name"
            className="ss-inp m"
            value={name}
            onChange={(e) => setName(e.target.value)}
            onBlur={saveName}
            onKeyDown={(e) => {
              if (e.key === "Enter") saveName();
              if (e.key === "Escape") setName(site.name);
            }}
          />
        </Field>
        <LiveAddress bridge={bridge} site={site} onChanged={onChanged} bare />
        <Field
          label="Icon"
          help={
            site.liveUrl
              ? `The favicon of ${site.liveUrl.replace(/^https?:\/\//, "").replace(/\/$/, "")}.`
              : "Set the live site address above to fetch it."
          }
          action={
            <button type="button" disabled={!site.liveUrl || busy} onClick={refresh}>
              {busy ? "Fetching…" : site.icon ? "Refresh" : "Fetch icon"}
            </button>
          }
        >
          {site.icon ? (
            <img src={site.icon} alt="" className="ss-site-icon" />
          ) : (
            <span className="pr-muted">None yet</span>
          )}
        </Field>
      </Card>
    </Section>
  );
}
