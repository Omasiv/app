import {
  Button,
  Disclosure,
  Panel,
  Field,
  Notice,
  Section,
  Select,
  StatusBadge,
  TextField,
  toast,
} from "@omasiv/components";
import { Fragment, useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { AddDialog, AddMore, AddStep } from "./AddDialog";
import type { ServiceTab } from "./settingsTabs";
import { ServicePage } from "./ServicePage";
import {
  errorText,
  type Bridge,
  type DeployHostInfo,
  type DeployHostLink,
  type DeployHostProject,
  type SiteSummary,
} from "@omasiv/bridge";

const CLOUDFLARE_ID = "cloudflare-pages";
const CLOUDFLARE_TOKEN_PAGE = "https://dash.cloudflare.com/profile/api-tokens";
/** The read-only permissions a Cloudflare token needs; the core's TokenHelp says the same in one sentence. */
const CLOUDFLARE_PERMISSIONS = [
  { name: "Cloudflare Pages", workers: false },
  { name: "Workers Scripts", workers: true },
  { name: "Workers Builds Configuration", workers: true },
];

/** The permissions to tick on Cloudflare, with a link to its token page. */
function CloudflarePermissions() {
  return (
    <div className="svc-perms">
      <p className="svc-perms-lead">Token permissions, all Read</p>
      <ul>
        {CLOUDFLARE_PERMISSIONS.map((p) => (
          <li key={p.name}>
            Account · {p.name}
            {p.workers && <span className="svc-perms-note"> · for Workers</span>}
          </li>
        ))}
      </ul>
    </div>
  );
}

function useInfo(bridge: Bridge, siteId: string) {
  const [info, setInfo] = useState<DeployHostInfo | null>(null);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      setInfo(await bridge.getDeployHost(siteId));
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, siteId]);
  useEffect(() => {
    void load();
  }, [load]);
  return { info, error, setError, load };
}

/** Each site's linked hosting project (read on this device, no network), for the account-wide list of who uses what. */
function useSiteLinks(bridge: Bridge, sites: SiteSummary[]) {
  const [links, setLinks] = useState<{ site: SiteSummary; link: DeployHostLink }[]>([]);
  const key = sites.map((s) => `${s.id}:${s.name}`).join("|");
  useEffect(() => {
    let live = true;
    void Promise.all(
      sites.map((site) =>
        bridge.getDeployHost(site.id).then(
          (i) => (i.link ? { site, link: i.link } : null),
          () => null,
        ),
      ),
    ).then((r) => {
      if (live)
        setLinks(r.filter((x): x is { site: SiteSummary; link: DeployHostLink } => x !== null));
    });
    return () => {
      live = false;
    };
  }, [bridge, key]); // eslint-disable-line react-hooks/exhaustive-deps
  return links;
}

/**
 * Settings > Deploy hosts (account-wide): connect a hosting provider with a read-only token, kept in this device's
 * keychain. Which project a site deploys to is chosen in that site's Settings > Deploy (ADR 0052).
 */
