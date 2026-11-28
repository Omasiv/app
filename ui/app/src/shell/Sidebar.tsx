import type { ReactNode } from "react";
import { RowButton } from "@pressroom/components";
import { useEffect, useRef, useState } from "react";
import { useAddSite } from "../onboarding";
import { ADD_STEPS } from "../onboarding/AddingStep";
import { collectionIcon } from "./collectionIcon";
import {
  ContextMenu,
  NavIcon,
  NavItem,
  NavSection,
  SiteTile,
  SpacesRow,
  type NavIconName,
} from "@pressroom/components";
import type {
  Account,
  Bridge,
  Collection,
  NoteSummary,
  SchemaFile,
  SiteSummary,
} from "@pressroom/bridge";
import { SETTINGS_TABS, isAccountTab } from "../settings/settingsTabs";
import { identityCount } from "../settings/uses";
import type { LibraryFilter, Screen } from "./nav";
import { useLibraryCounts, type LibraryCounts } from "../library/counts";
import { useReaderRepo, useReaderSources } from "../reader/sources";
import { timeAgo } from "../drafts";
import { LIBRARY_CHANGED } from "../library/changed";
import { MapsNav } from "../maps/MapsNav";
import { FeedTile, KindIcon } from "../reader/FeedTile";
import { feedMenu, groupMenu, requestReader } from "../reader/feedActions";
import type { Subscription } from "@pressroom/bridge";

export interface SidebarProps {
  sites: SiteSummary[];
  siteId: string;
  collections: Collection[];
  files?: SchemaFile[];
  draftCount: number;
  /** Drafts and conflicts per site id, for the spaces row. */
  counts?: Record<string, { drafts: number; conflicts: number }>;
  /** Entries per collection of the current site. */
  entryCounts?: Record<string, number>;
  /** Health issues found in the current site (cached); 0 or unknown shows no badge. */
  healthIssues?: number;
  account?: Account;
  screen: Screen;
  /** Home lists the sites; a site lists its own places. */
  mode: "home" | "site" | "settings";
  /** The icon strip: icons only. */
  collapsed?: boolean;
  onSite(siteId: string): void;
  onGo(screen: Screen): void;
  onAddSite(): void;
  /** The accounts signed in (the Settings card shows how many, and how many identities). */
  accounts?: Account[];
  /** Connection, sync and waiting-changes status, shown above the account button. */
  status?: ReactNode;
  bridge: Bridge;
}

/** The Library's filters: which saved items the screen lists. */
function LibraryNav({
  screen,
  counts,
  onGo,
  compact,
}: {
  screen: Extract<Screen, { kind: "library" }>;
  counts: LibraryCounts | null;
  onGo(s: Screen): void;
  compact: boolean;
}) {
  const go = (filter?: LibraryFilter) => onGo({ kind: "library", ...(filter ? { filter } : {}) });
  const row = (label: string, icon: NavIconName, filter: LibraryFilter | undefined, n?: number) => (
    <NavItem
      key={label}
      label={label}
      icon={<NavIcon name={icon} />}
      count={n || undefined}
      compact={compact}
      selected={screen.filter === filter}
      onPress={() => go(filter)}
    />
  );
  return (
    <>
      <NavSection title={compact ? undefined : "Library"}>
        {row("All saved", "library", undefined, counts?.all)}
        {row("With highlights", "link", "highlights", counts?.highlights)}
        {row("Has a discussion", "quote", "discussion", counts?.discussion)}
        {row("No saved copy", "doc", "nocopy", counts?.nocopy)}
      </NavSection>
      <NavSection title={compact ? undefined : "Sources"}>
        {row("Hacker News", "collections", "hn", counts?.hn)}
        {row("Other sites", "site", "other", counts?.other)}
      </NavSection>
    </>
  );
}

