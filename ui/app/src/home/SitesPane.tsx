import {
  Button,
  Divider,
  IconButton,
  Kbd,
  RowButton,
  RowHeader,
  Select,
  SiteTile,
  useBelow,
} from "@pressroom/components";
import { useEffect, useRef, useState, type KeyboardEvent } from "react";
import type { SiteStats } from "@pressroom/bridge";
import { attention, repoOf, type SiteGroup, type SortKey } from "./homeModel";
import { timeAgo } from "../drafts";

const SORTS: { key: SortKey; label: string }[] = [
  { key: "attention", label: "Needs attention first" },
  { key: "recent", label: "Recently active" },
  { key: "name", label: "A–Z" },
];

// Tile, name, drafts, conflicts, health, status; the status column goes at md and below.
const ROW = "30px minmax(0, 1fr) 54px 54px 64px minmax(0, 150px)";
const ROWS_MIN = 680;
const ROW_NARROW = "30px minmax(0, 1fr) 40px 40px 52px";

const tone = (s: SiteStats) => {
  const a = attention(s);
  return a === "none" ? "" : a === "red" ? " att r" : " att";
};

function Badges({ s }: { s: SiteStats }) {
  const o = s.overview;
  if (!o)
    return s.unavailable ? (
      <span className="hm-b b-amb">{s.unavailable}</span>
    ) : (
      <span className="hm-b b-amb">Counts unavailable</span>
    );
  return (
    <>
      {o.conflictCount > 0 && <span className="hm-b b-red">Conflict</span>}
      {o.deploy?.status.state === "failure" && <span className="hm-b b-red">Deploy failed</span>}
      {o.conflictCount === 0 &&
        o.deploy?.status.state !== "failure" &&
        (o.health?.issues ?? 0) > 0 && <span className="hm-b b-amb">Health needs attention</span>}
      {o.draftCount > 0 && (
        <span className="hm-b b-grey">
          {o.draftCount} {o.draftCount === 1 ? "draft" : "drafts"}
        </span>
      )}
    </>
  );
}

const num = (s: SiteStats, k: "d" | "c" | "h") => {
  const o = s.overview;
  if (!o) return "—";
  return String(
    k === "d" ? o.draftCount : k === "c" ? o.conflictCount : o.health ? o.health.issues : "–",
  );
};
const cls = (s: SiteStats, k: "c" | "h") => {
  const o = s.overview;
  if (!o) return "";
  return k === "c" ? (o.conflictCount > 0 ? "e" : "") : (o.health?.issues ?? 0) > 0 ? "w" : "";
};

const Star = ({ on }: { on: boolean }) => (
  <svg
    viewBox="0 0 24 24"
    width="14"
    height="14"
    aria-hidden="true"
    fill={on ? "currentColor" : "none"}
    stroke="currentColor"
    strokeWidth="1.75"
    strokeLinejoin="round"
  >
    <path d="M12 3l2.6 5.6 6.1.7-4.5 4.2 1.2 6L12 16.6 6.6 19.5l1.2-6L3.3 9.3l6.1-.7z" />
  </svg>
);

export interface SitesPaneProps {
  groups: SiteGroup[];
  total: number;
  view: "grid" | "list";
  pins: Set<string>;
  last: Map<string, string>;
  sort: SortKey;
  query: string;
  loading: boolean;
  filterRef: React.RefObject<HTMLInputElement | null>;
  adding?: {
    label: string;
    running: boolean;
    phase: string;
    failure?: string;
    onOpen(): void;
    onCancel(): void;
    onDismiss(): void;
  } | null;
  onQuery(q: string): void;
  onSort(s: SortKey): void;
  onOpen(siteId: string): void;
  onPin(siteId: string): void;
}

