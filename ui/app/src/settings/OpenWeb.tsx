import { useCallback, useEffect, useState } from "react";
import {
  errorText,
  type AtprotoIdentity,
  type AtprotoSiteStatus,
  type Bridge,
  type BlueskyCollection,
  type BlueskySiteStatus,
  type DevtoCollection,
  type DevtoIdentity,
  type DevtoSiteStatus,
  type FediverseCollection,
  type FediverseIdentity,
  type FediverseSiteStatus,
  type MicropubCollection,
  type MicropubIdentity,
  type MicropubSiteStatus,
  type SiteSummary,
} from "@pressroom/bridge";
import { CrossPostPanel, type CrossColl } from "./CrossPostPanel";
import { DestRow, type DestTone } from "./DestRow";
import { LinkPanel, StandardSitePanel } from "./StandardSitePanel";
import { Card, Note, Sec } from "./ss";

type Key = "std" | "link" | "bsky" | "fedi" | "micro" | "dev";

interface Loaded {
  atp: AtprotoSiteStatus;
  bs: BlueskySiteStatus;
  fd: FediverseSiteStatus;
  mp: MicropubSiteStatus;
  dt: DevtoSiteStatus;
  atpIds: AtprotoIdentity[];
  fedIds: FediverseIdentity[];
  mpIds: MicropubIdentity[];
  dtIds: DevtoIdentity[];
  /** Each collection's field names, offered as post text values. */
  fieldNames: Record<string, string[]>;
}

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;
const asColl = (
  c: BlueskyCollection | FediverseCollection | MicropubCollection | DevtoCollection,
): CrossColl => ({
  ...c,
});