function NotesNav({
  screen,
  bridge,
  onGo,
  compact,
}: {
  screen: Extract<Screen, { kind: "library-notes" | "library-scratchpad" }>;
  bridge: Bridge;
  onGo(s: Screen): void;
  compact: boolean;
}) {
  const [notes, setNotes] = useState<NoteSummary[]>([]);
  const [error, setError] = useState("");
  const selectedId = screen.kind === "library-notes" ? screen.noteId : undefined;
  useEffect(() => {
    let live = true;
    bridge.listNotes().then(
      (list) => {
        if (!live) return;
        setNotes(list.notes);
        setError("");
      },
      () => live && setError("Notes could not be loaded"),
    );
    return () => {
      live = false;
    };
  }, [bridge, selectedId, screen.kind]);
  useEffect(() => {
    const reload = () => {
      bridge.listNotes().then(
        (list) => {
          setNotes(list.notes);
          setError("");
        },
        () => setError("Notes could not be loaded"),
      );
    };
    window.addEventListener(LIBRARY_CHANGED, reload);
    return () => window.removeEventListener(LIBRARY_CHANGED, reload);
  }, [bridge]);
  return (
    <NavSection title={compact ? undefined : "Notes"}>
      <NavItem
        label="Scratchpad"
        icon={<NavIcon name="book" />}
        compact={compact}
        selected={screen.kind === "library-scratchpad"}
        onPress={() => onGo({ kind: "library-scratchpad" })}
      />
      <NavItem
        label="All notes"
        icon={<NavIcon name="library" />}
        compact={compact}
        selected={screen.kind === "library-notes" && !screen.noteId}
        onPress={() => onGo({ kind: "library-notes" })}
      />
      {notes.map((note) => (
        <NavItem
          key={note.id}
          label={note.title}
          icon={<NavIcon name="doc" />}
          compact={compact}
          selected={screen.kind === "library-notes" && screen.noteId === note.id}
          onPress={() => onGo({ kind: "library-notes", noteId: note.id })}
        />
      ))}
      {error && !compact && <span className="pr-sub-plain">{error}</span>}
      {!notes.length && !error && !compact && <span className="pr-sub-plain">No notes yet</span>}
    </NavSection>
  );
}

/** The Reader's feeds: everything, what is unread, then each folder's subscriptions. */
function ReaderNav({
  screen,
  sources,
  onGo,
  compact,
}: {
  screen: Extract<Screen, { kind: "reader" | "explore" }>;
  sources: Subscription[] | null;
  onGo(s: Screen): void;
  compact: boolean;
}) {
  const list = sources ?? [];
  const total = list.reduce((n, s) => n + s.unread, 0);
  const exploring = screen.kind === "explore";
  const rs =
    screen.kind === "reader" ? screen : { source: undefined, folder: undefined, all: false };
  const wide = !exploring && !rs.source && !rs.folder;
  const folders = [...new Set(list.map((s) => s.folder))].sort((a, b) =>
    a === "" ? 1 : b === "" ? -1 : a.localeCompare(b),
  );
  return (
    <>
      <NavSection title={compact ? undefined : "Reader"}>
        <ContextMenu
          label="Feed actions"
          items={groupMenu(list, "all feeds", [
            {
              label: "Add a feed…",
              separatorBefore: true,
              onSelect: () => {
                onGo({ kind: "reader" });
                requestReader("add");
              },
            },
            {
              label: "Manage feeds…",
              onSelect: () => {
                onGo({ kind: "reader" });
                requestReader("manage");
              },
            },
          ])}
        >
          <NavItem
            label="Feed"
            icon={<NavIcon name="feed" />}
            count={total || undefined}
            compact={compact}
            selected={wide}
            // Unread or all is the header's switch; the sidebar keeps whichever is on.
            onPress={() => onGo(rs.all ? { kind: "reader", all: true } : { kind: "reader" })}
          />
        </ContextMenu>
        <ContextMenu
          label="Explore actions"
          items={[
            {
              label: "Add a feed…",
              onSelect: () => {
                onGo({ kind: "reader" });
                requestReader("add");
              },
            },
            {
              label: "Manage feeds…",
              onSelect: () => {
                onGo({ kind: "reader" });
                requestReader("manage");
              },
            },
          ]}
        >
          <NavItem
            label="Explore"
            icon={<NavIcon name="plus" />}
            compact={compact}
            selected={exploring}
            onPress={() => onGo({ kind: "explore" })}
          />
        </ContextMenu>
      </NavSection>
      {folders.map((f) => (
        <ContextMenu
          key={f || "__none"}
          label={`${f || "Feeds"} actions`}
          items={groupMenu(
            list.filter((s) => s.folder === f),
            f ? `${f}` : "these feeds",
          )}
        >
          <NavSection title={compact ? undefined : f || "Feeds"}>
            {list
              .filter((s) => s.folder === f)
              .map((s) => (
                <ContextMenu key={s.id} label={`${s.title} actions`} items={feedMenu(s)}>
                  <NavItem
                    label={s.title}
                    tag={<KindIcon kind={s.kind} />}
                    icon={<FeedTile title={s.title} />}
                    count={s.unread || undefined}
                    alert={s.error ? 1 : undefined}
                    alertTitle={
                      s.error
                        ? `Couldn't fetch this feed${s.errorStatus ? ` (HTTP ${s.errorStatus})` : `: ${s.error}`}. Older posts are still here.`
                        : undefined
                    }
                    compact={compact}
                    selected={rs.source === s.id}
                    onPress={() =>
                      onGo({ kind: "reader", source: s.id, ...(rs.all ? { all: true } : {}) })
                    }
                  />
                </ContextMenu>
              ))}
          </NavSection>
        </ContextMenu>
      ))}
    </>
  );
}

