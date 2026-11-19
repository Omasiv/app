import { useCallback, useEffect, useMemo, useState } from "react";
import { Text, View } from "@tamagui/core";
import { Button, Dialog, Kbd, Notice, Spinner } from "@pressroom/components";
import { useCommands } from "@pressroom/commands";
import { conflictOf, errorText, type Bridge, type DraftRef, type PublishResult } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { useDeployStatus } from "./DeployStatus";
import { ChangeCard, EntryChangeCard, formatSize } from "./ReviewCards";
import { describeChange, loadChange, plural, repoOf, type Loaded } from "./review/change";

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
  /** There was no connection: the publish was queued and the next sync carries it out. Nothing is published yet. */
  onQueued?(r: PublishResult): void;
  /** The published file changed under the draft: the conflict dialog takes over. */
  onConflict(): void;
  /** The draft moved since the review opened (stale): the review closes and the screen offers a reload. Without it the error shows in the review. */
  onStale?(message: string): void;
}

/** The step before publishing: what changes (fields, body, files), what to check, then the deploy. */
export function PublishReview({ bridge, siteId, draft, atproto, deployInterval, onClose, onPublished, onQueued, onConflict, onStale }: PublishReviewProps) {
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [loadError, setLoadError] = useState("");
  const [phase, setPhase] = useState<"review" | "publishing" | "published" | "queued">("review");
  const [error, setError] = useState("");
  const [result, setResult] = useState<PublishResult | null>(null);
  const online = useOnline();

  useEffect(() => {
    let live = true;
    (async () => {
      const l = await loadChange(bridge, siteId, draft);
      if (live) setLoaded(l);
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
      if (r.queued) {
        setPhase("queued");
        onQueued?.(r);
        return;
      }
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
  }, [bridge, siteId, draft, atproto, onPublished, onQueued, onConflict, onStale, onClose]);

  const ready = !!loaded && phase === "review"; // offline, a publish waits for a connection
  useCommands([{ id: "publish-review.confirm", title: "Publish", keys: "$mod+Enter", group: "Publish", allowInInputs: true, enabled: ready, run: () => void go() }]);

  const view = useMemo(() => (loaded ? describeChange(loaded) : null), [loaded]);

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
        phase === "published" || phase === "queued" ? (
          <Button onPress={onClose}>Close</Button>
        ) : (
          <>
            <Button onPress={onClose} disabled={phase === "publishing"}>Cancel</Button>
            <Button variant="primary" onPress={() => void go()} disabled={!ready}>
              {online ? "Publish" : "Publish when online"} <Kbd>⌘↵</Kbd>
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
        {view && <EntryChangeCard view={view} open />}
        {view?.others.map((f) => (
          <ChangeCard
            key={f.path} kind={f.kind} title={f.path.split("/").pop() ?? f.path} path={f.path}
            summary={f.kind === "deleted" ? undefined : [formatSize(f.size), f.lfs && "Git LFS"].filter(Boolean).join(" · ")}
          />
        ))}
        {!online && phase === "review" && <Notice kind="info" title="You're offline.">Publishing will wait until you're back online. Your work stays on this device.</Notice>}
        {phase === "queued" && <Notice kind="info" title="Waiting for a connection">It will publish when you're back online. Nothing has gone live yet.</Notice>}
        {error && <Notice kind="error" title="Publish failed.">{error}</Notice>}
        {atproto?.show && phase !== "published" && phase !== "queued" && (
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