export function DeployHostAccounts({
  bridge,
  sites = [],
  onOpenSite,
}: {
  bridge: Bridge;
  sites?: SiteSummary[];
  onOpenSite?(siteId: string, tab?: "deploy"): void;
}) {
  const { info, error, setError, load } = useInfo(bridge, "");
  const links = useSiteLinks(bridge, sites);
  const [token, setToken] = useState<Record<string, string>>({});
  const [account, setAccount] = useState<Record<string, string>>({});
  const [label, setLabel] = useState<Record<string, string>>({});
  // Hosts whose token form is open (always open while a host has no token).
  const [adding, setAdding] = useState<Record<string, boolean>>({});
  const [busy, setBusy] = useState("");
  const online = useOnline();
  const run = async (host: string, what: string, fn: () => Promise<unknown>) => {
    setBusy(host);
    setError("");
    try {
      await fn();
      await load();
    } catch (e) {
      setError(explain(e, what));
    } finally {
      setBusy("");
    }
  };
  if (!info) return error ? <Notice kind="error">{error}</Notice> : null;
  const anyOpen = Object.values(adding).some(Boolean);
  return (
    <>
      {error && !anyOpen && <Notice kind="error">{error}</Notice>}
      <OfflineNote online={online} needs="Connecting a deploy host" />
      {info.hosts.map((h) => {
        const open = adding[h.id] ?? false;
        const setOpen = (v: boolean) => setAdding({ ...adding, [h.id]: v });
        return (
          <Fragment key={h.id}>
            <ServicePage
              title={h.name}
              help="Hosting providers the app reads build status and logs from. Each site picks its project in its own Settings > Deploy."
              addLabel="Add account"
              onAdd={() => {
                setError("");
                setOpen(true);
              }}
              emptyTitle={`Not connected to ${h.name}`}
              emptyText={`Connect a read-only ${h.name} token so the app can show build status and logs for each site's deploys. The token stays in the system keychain.`}
              count={h.connections.length}
              loaded
            >
              <ul className="dh-conns" aria-label={`${h.name} tokens`}>
                {h.connections.map((c) => {
                  const users = links.filter(
                    (x) =>
                      x.link.host === h.id &&
                      (c.accounts.some((a) => a.id === x.link.accountId) ||
                        h.connections.length === 1),
                  );
                  // An account-scoped token can't read its account's name, so the label is the raw
                  // account ID: show a readable title and the ID small underneath.
                  const rawId = c.accounts.some((a) => a.id === c.label);
                  return (
                    <li key={c.id}>
                      <span className="dh-conn-main">
                        <b>{rawId ? `${h.name} token` : c.label}</b>
                        {rawId && (
                          <span className="pr-muted dh-conn-id" title={c.label}>
                            {`Account ${c.label.slice(0, 6)}…${c.label.slice(-4)}`}
                          </span>
                        )}
                        {h.connections.length > 1 && (
                          <span className="pr-muted">
                            {users.length
                              ? `Used by ${users.map((u) => u.site.name).join(", ")}`
                              : "Not used by any site yet"}
                          </span>
                        )}
                      </span>
                      <Button
                        disabled={busy === h.id}
                        title="Paste a new token for these accounts. Linked sites stay as they are."
                        onPress={() => {
                          setError("");
                          setOpen(true);
                        }}
                      >
                        Replace token
                      </Button>
                      <Button
                        variant="dangerQuiet"
                        disabled={busy === h.id}
                        aria-label={`Remove the ${c.label} token`}
                        onPress={() =>
                          void run(h.id, "Removing the token", () =>
                            bridge.removeDeployConnection(c.id),
                          )
                        }
                      >
                        Remove
                      </Button>
                    </li>
                  );
                })}
              </ul>
              {h.connections.length > 0 && (
                <HostSites
                  name={h.name}
                  items={links.filter((x) => x.link.host === h.id)}
                  onOpenSite={onOpenSite}
                />
              )}
            </ServicePage>
            <AddDialog
              open={open}
              title={`Add a ${h.name} account`}
              description={
                h.id === CLOUDFLARE_ID
                  ? "Connect a Cloudflare account with a read-only API token."
                  : h.tokenHelp || `Paste an API token from ${h.name}.`
              }
              primaryLabel={busy === h.id ? "Checking the token…" : "Connect"}
              primaryDisabled={!online || !(token[h.id] ?? "").trim()}
              busy={busy === h.id}
              error={error || undefined}
              onSubmit={() =>
                void run(h.id, "Saving the token", async () => {
                  const saved = await bridge.saveDeployHostToken(
                    h.id,
                    token[h.id] ?? "",
                    account[h.id] ?? "",
                    label[h.id] ?? "",
                  );
                  // The saved token either replaced one that reads the same accounts, or was added.
                  const replaced = h.connections.some((c) => c.id === saved.id);
                  toast({
                    title: replaced
                      ? `Replaced the ${h.name} token for ${saved.label}`
                      : `Connected to ${h.name}`,
                    kind: "success",
                  });
                  setLabel({ ...label, [h.id]: "" });
                  setToken({ ...token, [h.id]: "" });
                  setAccount({ ...account, [h.id]: "" });
                  setOpen(false);
                })
              }
              onClose={() => {
                setError("");
                setOpen(false);
              }}
            >
              {h.id === CLOUDFLARE_ID && (
                <AddStep n={1} title="Create a token on Cloudflare">
                  <CloudflarePermissions />
                  <Button variant="link" onPress={() => void bridge.openUrl(CLOUDFLARE_TOKEN_PAGE)}>
                    Open Cloudflare API tokens ↗
                  </Button>
                </AddStep>
              )}
              <AddStep
                n={h.id === CLOUDFLARE_ID ? 2 : 1}
                title="Paste the token"
                done={!!(token[h.id] ?? "").trim()}
              >
                <TextField
                  label={`${h.name} API token`}
                  type="password"
                  value={token[h.id] ?? ""}
                  help="Replaces the token of an account already connected here. Other accounts are added."
                  onChange={(v) => setToken({ ...token, [h.id]: v })}
                  input={{ autoComplete: "off" }}
                />
              </AddStep>
              <AddMore summary={h.accountLabel ? `Name, ${h.accountLabel.toLowerCase()}` : "Name"}>
                <TextField
                  label="Name"
                  value={label[h.id] ?? ""}
                  placeholder="e.g. Work"
                  help="Shown for this token here. Leave empty to use the account's name."
                  onChange={(v) => setLabel({ ...label, [h.id]: v })}
                />
                {h.accountLabel && (
                  <TextField
                    label={h.accountLabel}
                    value={account[h.id] ?? ""}
                    placeholder="optional"
                    help={h.accountHelp || undefined}
                    onChange={(v) => setAccount({ ...account, [h.id]: v })}
                  />
                )}
              </AddMore>
            </AddDialog>
          </Fragment>
        );
      })}
    </>
  );
}