const same = (a: Screen, b: Screen) => JSON.stringify(a) === JSON.stringify(b);
const inLibrary = (s: Screen) =>
  s.kind === "library" ||
  s.kind === "library-notes" ||
  s.kind === "library-scratchpad" ||
  s.kind === "library-maps" ||
  s.kind === "library-map";

/** The side navigation: spaces (Home, Library, sites), the current site's places, and who is signed in. */
const ADDING = "__adding";

export function Sidebar(p: SidebarProps) {
  const libCounts = useLibraryCounts();
  const readerSources = useReaderSources();
  const adding = useAddSite();
  const away = p.mode === "home"; // Home is not inside a site: no site card or site places
  const site = away ? undefined : p.sites.find((x) => x.id === p.siteId);
  const s = p.screen;
  const inReader = s.kind === "reader" || s.kind === "explore";
  const compact = !!p.collapsed;
  // The collapsed rail names its icons at once, to the right, instead of after the browser's delay.
  const [tip, setTip] = useState<{ text: string; x: number; y: number } | null>(null);
  // Names show only once the pointer really moves: collapsing slides icons under a still pointer,
  // which fires mouseover (and never the mouseout that would hide the name).
  const moved = useRef(false);
  useEffect(() => {
    moved.current = false;
    setTip(null);
  }, [compact]);
  const showTip = (t: HTMLElement) => {
    if (!moved.current) return;
    const el = t.closest<HTMLElement>("[title],[data-tip]");
    if (!el) return;
    const text = el.getAttribute("title") ?? el.dataset.tip ?? "";
    if (!text) return;
    el.dataset.tip = text;
    el.removeAttribute("title"); // the page's own tooltip would only repeat it, late
    const r = el.getBoundingClientRect();
    setTip({ text, x: r.right + 8, y: r.top + r.height / 2 });
  };
  const hideTip = (t: HTMLElement) => {
    const el = t.closest<HTMLElement>("[data-tip]");
    if (el && !el.getAttribute("title")) el.setAttribute("title", el.dataset.tip ?? "");
    setTip(null);
  };
  const item = (
    label: string,
    icon: NavIconName,
    to: Screen,
    extra: { count?: number; alert?: number; on?: boolean } = {},
  ) => (
    <NavItem
      key={label}
      label={label}
      icon={<NavIcon name={icon} />}
      count={extra.count}
      alert={extra.alert}
      compact={compact}
      selected={extra.on ?? same(s, to)}
      onPress={() => p.onGo(to)}
    />
  );
  const inCollection = (name: string) =>
    (s.kind === "collection" && s.collection === name) ||
    (s.kind === "new-entry" && s.collection === name) ||
    (s.kind === "entry" && s.ref.collection === name);
  const person = p.account?.username || p.account?.label || "";
  const settings: Screen = { kind: "settings", siteId: p.siteId, tab: "git" };

  return (
    <nav
      className={`pr-sidebar${compact ? " pr-sidebar-rail" : ""}`}
      aria-label={compact ? "Sidebar, collapsed" : "Site"}
      onMouseMove={
        compact
          ? (e) => {
              if (moved.current) return;
              moved.current = true;
              showTip(e.target as HTMLElement);
            }
          : undefined
      }
      onMouseOver={compact ? (e) => showTip(e.target as HTMLElement) : undefined}
      onMouseOut={compact ? (e) => hideTip(e.target as HTMLElement) : undefined}
    >
      {compact && tip && (
        <span className="pr-tip" role="presentation" style={{ left: tip.x, top: tip.y }}>
          {tip.text}
        </span>
      )}
      {/* The system nav (places and sites) stays put; only what is below it scrolls. */}
      {away && !compact ? (
        <SpacesRow
          placesOnly
          sites={[]}
          homeCurrent={s.kind === "home"}
          libraryCurrent={inLibrary(s)}
          readerCurrent={inReader}
          onHome={() => p.onGo({ kind: "home" })}
          onLibrary={() => p.onGo({ kind: "library" })}
          onReader={() => p.onGo({ kind: "reader" })}
          onSite={p.onSite}
          onAdd={p.onAddSite}
        />
      ) : (
        <SpacesRow
          rail={compact}
          sites={[
            ...p.sites.map((x) => ({
              id: x.id,
              name: x.name,
              icon: x.icon,
              drafts: x.id === p.siteId ? p.draftCount : p.counts?.[x.id]?.drafts,
              conflicts: p.counts?.[x.id]?.conflicts,
            })),
            ...(adding && adding.job.status === "running"
              ? [
                  {
                    id: ADDING,
                    name: adding.job.label,
                    cloning: true,
                    status: ADD_STEPS.find((x) => x.id === adding.job.phase)?.label.toLowerCase(),
                  },
                ]
              : []),
          ]}
          currentId={s.kind === "settings" && isAccountTab(s.tab) ? undefined : p.siteId}
          homeCurrent={s.kind === "home"}
          libraryCurrent={inLibrary(s)}
          readerCurrent={s.kind === "reader" || s.kind === "explore"}
          onHome={() => p.onGo({ kind: "home" })}
          onLibrary={() => p.onGo({ kind: "library" })}
          onReader={() => p.onGo({ kind: "reader" })}
          onSite={(id) => (id === ADDING ? adding?.open() : p.onSite(id))}
          onAdd={p.onAddSite}
        />
      )}
      {site && !compact && p.mode !== "settings" && (
        <div className="pr-sidebar-site">
          <SiteTile name={site.name} icon={site.icon} />
          <span className="pr-sidebar-site-text">
            <span className="pr-site-name">{site.name}</span>
            <span className="pr-path">
              {site.repoUrl.replace(/^https?:\/\//, "").replace(/\.git$/, "")}
            </span>
          </span>
        </div>
      )}
      <div className="pr-sidebar-scroll">
        {away && !compact ? (
          <>
            {(s.kind === "reader" || s.kind === "explore") && (
              <ReaderNav screen={s} sources={readerSources} onGo={p.onGo} compact={compact} />
            )}
            {s.kind === "library" && (
              <LibraryNav screen={s} counts={libCounts} onGo={p.onGo} compact={compact} />
            )}
            {(s.kind === "library-notes" || s.kind === "library-scratchpad") && (
              <NotesNav screen={s} bridge={p.bridge} onGo={p.onGo} compact={compact} />
            )}
            {(s.kind === "library-maps" || s.kind === "library-map") && (
              <MapsNav
                bridge={p.bridge}
                mapId={s.kind === "library-map" ? s.mapId : undefined}
                onGo={p.onGo}
                compact={compact}
              />
            )}
            {/* Reader and Library lists grow long; the sites are one click away on Home. */}
            {s.kind === "home" && (
              <NavSection title="Sites">
                {p.sites.map((x) => {
                  const n = x.id === p.siteId ? p.draftCount : p.counts?.[x.id]?.drafts;
                  return (
                    <NavItem
                      key={x.id}
                      label={x.name}
                      icon={<SiteTile name={x.name} icon={x.icon} small />}
                      count={n || undefined}
                      alert={p.counts?.[x.id]?.conflicts || undefined}
                      selected={false}
                      onPress={() => p.onSite(x.id)}
                    />
                  );
                })}
                <NavItem label="Add site" icon={<NavIcon name="plus" />} onPress={p.onAddSite} />
              </NavSection>
            )}
          </>
        ) : null}
        {/* Collapsed, the Library and the Reader keep their own lists under the switcher. */}
        {away && compact && inReader && (
          <ReaderNav screen={s} sources={readerSources} onGo={p.onGo} compact />
        )}
        {away && compact && s.kind === "library" && (
          <LibraryNav screen={s} counts={libCounts} onGo={p.onGo} compact />
        )}
        {away && compact && (s.kind === "library-notes" || s.kind === "library-scratchpad") && (
          <NotesNav screen={s} bridge={p.bridge} onGo={p.onGo} compact />
        )}
        {p.mode === "settings" && (
          <>
            {!compact && (
              <div className="pr-sidebar-me">
                <span className="pr-avatar pr-avatar-lg" aria-hidden="true">
                  {(person || "?").slice(0, 1).toUpperCase()}
                </span>
                <span className="pr-sidebar-site-text">
                  <span className="pr-site-name">{person || "Accounts"}</span>
                  <span className="pr-sub-plain">
                    {(p.accounts ?? []).length}{" "}
                    {(p.accounts ?? []).length === 1 ? "account" : "accounts"} ·{" "}
                    {identityCount(p.accounts ?? [])}{" "}
                    {identityCount(p.accounts ?? []) === 1 ? "identity" : "identities"}
                  </span>
                </span>
              </div>
            )}
            {(["accounts", "app"] as const).map((g) => (
              <NavSection
                key={g}
                title={compact ? undefined : g === "accounts" ? "Accounts" : "App"}
              >
                {SETTINGS_TABS.filter((t) => t.group === g).map((t) => (
                  <NavItem
                    key={t.id}
                    label={t.label}
                    compact={compact}
                    icon={
                      <span className="pr-set-ic" style={{ background: t.color }}>
                        <NavIcon name={t.icon} />
                      </span>
                    }
                    selected={s.kind === "settings" && s.tab === t.id}
                    onPress={() => p.onGo({ kind: "settings", siteId: p.siteId, tab: t.id })}
                  />
                ))}
              </NavSection>
            ))}
          </>
        )}
        {site && p.mode !== "settings" && (
          <>
            <NavSection>
              {item("Overview", "overview", { kind: "overview", siteId: p.siteId })}
            </NavSection>
            <NavSection title={compact ? undefined : "Content"}>
              {p.collections.map((c) =>
                item(
                  c.label || c.name,
                  collectionIcon(c),
                  { kind: "collection", siteId: p.siteId, collection: c.name },
                  { count: p.entryCounts?.[c.name], on: inCollection(c.name) },
                ),
              )}
            </NavSection>
            <NavSection title={compact ? undefined : "Site"}>
              {p.files?.map((f) =>
                item(f.label || f.name, "folder", { kind: "file", siteId: p.siteId, name: f.name }),
              )}
              {item("Media", "media", { kind: "media", siteId: p.siteId })}
              {item(
                "Drafts",
                "drafts",
                { kind: "drafts", siteId: p.siteId },
                { count: p.draftCount },
              )}
              {item(
                "Health",
                "health",
                { kind: "health", siteId: p.siteId },
                { alert: p.healthIssues },
              )}
              {item("Deploys", "sync", { kind: "deploys", siteId: p.siteId })}
              {item("Taxonomies", "tag", { kind: "taxonomies", siteId: p.siteId })}
              {item(
                "Settings",
                "settings",
                { kind: "settings", siteId: p.siteId, tab: "general" },
                { on: s.kind === "settings" && !isAccountTab(s.tab) },
              )}
            </NavSection>
          </>
        )}
      </div>
      <div className="pr-sidebar-dock">
        {!compact && inReader && <DockRepo onGo={p.onGo} />}
        {/* The Reader syncs its own repository (the line above); the site's sync status isn't its concern. */}
        {p.status && !inReader && <div className="pr-dock-status">{p.status}</div>}
        <div className="pr-sidebar-foot" hidden={p.mode === "settings" && !compact}>
          <RowButton
            aria-label={compact ? "Accounts and identities" : undefined}
            title={compact ? "Accounts and identities" : undefined}
            onPress={() => p.onGo(settings)}
          >
            <span className="pr-avatar" aria-hidden="true">
              {(person || "?").slice(0, 1).toUpperCase()}
            </span>
            {!compact && (
              <>
                <span className="pr-sidebar-foot-name">{person || "Accounts"}</span>
                <NavIcon name="settings" />
              </>
            )}
          </RowButton>
        </div>
      </div>
    </nav>
  );
}

/** Where the Reader keeps what you follow: the repository, its branch and when it last synced. Opens its settings. */
function ReaderRepoCard({
  repo,
  onGo,
}: {
  repo: NonNullable<ReturnType<typeof useReaderRepo>>;
  onGo(s: Screen): void;
}) {
  const path = repo.repoUrl.replace(/^https?:\/\/[^/]+\//, "").replace(/\.git$/, "");
  const slash = path.lastIndexOf("/");
  const state = !repo.repoUrl ? "local" : repo.lastSync ? "ok" : "pending";
  return (
    <RowButton
      aria-label="Reader repository settings"
      title={repo.repoUrl || "Kept on this device"}
      onPress={() => onGo({ kind: "settings", siteId: "", tab: "library" })}
    >
      <span className={`rd-repo ${state}`}>
        <span className="rd-repo-ic" aria-hidden="true">
          <svg
            viewBox="0 0 24 24"
            width="14"
            height="14"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM18 9a9 9 0 0 1-9 9" />
          </svg>
        </span>
        <span className="rd-repo-text">
          <span className="rd-repo-name">
            {repo.repoUrl ? (
              <>
                {slash > 0 && <span className="rd-repo-owner">{path.slice(0, slash + 1)}</span>}
                <b>{path.slice(slash + 1)}</b>
              </>
            ) : (
              <b>On this device</b>
            )}
          </span>
          <span className="rd-repo-sub">
            <span className="rd-repo-dot" aria-hidden="true" />
            {repo.repoUrl
              ? repo.lastSync
                ? `Synced ${timeAgo(repo.lastSync, Date.now())}`
                : "Not synced yet"
              : "Not backed up"}
            {repo.repoUrl && repo.branch && <span className="rd-repo-branch">{repo.branch}</span>}
          </span>
        </span>
      </span>
    </RowButton>
  );
}

/** The Reader repository card, in the dock while the Reader is open. */
function DockRepo({ onGo }: { onGo(s: Screen): void }) {
  const repo = useReaderRepo();
  return repo ? <ReaderRepoCard repo={repo} onGo={onGo} /> : null;
}
