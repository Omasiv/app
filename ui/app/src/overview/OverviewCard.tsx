import { timeAgo } from "../drafts/Drafts";
import type { CloneProgress, SiteOverview } from "@pressroom/bridge";
import { StatTile } from "./StatTile";
import { SkelLines } from "../loading";

interface OverviewCardProps {
  overview?: SiteOverview;
  progress?: CloneProgress;
  loading?: boolean;
  error?: string;
  onOpenDrafts?(): void;
  onOpenConflicts?(): void;
  onOpenHealth?(): void;
}
const phases: Record<string, string> = {
  validating: "Validating repository",
  cloning: "Cloning repository",
  checking: "Checking repository",
  registering: "Adding site",
  completed: "Site added",
  failed: "Could not add site",
  cancelled: "Adding site cancelled",
};
const when = (iso: string) =>
  new Date(iso).toLocaleString(undefined, { dateStyle: "medium", timeStyle: "short" });

export function OverviewCard({
  overview,
  progress,
  loading,
  error,
  onOpenDrafts,
  onOpenConflicts,
  onOpenHealth,
}: OverviewCardProps) {
  return (
    <section className="pr-overview-status" aria-label="Site overview" aria-busy={!!loading}>
      {progress && (
        <p role={progress.phase === "failed" ? "alert" : "status"}>
          {phases[progress.phase] ?? progress.phase}
        </p>
      )}
      {loading && <SkelLines n={3} label="Loading site status" />}
      {error && <p role="alert">{error}</p>}
      {overview && (
        <>
          <StatTile
            label="Drafts"
            value={overview.draftCount}
            onOpen={onOpenDrafts}
            note="waiting to be published"
          />
          <StatTile
            label="Conflicts"
            value={overview.conflictCount}
            onOpen={onOpenConflicts}
            note={overview.conflictCount ? "need your decision" : "none"}
          />
          <StatTile
            label="Health"
            value={overview.health ? `${overview.health.issues} issues` : "Health unknown"}
            onOpen={onOpenHealth}
            note={
              overview.health && (
                <>
                  Checked{" "}
                  <time
                    dateTime={overview.health.checkedAt}
                    title={`${when(overview.health.checkedAt)} · revision ${overview.health.rev.slice(0, 8)}`}
                  >
                    {timeAgo(overview.health.checkedAt, Date.now())}
                  </time>
                  {overview.health.rev !== overview.rev && " · Older revision, changed since"}
                  {(overview.health.truncated || overview.health.skipped > 0) &&
                    " · Incomplete scan"}
                </>
              )
            }
          />
          <StatTile
            label="Deploy"
            value={overview.deploy ? overview.deploy.status.state : "Deploy status unknown"}
            note={
              overview.deploy && (
                <>
                  Checked{" "}
                  <time
                    dateTime={overview.deploy.checkedAt}
                    title={`${when(overview.deploy.checkedAt)} · revision ${overview.deploy.status.rev.slice(0, 8)}`}
                  >
                    {timeAgo(overview.deploy.checkedAt, Date.now())}
                  </time>
                  {overview.deploy.status.rev !== overview.rev &&
                    " · Older revision, changed since"}
                  {overview.deploy.status.url && (
                    <>
                      {" "}
                      ·{" "}
                      <a href={overview.deploy.status.url} target="_blank" rel="noreferrer">
                        View deploy checks
                      </a>
                    </>
                  )}
                </>
              )
            }
          />
        </>
      )}
    </section>
  );
}