/** The sites deploying to one host, with their project: what the host's token is used for. */
function HostSites({
  name,
  items,
  onOpenSite,
}: {
  name: string;
  items: { site: SiteSummary; link: DeployHostLink }[];
  onOpenSite?(siteId: string, tab?: "deploy"): void;
}) {
  return (
    <div className="pr-host-sub">
      <Disclosure summary={`Sites using ${name} (${items.length})`} defaultOpen>
        {items.length === 0 ? (
          <div className="pr-host-empty">
            <span>No site is linked to a project yet.</span>{" "}
            <span>Pick one in a site&apos;s Settings &gt; Deploy.</span>
          </div>
        ) : (
          <ul className="pr-host-sites" aria-label={`Sites using ${name}`}>
            {items.map(({ site, link }) => (
              <li key={site.id}>
                <b>{site.name}</b>
                <span className="pr-muted">{`${link.project}${link.kind === "worker" ? " (Worker)" : ""}${link.domain ? ` · ${link.domain}` : ""}`}</span>
                {onOpenSite && (
                  <Button
                    onPress={() => onOpenSite(site.id, "deploy")}
                  >{`Open ${site.name} settings`}</Button>
                )}
              </li>
            ))}
          </ul>
        )}
      </Disclosure>
    </div>
  );
}

