import { useEffect, useState } from "react";
import { errorText, type Bridge, type SiteIcon, type SiteSummary } from "@pressroom/bridge";
import { Badge, Button, Panel, Dialog, Field, Section, toast } from "@pressroom/components";
import { formatSize } from "../media/mediaFacts";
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
  const [choices, setChoices] = useState<SiteIcon[] | null>(null);
  const keep = (data: string) =>
    bridge.setSiteIcon(site.id, data).then(
      () => {
        toast({ title: "Icon updated", kind: "success" });
        setChoices(null);
        onChanged();
      },
      (e) => toast({ title: errorText(e), kind: "error" }),
    );
  // Looks for the site's icons. One that fits is kept at once; more than one, or one that is
  // too large to keep by default, is the person's choice.
  const refresh = () => {
    setBusy(true);
    void bridge
      .findSiteIcons(site.id)
      .then(
        (found) => {
          const only = found.length === 1 ? found[0]! : null;
          if (only && !only.tooLarge) return keep(only.data);
          setChoices(found);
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
      <Panel>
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
            <Button disabled={!site.liveUrl || busy} onPress={refresh}>
              {busy ? "Fetching…" : site.icon ? "Refresh" : "Fetch icon"}
            </Button>
          }
        >
          {site.icon ? (
            <img src={site.icon} alt="" className="ss-site-icon" />
          ) : (
            <span className="pr-muted">None yet</span>
          )}
        </Field>
      </Panel>
      {choices && (
        <Dialog
          open
          width={520}
          title="Choose an icon"
          onOpenChange={(o) => !o && setChoices(null)}
        >
          <ul className="ss-icon-choices">
            {choices.map((c) => (
              <li key={c.url}>
                <img src={c.data} alt="" className="ss-icon-choice-img" />
                <span className="ss-icon-choice-info">
                  <b>{c.url.replace(/^https?:\/\//, "")}</b>
                  <small>
                    {c.type || "image"} · {formatSize(c.size)}
                  </small>
                </span>
                {c.tooLarge && (
                  <span className="ss-icon-choice-flag">
                    <Badge state="warn">Too large</Badge>
                  </span>
                )}
                <Button
                  variant={c.tooLarge ? undefined : "primary"}
                  onPress={() => void keep(c.data)}
                  title={
                    c.tooLarge
                      ? "Over 64 KB. It is kept with the site list on this device and may slow it down."
                      : undefined
                  }
                >
                  {c.tooLarge ? "Add anyway" : "Use this"}
                </Button>
              </li>
            ))}
          </ul>
        </Dialog>
      )}
    </Section>
  );
}
