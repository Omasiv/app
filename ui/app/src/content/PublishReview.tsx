import { useCallback, useEffect, useMemo, useState } from "react";
import { Text, View } from "@tamagui/core";
import { Button, Dialog, Kbd, Notice, Spinner } from "@pressroom/components";
import { useCommands } from "@pressroom/commands";
import { conflictOf, errorText, type Bridge, type DraftChanges, type DraftRef, type Entry, type PublishResult, type SiteSummary } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { useDeployStatus } from "./DeployStatus";
import { BodyDiffView, ChangeCard, FieldDiffView, formatSize, type CardKind } from "./ReviewCards";
import { diffFields, diffLines } from "./review";

export interface PublishReviewProps {
  bridge: Bridge;
  siteId: string;
  draft: DraftRef;
  /** The "Also publish to atproto" opt-in; `show` only for entries of an explicit collection. */
  atproto?: { show: boolean; checked: boolean; onChange(v: boolean): void };
  /** Poll interval for the deploy steps, ms. */
  deployInterval?: number;
  onClose(): void;
  /** The publish succeeded; the dialog stays open to show the deploy. */
  onPublished(r: PublishResult): void;
  /** The published file changed under the draft: the conflict dialog takes over. */
  onConflict(): void;
  /** The draft moved since the review opened (stale): the review closes and the screen offers a reload. Without it the error shows in the review. */
  onStale?(message: string): void;
}

interface Loaded {
  entry: Entry;
  published: Entry | null;
  changes: DraftChanges;
  site: SiteSummary | null;
}