/** Settings > Deploy (per site): the hosting project this site deploys to, on this device. */
export function DeployHost({
  bridge,
  site,
  onOpenAccounts,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onOpenAccounts(tab: ServiceTab): void;
}) {
  const { info, error, setError, load } = useInfo(bridge, site.id);
  const [hostId, setHostId] = useState("");
  const [projects, setProjects] = useState<DeployHostProject[] | null>(null);
  const [pick, setPick] = useState("");
  const [busy, setBusy] = useState(false);
  const online = useOnline();

  const connected = info?.hosts.filter((h) => h.hasToken) ?? [];
  const host = connected.find((h) => h.id === hostId) ?? connected[0];
  useEffect(() => {
    if (!host || info?.link) {
      setProjects(null);
      return;
    }
    bridge.listDeployHostProjects(host.id).then(setProjects, (e) => setError(errorText(e)));
  }, [bridge, host?.id, info?.link, setError]);

  const run = async (what: string, fn: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try {
      await fn();
      await load();
    } catch (e) {
      setError(explain(e, what));
    } finally {
      setBusy(false);
    }
  };
  if (!info) return error ? <Notice kind="error">{error}</Notice> : null;
  const chosen = projects?.find((p) => `${p.kind}/${p.accountId}/${p.project}` === pick);
  const linkedHost = info.hosts.find((h) => h.id === info.link?.host);
  return (
    <Section
      title="Hosting project"
      description="The project this site deploys to, so the app can show its builds and logs, even for builds not started from the app. Chosen on this device."
    >
      {error && <Notice kind="error">{error}</Notice>}
      <OfflineNote online={online} needs="Linking a hosting project" />
      <Panel>
        {info.link ? (
          <Field
            help={
              <>
                {linkedHost?.name ?? info.link.host}
                {info.link.kind ? ` ${info.link.kind}` : ""}
                {info.link.accountName ? `, ${info.link.accountName}` : ""}
                {info.link.domain ? ` · ${info.link.domain}` : ""}
              </>
            }
            action={
              <Button
                variant="dangerQuiet"
                disabled={busy}
                onPress={() => void run("Unlinking", () => bridge.unlinkDeployHost(site.id))}
              >
                Unlink
              </Button>
            }
          >
            <span className="pr-name-line">
              <b>{info.link.project}</b>
              <StatusBadge state="published">Linked</StatusBadge>
            </span>
          </Field>
        ) : !host ? (
          <Field
            help="Connect a hosting provider first, in Settings > Deploy hosts."
            action={<Button onPress={() => onOpenAccounts("deploy-hosts")}>Connect a host</Button>}
          >
            No hosting provider is connected.
          </Field>
        ) : (
          <>
            {connected.length > 1 && (
              <div className="ss-rw dc-address">
                <label htmlFor="dh-host">Host</label>
                <span className="dc-field">
                  <Select
                    bare
                    label=""
                    id="dh-host"
                    value={host.id}
                    onChange={(picked) => {
                      setHostId(picked);
                      setPick("");
                      setError("");
                    }}
                  >
                    {connected.map((h) => (
                      <option key={h.id} value={h.id}>
                        {h.name}
                      </option>
                    ))}
                  </Select>
                </span>
              </div>
            )}
            <div className="ss-rw dc-address">
              <label htmlFor="dh-project">Project</label>
              <span className="dc-field">
                <Select
                  bare
                  label=""
                  id="dh-project"
                  value={pick}
                  onChange={(picked) => setPick(picked)}
                >
                  <option value="">{projects ? "Choose a project" : "Loading…"}</option>
                  {projects?.map((p) => (
                    <option
                      key={`${p.kind}/${p.accountId}/${p.project}`}
                      value={`${p.kind}/${p.accountId}/${p.project}`}
                    >
                      {p.accountName} / {p.project}
                      {p.kind === "worker" ? " (Worker)" : ""}
                    </option>
                  ))}
                </Select>
                <Button
                  disabled={busy || !chosen}
                  onPress={() =>
                    chosen &&
                    void run("Linking", () =>
                      bridge.linkDeployHost(site.id, {
                        host: host.id,
                        accountId: chosen.accountId,
                        accountName: chosen.accountName,
                        project: chosen.project,
                        kind: chosen.kind,
                        ...(chosen.tag ? { tag: chosen.tag } : {}),
                        domain: chosen.domain,
                      }),
                    )
                  }
                >
                  Link
                </Button>
              </span>
            </div>
          </>
        )}
      </Panel>
    </Section>
  );
}