/** Settings > Open web: how this site's entries reach the open web (Publish) and where they are announced (Cross-post). */
export function OpenWeb({
  bridge,
  site,
  onChanged,
  onOpenServices,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
  onOpenServices(): void;
}) {
  const [data, setData] = useState<Loaded | null>(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState<Key | "">("");
  const [dirty, setDirty] = useState(false);
  const [asking, setAsking] = useState<Key | "" | null>(null);
  const [version, setVersion] = useState(0);

  const load = useCallback(async () => {
    const [atp, bs, fd, mp, dt, atpIds, fedIds, mpIds, dtIds] = await Promise.all([
      bridge.atprotoStatus(site.id),
      bridge.getBlueskySettings(site.id),
      bridge.getFediverseSettings(site.id),
      bridge.getMicropubSettings(site.id),
      bridge.getDevtoSettings(site.id),
      bridge.listAtproto(),
      bridge.listFediverse(),
      bridge.listMicropub(),
      bridge.listDevto(),
    ]);
    const fieldNames: Record<string, string[]> = {};
    for (const c of (await bridge.getSchema(site.id).catch(() => null))?.collections ?? []) {
      fieldNames[c.name] = c.fields.map((f) => f.name);
    }
    setData({ atp, bs, fd, mp, dt, atpIds, fedIds, mpIds, dtIds, fieldNames });
  }, [bridge, site.id]);
  useEffect(() => {
    void load().catch((e) => setError(errorText(e)));
  }, [load]);
  const saved = useCallback(async () => {
    await load();
    setVersion((v) => v + 1);
    onChanged();
  }, [load, onChanged]);

  const request = (k: Key) => {
    const next = open === k ? "" : k;
    if (dirty) setAsking(next);
    else setOpen(next);
  };

  if (!data) {
    return error ? (
      <Note tone="r" role="alert">
        {error}
      </Note>
    ) : (
      <p className="pr-status">Loading…</p>
    );
  }
  const { atp, bs, fd, mp, dt, atpIds, fedIds, mpIds, dtIds, fieldNames } = data;

  const stdOn = !!atp.settings;
  const bsOn = !!bs.settings;
  const bsOut = bsOn && !bs.identity;
  const dtOn = !!dt.settings;
  const dtOut = dtOn && (!dt.identity || !!dt.identity.signedOut);
  const mpOn = !!mp.settings;
  const mpOut = mpOn && (!mp.identity || !!mp.identity.signedOut);
  const fdOn = !!fd.settings;
  const fdOut = fdOn && (!fd.identity || !!fd.identity.signedOut);
  // How a destination posts: the collections that do, and whether on request, on publish or both.
  const posting = (c: Record<string, { post: string }>) => {
    const modes = Object.values(c).map((x) => x.post);
    const auto = modes.filter((m) => m === "auto").length;
    const ask = modes.filter((m) => m === "explicit").length;
    const how =
      auto && ask ? "some automatic" : auto ? "posts automatically" : "ask on each publish";
    return { count: plural(auto + ask, "collection"), how };
  };
  const tone = (on: boolean, out = false): DestTone => (out ? "warn" : on ? "ok" : "off");
  const signInAgain = (
    <button type="button" className="ow-btn ow-sign" onClick={onOpenServices}>
      Sign in again
    </button>
  );
  const bsAcct = bs.identity ? `@${bs.identity.handle}` : (bs.settings?.did ?? "");
  const fdAcct = fd.identity?.acct ?? fd.settings?.acct ?? "";
  const bsPosting = posting(bs.settings?.collections ?? {});
  const fdPosting = posting(fd.settings?.collections ?? {});
  const mpPosting = posting(mp.settings?.collections ?? {});
  const dtPosting = posting(dt.settings?.collections ?? {});
  const mpHost =
    mp.identity?.label ??
    mp.settings?.endpoint.replace(/^https?:\/\//, "").replace(/\/.*$/, "") ??
    "";
  const fdVisibility = Object.values(fd.settings?.collections ?? {}).find(
    (c) => c.post !== "off",
  )?.visibility;

  return (
    <>
      {error && (
        <Note tone="r" role="alert">
          {error}
        </Note>
      )}
      <Sec title="Publish" desc="Write each entry to the open web as a document.">
        <Card className="ow-card">
          <DestRow
            name="Standard.site documents"
            icon="S"
            iconColor="#5b4b8a"
            pill={atp.error ? "Fix needed" : stdOn ? "On" : "Off"}
            tone={atp.error ? "warn" : tone(stdOn)}
            fact={
              stdOn
                ? `${atp.handle ? `@${atp.handle} · ` : ""}${plural(Object.keys(atp.settings!.collections).length, "collection")}`
                : "Write each entry as a Standard.site document"
            }
            button={stdOn ? "Edit" : "Set up"}
            open={open === "std"}
            onToggle={() => request("std")}
          >
            <StandardSitePanel
              key={version}
              bridge={bridge}
              site={site}
              status={atp}
              identities={atpIds}
              onSaved={saved}
              onOpenServices={onOpenServices}
              onDirty={setDirty}
            />
          </DestRow>
          <DestRow
            small
            name="Link your site to the publication"
            pill={stdOn ? "Done" : bsOn || fdOn ? "Needs Standard.site" : "Off"}
            tone={stdOn ? "ok" : bsOn || fdOn ? "warn" : "off"}
            fact={
              stdOn ? "/.well-known file and <head> tag in place" : "Needs Standard.site documents"
            }
            button={stdOn ? "Edit" : "Set up"}
            locked={!stdOn}
            open={open === "link" && stdOn}
            onToggle={() => request("link")}
          >
            {atp.settings && (
              <LinkPanel
                bridge={bridge}
                site={site}
                wellKnown={atp.settings.wellKnown}
                keyName={atp.settings.key}
              />
            )}
          </DestRow>
        </Card>
      </Sec>
      <Sec title="Cross-post" desc="Announce each entry on a social network when you publish it.">
        <Card className="ow-card">
          <DestRow
            name="Bluesky"
            icon="B"
            iconColor="#2252b8"
            pill={bsOut ? "Signed out" : bs.problem ? "Fix needed" : bsOn ? "On" : "Off"}
            tone={bs.problem ? "warn" : tone(bsOn, bsOut)}
            fact={
              bsOn
                ? `${bsAcct} · ${bsPosting.count} · ${bsPosting.how}`
                : atpIds.length === 0
                  ? "No account signed in"
                  : "Post a link to Bluesky when you publish"
            }
            button={bsOn ? "Edit" : "Set up"}
            extra={bsOut ? signInAgain : undefined}
            open={open === "bsky"}
            onToggle={() => request("bsky")}
          >
            <CrossPostPanel
              key={version}
              kind="bluesky"
              name="Bluesky"
              on={bsOn}
              accounts={atpIds.map((x) => ({ id: x.id, label: `@${x.handle}` }))}
              current={bsAcct}
              signedOutAs={bsOut ? bsAcct : undefined}
              noAccount="No Bluesky account on this device."
              initial={{
                url: (bs.settings ?? bs.suggestion).url,
                collections: Object.fromEntries(
                  Object.entries((bs.settings ?? bs.suggestion).collections).map(([k, c]) => [
                    k,
                    asColl(c),
                  ]),
                ),
              }}
              fieldNames={fieldNames}
              preview={(input) => bridge.previewPostTemplate(site.id, input)}
              invalid={bs.problem}
              onOpenServices={onOpenServices}
              onSave={async (input) => {
                await bridge.saveBlueskySettings(site.id, {
                  identityId: input.identityId,
                  url: input.url,
                  collections: input.collections as Record<string, BlueskyCollection>,
                });
                await saved();
              }}
              onTurnOff={async () => {
                await bridge.disableBluesky(site.id);
                setOpen("");
                await saved();
              }}
              onDirty={setDirty}
            />
          </DestRow>
          <DestRow
            name="Fediverse"
            icon="M"
            iconColor="#6a3db5"
            pill={fdOut ? "Signed out" : fd.problem ? "Fix needed" : fdOn ? "On" : "Off"}
            tone={fd.problem ? "warn" : tone(fdOn, fdOut)}
            fact={
              fdOn
                ? `${[fdAcct, fdPosting.count, fdVisibility && (fdVisibility === "unlisted" ? "Unlisted" : "Public"), fdPosting.how].filter(Boolean).join(" · ")}`
                : "Post to Mastodon and compatible servers"
            }
            button={fdOn ? "Edit" : "Set up"}
            extra={fdOut ? signInAgain : undefined}
            open={open === "fedi"}
            onToggle={() => request("fedi")}
          >
            <CrossPostPanel
              key={version}
              kind="fediverse"
              name="Fediverse"
              on={fdOn}
              accounts={fedIds.map((x) => ({ id: x.id, label: x.acct }))}
              current={fdAcct}
              signedOutAs={fdOut ? fdAcct : undefined}
              noAccount="No fediverse account on this device."
              initial={{
                url: (fd.settings ?? fd.suggestion).url,
                collections: Object.fromEntries(
                  Object.entries((fd.settings ?? fd.suggestion).collections).map(([k, c]) => [
                    k,
                    asColl(c),
                  ]),
                ),
              }}
              fieldNames={fieldNames}
              preview={(input) => bridge.previewPostTemplate(site.id, input)}
              invalid={fd.problem}
              onOpenServices={onOpenServices}
              onSave={async (input) => {
                await bridge.saveFediverseSettings(site.id, {
                  identityId: input.identityId,
                  url: input.url,
                  collections: input.collections as Record<string, FediverseCollection>,
                });
                await saved();
              }}
              onTurnOff={async () => {
                await bridge.disableFediverse(site.id);
                setOpen("");
                await saved();
              }}
              onDirty={setDirty}
            />
          </DestRow>
          <DestRow
            name="Micropub"
            icon="µ"
            iconColor="#b5532a"
            pill={mpOut ? "Signed out" : mp.problem ? "Fix needed" : mpOn ? "On" : "Off"}
            tone={mp.problem ? "warn" : tone(mpOn, mpOut)}
            fact={
              mpOn
                ? `${mpHost} · ${mpPosting.count} · ${mpPosting.how}`
                : "Post to Micro.blog and other Micropub servers"
            }
            button={mpOn ? "Edit" : "Set up"}
            extra={mpOut ? signInAgain : undefined}
            open={open === "micro"}
            onToggle={() => request("micro")}
          >
            <CrossPostPanel
              key={version}
              kind="micropub"
              name="Micropub"
              on={mpOn}
              accounts={mpIds.map((x) => ({ id: x.id, label: x.label }))}
              current={mpHost}
              signedOutAs={mpOut ? mpHost : undefined}
              noAccount="No Micropub account on this device."
              initial={{
                url: (mp.settings ?? mp.suggestion).url,
                collections: Object.fromEntries(
                  Object.entries((mp.settings ?? mp.suggestion).collections).map(([k, c]) => [
                    k,
                    asColl(c),
                  ]),
                ),
              }}
              fieldNames={fieldNames}
              preview={(input) => bridge.previewPostTemplate(site.id, input)}
              invalid={mp.problem}
              onOpenServices={onOpenServices}
              onSave={async (input) => {
                await bridge.saveMicropubSettings(site.id, {
                  identityId: input.identityId,
                  url: input.url,
                  collections: input.collections as Record<string, MicropubCollection>,
                });
                await saved();
              }}
              onTurnOff={async () => {
                await bridge.disableMicropub(site.id);
                setOpen("");
                await saved();
              }}
              onDirty={setDirty}
            />
          </DestRow>
          <DestRow
            name="dev.to"
            icon="D"
            iconColor="#3b49df"
            pill={dtOut ? "Signed out" : dt.problem ? "Fix needed" : dtOn ? "On" : "Off"}
            tone={dt.problem ? "warn" : tone(dtOn, dtOut)}
            fact={
              dtOn
                ? `${dtPosting.count} · ${dtPosting.how} · the whole entry`
                : "Copy entries to dev.to with a link back to your site"
            }
            button={dtOn ? "Edit" : "Set up"}
            extra={dtOut ? signInAgain : undefined}
            open={open === "dev"}
            onToggle={() => request("dev")}
          >
            <CrossPostPanel
              key={version}
              kind="devto"
              name="dev.to"
              on={dtOn}
              accounts={dtIds.map((x) => ({ id: x.id, label: x.label }))}
              current={dtOn ? "dev.to" : undefined}
              signedOutAs={dtOut ? "dev.to" : undefined}
              noAccount="No dev.to account on this device."
              initial={{
                url: (dt.settings ?? dt.suggestion).url,
                collections: Object.fromEntries(
                  Object.entries((dt.settings ?? dt.suggestion).collections).map(([k, c]) => [
                    k,
                    asColl(c),
                  ]),
                ),
              }}
              fieldNames={fieldNames}
              preview={(input) => bridge.previewPostTemplate(site.id, input)}
              invalid={dt.problem}
              onOpenServices={onOpenServices}
              onSave={async (input) => {
                await bridge.saveDevtoSettings(site.id, {
                  url: input.url,
                  collections: input.collections as Record<string, DevtoCollection>,
                });
                await saved();
              }}
              onTurnOff={async () => {
                await bridge.disableDevto(site.id);
                setOpen("");
                await saved();
              }}
              onDirty={setDirty}
            />
          </DestRow>
          <div className="ow-row ow-add" aria-disabled="true">
            <span className="ow-main">
              <b className="ow-name">Add a destination</b>
              <span className="ow-fact">Other atproto apps will appear here later.</span>
            </span>
            <button type="button" className="ow-btn" disabled>
              Add
            </button>
          </div>
        </Card>
      </Sec>
      {asking !== null && (
        <div
          role="alertdialog"
          aria-labelledby="ow-discard"
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setAsking(null)}
        >
          <p id="ow-discard">You have unsaved changes here. Discard them?</p>
          <button type="button" autoFocus onClick={() => setAsking(null)}>
            Keep editing
          </button>
          <button
            type="button"
            className="pr-danger"
            onClick={() => {
              setOpen(asking);
              setAsking(null);
              setDirty(false);
            }}
          >
            Discard changes
          </button>
        </div>
      )}
    </>
  );
}