const words = (s: string) => s.trim().split(/\s+/).filter(Boolean).length;
const repoOf = (url: string) => url.replace(/^[a-z+]+:\/\/[^/]+\//i, "").replace(/\.git$/, "");
const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

/** The step before publishing: what changes (fields, body, files), what to check, then the deploy. */
export function PublishReview({ bridge, siteId, draft, atproto, deployInterval, onClose, onPublished, onConflict, onStale }: PublishReviewProps) {
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [loadError, setLoadError] = useState("");
  const [phase, setPhase] = useState<"review" | "publishing" | "published">("review");
  const [error, setError] = useState("");
  const [result, setResult] = useState<PublishResult | null>(null);
  const online = useOnline();

  useEffect(() => {
    let live = true;
    (async () => {
      const [entry, changes, published, sites] = await Promise.all([
        bridge.getEntry(siteId, draft.entry),
        bridge.getDraftChanges(siteId, draft),
        bridge.getPublished(siteId, draft.entry).catch(() => null), // a new entry has no published version
        bridge.listSites().catch(() => [] as SiteSummary[]),
      ]);
      if (live) setLoaded({ entry, changes, published, site: sites.find((s) => s.id === siteId) ?? null });
    })().catch((e) => {
      if (!live) return;
      // The draft was published or discarded elsewhere: the editor reloads instead of leaving a dead end here.
      if (conflictOf(e)?.kind === "stale" && onStale) {
        onStale(errorText(e));
        onClose();
      } else setLoadError(errorText(e));
    });
    return () => {
      live = false;
    };
  }, [bridge, siteId, draft]);

  const go = useCallback(async () => {
    setPhase("publishing");
    setError("");
    try {
      const r = await bridge.publish(siteId, draft, atproto?.show && atproto.checked ? { atproto: true } : undefined);
      setResult(r);
      setPhase("published");
      onPublished(r);
    } catch (e) {
      const kind = conflictOf(e)?.kind;
      if (kind === "path") {
        onConflict();
        onClose();
        return;
      }
      if (kind === "stale" && onStale) {
        onStale(errorText(e));
        onClose();
        return;
      }
      setError(errorText(e));
      setPhase("review");
    }
  }, [bridge, siteId, draft, atproto, onPublished, onConflict, onStale, onClose]);

  const ready = !!loaded && phase === "review" && online;
  useCommands([{ id: "publish-review.confirm", title: "Publish", keys: "$mod+Enter", group: "Publish", allowInInputs: true, enabled: ready, run: () => void go() }]);

  const view = useMemo(() => {
    if (!loaded) return null;
    const { entry, published, changes } = loaded;
    const kind: CardKind = entry.pending === "delete" ? "deleted" : published ? "changed" : "added";
    const fields = kind === "deleted" ? [] : diffFields(published?.fields ?? {}, entry.fields, entry.keys);
    const lines = kind === "deleted" ? [] : diffLines(published?.body ?? "", entry.body);
    const delta = kind === "deleted" ? 0 : words(entry.body) - words(published?.body ?? "");
    const summary = [
      delta !== 0 && `${delta > 0 ? "+" : "−"}${plural(Math.abs(delta), "word")}`,
      fields.length > 0 && plural(fields.length, "field"),
    ].filter(Boolean).join(" · ");
    const others = changes.files.filter((f) => f.path !== entry.ref.path);
    const warnings = [...(entry.warnings ?? []), ...(changes.behind ? ["The published version changed since your draft began; publishing will ask you to choose a version."] : [])];
    return { entry, kind, fields, lines, summary, others, warnings };
  }, [loaded]);

  const count = view ? 1 + view.others.length : 0;
  const siteName = loaded?.site?.name ?? "the site";
  const branch = loaded?.site?.branch || "main";
  const title = view ? `Publish ${plural(count, "change")} to ${siteName}` : "Review and publish";
  const deploy = useDeployStatus(bridge, siteId, result?.mainRev ?? "", deployInterval);

  return (
    <Dialog
      open width={720} title={title}
      description={loaded?.site ? `Merges into ${branch} on ${repoOf(loaded.site.repoUrl)}. Your host deploys from there.` : undefined}
      onOpenChange={(o) => {
        if (!o && phase !== "publishing") onClose();
      }}
      actions={
        phase === "published" ? (
          <Button onPress={onClose}>Close</Button>
        ) : (
          <>
            <Button onPress={onClose} disabled={phase === "publishing"}>Cancel</Button>
            <Button variant="primary" onPress={() => void go()} disabled={!ready}>
              Publish <Kbd>⌘↵</Kbd>
            </Button>
          </>
        )
      }
    >
      <View gap="2.5" maxHeight={460} overflow="scroll">
        {!view && !loadError && <Spinner label="Loading the changes" />}
        {loadError && <Notice kind="error" title="Couldn't load the changes.">{loadError}</Notice>}
        {view && view.warnings.length > 0 && (
          <Notice kind="warn" title={`${plural(view.warnings.length, "thing")} to check.`}>{view.warnings.join(" ")}</Notice>
        )}
        {view && (
          <ChangeCard
            kind={view.kind} open
            title={typeof view.entry.fields.title === "string" && view.entry.fields.title ? view.entry.fields.title : view.entry.slug}
            path={view.entry.ref.path} summary={view.summary || undefined}
          >
            {view.kind === "deleted" ? (
              <Text fontFamily="body" fontSize={12} color="$muted">This entry is deleted from the site when you publish.</Text>
            ) : (
              <>
                <FieldDiffView fields={view.fields} />
                <BodyDiffView lines={view.lines} />
              </>
            )}
          </ChangeCard>
        )}
        {view?.others.map((f) => (
          <ChangeCard
            key={f.path} kind={f.kind} title={f.path.split("/").pop() ?? f.path} path={f.path}
            summary={f.kind === "deleted" ? undefined : [formatSize(f.size), f.lfs && "Git LFS"].filter(Boolean).join(" · ")}
          />
        ))}
        {!online && phase === "review" && <Notice kind="info" title="You're offline.">Publishing needs a connection.</Notice>}
        {error && <Notice kind="error" title="Publish failed.">{error}</Notice>}
        {atproto?.show && phase !== "published" && (
          <label style={{ display: "flex", gap: 6, alignItems: "center", fontSize: 12 }}>
            <input type="checkbox" checked={atproto.checked} onChange={(e) => atproto.onChange(e.target.checked)} /> Also publish to atproto
          </label>
        )}
        {phase === "published" && <Steps branch={branch} deploy={deploy} />}
      </View>
    </Dialog>
  );
}

function Steps({ branch, deploy }: { branch: string; deploy: ReturnType<typeof useDeployStatus> }) {
  const { status, error, settled } = deploy;
  const noHost = /needs a site on GitHub/.test(error) || (settled && !error && status?.state === "none");
  const label = error && !noHost ? "Deploy status unavailable" : status?.state === "pending" ? "Deploying" : status?.state === "failure" ? "Deploy failed" : status?.state === "success" ? "Deployed" : "Waiting for your host";
  return (
    <View gap="1" role="status" aria-live="polite">
      <Step state="done">{`Pushed to ${branch}`}</Step>
      {!noHost && <Step state={status?.state === "success" ? "done" : status?.state === "failure" || (error && settled) ? "failed" : "now"}>{label}</Step>}
      {!noHost && !error && <Step state={status?.state === "success" ? "done" : "later"}>Live</Step>}
      <Text fontFamily="body" fontSize={11} color="$muted">
        {noHost ? "Your host did not report a deploy for this commit." : "You can close this; the deploy keeps going."}
      </Text>
    </View>
  );
}

function Step({ state, children }: { state: "done" | "now" | "failed" | "later"; children: string }) {
  return (
    <View flexDirection="row" alignItems="center" gap="2">
      {state === "now" ? <Spinner /> : <Text fontFamily="body" fontSize={12} color={state === "done" ? "$green" : state === "failed" ? "$red" : "$faint"} aria-hidden>{state === "done" ? "✓" : state === "failed" ? "✗" : "○"}</Text>}
      <Text fontFamily="body" fontSize={12} color={state === "later" ? "$faint" : "$text"}>{children}</Text>
    </View>
  );
}