/** The sites column: filter and sort bar, then groups of cards or rows. */
export function SitesPane(p: SitesPaneProps) {
  const list = useRef<HTMLDivElement>(null);
  const below = useBelow("md");
  const [paneWide, setPaneWide] = useState<number | null>(null);
  // The row columns need about 520px beside the site name: judge by the pane, not the window.
  const narrow = paneWide === null ? below : paneWide < ROWS_MIN;
  useEffect(() => {
    const el = list.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(() => setPaneWide(el.clientWidth));
    ro.observe(el);
    setPaneWide(el.clientWidth);
    return () => ro.disconnect();
  }, []);
  const items = () => Array.from(list.current?.querySelectorAll<HTMLElement>("[data-site]") ?? []);
  const key = (e: KeyboardEvent<HTMLDivElement>) => {
    // The filter and sort sit in the list's top bar: their keys move the caret, not the focus.
    if ((e.target as HTMLElement).closest("input, select")) return;
    const els = items();
    const at = els.indexOf(document.activeElement as HTMLElement);
    if (e.key === "ArrowDown" || e.key === "ArrowRight") {
      e.preventDefault();
      els[Math.min(els.length - 1, at + 1)]?.focus();
    } else if (e.key === "ArrowUp" || e.key === "ArrowLeft") {
      e.preventDefault();
      els[Math.max(0, at - 1)]?.focus();
    } else if ((e.key === "p" || e.key === "P") && at >= 0) {
      e.preventDefault();
      p.onPin(els[at]!.dataset.site!);
    }
  };
  const now = Date.now();
  const lastText = (id: string) =>
    p.last.get(id) ? `Active ${timeAgo(p.last.get(id)!, now)}` : "No activity yet";
  const matches = p.groups.reduce((n, g) => n + g.items.length, 0);
  return (
    <section className="hm-sites" aria-label="Site list">
      {/* The bar is the top of the list: it all scrolls up under the header. */}
      <div className="hm-scroll" ref={list} onKeyDown={key}>
        {p.total > 6 && (
          <div className="hm-bar">
            <label className="hm-filter">
              <span className="hm-sr">Filter sites</span>
              <input
                ref={p.filterRef}
                value={p.query}
                placeholder={`Filter ${p.total} sites`}
                onChange={(e) => p.onQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Escape" && p.query) {
                    e.stopPropagation();
                    p.onQuery("");
                  }
                }}
              />
              <Kbd aria-hidden>/</Kbd>
            </label>
            <label className="hm-sort">
              <span>Sort</span>
              <Select
                bare
                label=""
                value={p.sort}
                onChange={(picked) => p.onSort(picked as SortKey)}
              >
                {SORTS.map((s) => (
                  <option key={s.key} value={s.key}>
                    {s.label}
                  </option>
                ))}
              </Select>
            </label>
          </div>
        )}
        {p.loading && (
          <div className="hm-cards" aria-busy="true">
            {[0, 1, 2, 3].map((i) => (
              <div key={i} className="hm-card hm-skel">
                <span className="hm-sk" />
                <span className="hm-sk" />
              </div>
            ))}
          </div>
        )}
        {p.adding && (
          <div className="hm-card hm-adding">
            <RowButton flush onPress={p.adding.onOpen}>
              <SiteTile name={p.adding.label} busy={p.adding.running} />
              <b>{p.adding.label}</b>
            </RowButton>
            {p.adding.running ? (
              <>
                <span className="hm-muted" role="status">
                  {p.adding.phase}
                </span>
                <span className="hm-prog">
                  <i />
                </span>
                <Button size="small" onPress={p.adding.onCancel}>
                  Cancel
                </Button>
              </>
            ) : (
              <>
                <span role="alert" className="hm-muted">
                  {p.adding.failure ?? "Couldn't add the site"}
                </span>
                <Button size="small" onPress={p.adding.onDismiss}>
                  Dismiss
                </Button>
              </>
            )}
          </div>
        )}
        {p.groups.map((g) => (
          <div key={g.id}>
            <div className="hm-grp">
              <Divider title={g.title} count={g.items.length} />
            </div>
            {p.view === "grid" ? (
              <ul className="hm-cards">
                {g.items.map((s) => (
                  <li key={s.site.id}>
                    <div className={`hm-card${tone(s)}${s.overview ? "" : " unav"}`}>
                      <div className="hm-cardhd">
                        <RowButton
                          flush
                          data-site={s.site.id}
                          aria-label={s.site.name}
                          onPress={() => p.onOpen(s.site.id)}
                        >
                          <SiteTile name={s.site.name} icon={s.site.icon} />
                          <span className="hm-nm">
                            <b>{s.site.name}</b>
                            <span className="hm-mono">{repoOf(s)}</span>
                          </span>
                        </RowButton>
                        <IconButton
                          label={`${p.pins.has(s.site.id) ? "Unpin" : "Pin"} ${s.site.name}`}
                          pressed={p.pins.has(s.site.id)}
                          onPress={() => p.onPin(s.site.id)}
                        >
                          <Star on={p.pins.has(s.site.id)} />
                        </IconButton>
                      </div>
                      <dl className="hm-st3">
                        <div>
                          <dd>{num(s, "d")}</dd>
                          <dt>Drafts</dt>
                        </div>
                        <div className={cls(s, "c")}>
                          <dd>{num(s, "c")}</dd>
                          <dt>Conflicts</dt>
                        </div>
                        <div className={cls(s, "h")}>
                          <dd>{num(s, "h")}</dd>
                          <dt>Health</dt>
                        </div>
                      </dl>
                      <div className="hm-bdg">
                        <Badges s={s} />
                      </div>
                      <span className="hm-muted">{lastText(s.site.id)}</span>
                    </div>
                  </li>
                ))}
              </ul>
            ) : (
              <div className="hm-rows" role="list">
                <RowHeader
                  columns={`${ROW} 28px`}
                  narrowColumns={`${ROW_NARROW} 28px`}
                  narrow={narrow}
                >
                  <span />
                  <span>Site</span>
                  <span className="hm-r">Drafts</span>
                  <span className="hm-r">Conflicts</span>
                  <span className="hm-r">Health</span>
                  {!narrow && <span>Status</span>}
                  <span />
                </RowHeader>
                {g.items.map((s) => (
                  <div
                    key={s.site.id}
                    role="listitem"
                    className={`hm-row${tone(s)}${s.overview ? "" : " unav"}`}
                  >
                    <RowButton
                      columns={ROW}
                      narrowColumns={ROW_NARROW}
                      narrow={narrow}
                      data-site={s.site.id}
                      aria-label={s.site.name}
                      onPress={() => p.onOpen(s.site.id)}
                    >
                      <SiteTile name={s.site.name} icon={s.site.icon} />
                      <span className="hm-nm">
                        <b>{s.site.name}</b>
                        <span>{lastText(s.site.id)}</span>
                      </span>
                      <span className="hm-num">{num(s, "d")}</span>
                      <span className={`hm-num ${cls(s, "c")}`}>{num(s, "c")}</span>
                      <span className={`hm-num ${cls(s, "h")}`}>{num(s, "h")}</span>
                      {!narrow && (
                        <span className="hm-bdg">
                          <Badges s={s} />
                        </span>
                      )}
                    </RowButton>
                    <IconButton
                      label={`${p.pins.has(s.site.id) ? "Unpin" : "Pin"} ${s.site.name}`}
                      pressed={p.pins.has(s.site.id)}
                      onPress={() => p.onPin(s.site.id)}
                    >
                      <Star on={p.pins.has(s.site.id)} />
                    </IconButton>
                  </div>
                ))}
              </div>
            )}
          </div>
        ))}
        {p.query && (
          <p className="hm-muted hm-clear">
            {matches} of {p.total} match “{p.query}”.{" "}
            <Button size="small" onPress={() => p.onQuery("")}>
              Clear filter
            </Button>
          </p>
        )}
      </div>
    </section>
  );
}
