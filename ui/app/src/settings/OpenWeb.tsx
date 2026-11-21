import { useCallback, useEffect, useState } from "react";
import {
  errorText,
  type AtprotoIdentity,
  type AtprotoSiteStatus,
  type Bridge,
  type BlueskyCollection,
  type BlueskySiteStatus,
  type FediverseCollection,
  type FediverseIdentity,
  type FediverseSiteStatus,
  type SiteSummary,
} from "@pressroom/bridge";
import { CrossPostPanel, type CrossColl, type CrossSample } from "./CrossPostPanel";
import { DestRow, type DestTone } from "./DestRow";
import { LinkPanel, StandardSitePanel } from "./StandardSitePanel";
import { Card, Note, Sec } from "./ss";

type Key = "std" | "link" | "bsky" | "fedi";

interface Loaded {
  atp: AtprotoSiteStatus;
  bs: BlueskySiteStatus;
  fd: FediverseSiteStatus;
  atpIds: AtprotoIdentity[];
  fedIds: FediverseIdentity[];
  sample?: CrossSample;
}

const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? "" : "s"}`;
const asColl = (c: BlueskyCollection | FediverseCollection): CrossColl => ({ ...c });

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
    const [atp, bs, fd, atpIds, fedIds] = await Promise.all([
      bridge.atprotoStatus(site.id),
      bridge.getBlueskySettings(site.id),
      bridge.getFediverseSettings(site.id),
      bridge.listAtproto(),
      bridge.listFediverse(),
    ]);
    // The latest entry makes the post preview real; without one the preview uses a placeholder.
    let sample: CrossSample | undefined;
    const first = Object.keys(bs.suggestion.collections)[0];
    if (first) {
      const e = (await bridge.listEntries(site.id, first).catch(() => null))?.entries[0];
      if (e) {
        const text = (k: string) =>
          typeof e.fields[k] === "string" ? (e.fields[k] as string) : "";
        sample = {
          title: e.title,
          slug: e.slug,
          summary: text("description") || text("summary"),
          tags: Array.isArray(e.fields.tags) ? e.fields.tags.map(String) : [],
          date: e.date,
        };
      }
    }
    setData({ atp, bs, fd, atpIds, fedIds, sample });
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
  const { atp, bs, fd, atpIds, fedIds, sample } = data;

  const stdOn = !!atp.settings;
  const bsOn = !!bs.settings;
  const bsOut = bsOn && !bs.identity;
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
              sample={sample}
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
              sample={sample}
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
