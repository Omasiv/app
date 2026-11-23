import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Text, View } from "@tamagui/core";
import { Button, Dialog, Kbd, MessageField, Notice, Spinner } from "@pressroom/components";
import { useCommands } from "@pressroom/commands";
import {
  conflictOf,
  errorText,
  type Bridge,
  type CrossPreview,
  type CrossOutcome,
  type DraftCheck,
  type DraftRef,
  type EntryRef,
  type PublishResult,
} from "@pressroom/bridge";
import { CrossPublishRows } from "../crosspost";
import { useOnline } from "../sync";
import { useDeployStatus } from "./DeployStatus";
import { ChangeCard, EntryChangeCard, formatSize } from "./ReviewCards";
import { describeChange, loadChange, plural, repoOf, type Loaded } from "./review/change";
import { FixFirstList } from "./review";

export interface PublishReviewProps {
  bridge: Bridge;
  siteId: string;
  draft: DraftRef;
  /** The "Also publish to atproto" opt-in; `show` only for entries of an explicit collection. */
  atproto?: { show: boolean; checked: boolean; onChange(v: boolean): void };
  /**
   * Cross-posting from here (ADR 0056, 0060): what each destination would send is read from the
   * draft. The posts follow a successful publish and never fail it. `onSkip` records (true) or
   * clears (false) a skip on the entry; `onSignIn` opens Settings > Services.
   */
  crosspost?: { onSkip(id: string, skipped: boolean): void; onSignIn?(): void };
  /** Poll interval for the deploy steps, ms. */
  deployInterval?: number;
  onClose(): void;
  /** The publish succeeded; the dialog stays open to show the deploy. */
  onPublished(r: PublishResult): void;
  /** There was no connection: the publish was queued and the next sync carries it out. Nothing is published yet. */
  onQueued?(r: PublishResult): void;
  /** The published file changed under the draft: the conflict dialog takes over. */
  onConflict(): void;
  /** Opens an entry from the "fix first" list, at a body line when the issue has one. The review closes after. */
  onOpenEntry?(ref: EntryRef, line?: number): void;
  /** The draft moved since the review opened (stale): the review closes and the screen offers a reload. Without it the error shows in the review. */
  onStale?(message: string): void;
}

/** The step before publishing: what changes (fields, body, files), what to check, then the deploy. */
export function PublishReview({
  bridge,
  siteId,
  draft,
  atproto,
  crosspost,
  deployInterval,
  onClose,
  onPublished,
  onQueued,
  onConflict,
  onOpenEntry,
  onStale,
}: PublishReviewProps) {
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [loadError, setLoadError] = useState("");
  const [phase, setPhase] = useState<"review" | "publishing" | "published" | "queued">("review");
  const [error, setError] = useState("");
  const [result, setResult] = useState<PublishResult | null>(null);
  const [message, setMessage] = useState("");
  // The suggestion last put in the box: a message the user changed is never overwritten.
  const suggested = useRef("");
  const [previews, setPreviews] = useState<CrossPreview[]>([]);
  const [previewsLoading, setPreviewsLoading] = useState(!!crosspost);
  const [edits, setEdits] = useState<Record<string, string>>({});
  const [asks, setAsks] = useState<string[]>([]);
  const [check, setCheck] = useState<DraftCheck | null>(null);
  const [checkError, setCheckError] = useState("");
  const online = useOnline();
  // Waiting changes to the published site go out in the same push (ADR 0062).
  const [heldCount, setHeldCount] = useState(0);
  useEffect(() => {
    let live = true;
    bridge.listHeld(siteId).then(
      (h) => live && setHeldCount(h.length),
      () => live && setHeldCount(0),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId]);

  // What to fix first: checked apart from the changes, so a failed check never blocks the review.
  useEffect(() => {
    let live = true;
    setCheck(null);
    setCheckError("");
    bridge.checkDraft(siteId, draft).then(
      (c) => live && setCheck(c),
      (e) => live && setCheckError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, draft]);

  // What each destination would send, from the draft as saved. A failure only hides the rows.
  useEffect(() => {
    if (!crosspost) return;
    let live = true;
    setPreviewsLoading(true);
    bridge
      .previewCrosspost(siteId, draft)
      .then(
        (l) => live && setPreviews(l),
        () => live && setPreviews([]),
      )
      .finally(() => live && setPreviewsLoading(false));
    return () => {
      live = false;
    };
  }, [bridge, siteId, draft, !!crosspost]);

  useEffect(() => {
    let live = true;
    (async () => {
      const l = await loadChange(bridge, siteId, draft);
      if (live) {
        setLoaded(l);
        setMessage((m) => (m === "" || m === suggested.current ? l.changes.message : m));
        suggested.current = l.changes.message;
      }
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
      const typed = message.trim();
      const going = previews.filter((x) =>
        x.mode === "auto" ? !x.skipped : asks.includes(x.dest),
      );
      const text = Object.fromEntries(
        going.filter((x) => edits[x.dest]?.trim()).map((x) => [x.dest, edits[x.dest]!]),
      );
      const ask = going.filter((x) => x.mode === "explicit").map((x) => x.dest);
      const opts = {
        ...(atproto?.show && atproto.checked ? { atproto: true } : {}),
        ...(Object.keys(text).length ? { crosspostText: text } : {}),
        ...(ask.length ? { crosspostAsk: ask } : {}),
        ...(typed && typed !== loaded?.changes.message ? { message: typed } : {}), // empty, or the suggestion as it was: the core's default
      };
      const r = await bridge.publish(siteId, draft, Object.keys(opts).length ? opts : undefined);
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
  }, [
    bridge,
    siteId,
    draft,
    atproto,
    message,
    loaded,
    previews,
    edits,
    asks,
    onPublished,
    onQueued,
    onConflict,
    onStale,
    onClose,
  ]);

  const ready = !!loaded && phase === "review"; // offline, a publish waits for a connection
  useCommands([
    {
      id: "publish-review.confirm",
      title: "Publish",
      keys: "$mod+Enter",
      group: "Publish",
      allowInInputs: true,
      enabled: ready,
      run: () => void go(),
    },
  ]);

  // Where this publish sends the entry: Always destinations it does not skip, and Ask me ones ticked.
  const active = previews.filter((x) => (x.mode === "auto" ? !x.skipped : asks.includes(x.dest)));

  const view = useMemo(() => (loaded ? describeChange(loaded) : null), [loaded]);

  const count = view ? 1 + view.others.length : 0;
  const siteName = loaded?.site?.name ?? "the site";
  const branch = loaded?.site?.branch || "main";
  const title = view ? `Publish ${plural(count, "change")} to ${siteName}` : "Review and publish";
  const deploy = useDeployStatus(bridge, siteId, result?.mainRev ?? "", deployInterval);

  return (
    <Dialog
      open
      width={720}
      title={title}
      description={
        loaded?.site
          ? `Merges into ${branch} on ${repoOf(loaded.site.repoUrl)}. Your host deploys from there.`
          : undefined
      }
      onOpenChange={(o) => {
        if (!o && phase !== "publishing") onClose();
      }}
      actions={
        phase === "published" || phase === "queued" ? (
          <Button onPress={onClose}>Close</Button>
        ) : (
          <>
            <Button onPress={onClose} disabled={phase === "publishing"}>
              Cancel
            </Button>
            <Button variant="primary" onPress={() => void go()} disabled={!ready}>
              {phase === "publishing" ? (
                <>
                  <Spinner label="Publishing" /> Publishing…
                </>
              ) : !loaded ? (
                <>
                  <Spinner label="Loading the changes" /> Loading…
                </>
              ) : (
                <>
                  {online ? "Publish" : "Publish when online"} <Kbd>⌘↵</Kbd>
                </>
              )}
            </Button>
          </>
        )
      }
    >
      <View gap="2.5" maxHeight={460} overflow="scroll">
        {!view && !loadError && <ReviewSkeleton />}
        {loadError && (
          <Notice kind="error" title="Couldn't load the changes.">
            {loadError}
          </Notice>
        )}
        {view && view.warnings.length > 0 && (
          <Notice kind="warn" title={`${plural(view.warnings.length, "thing")} to check.`}>
            {view.warnings.join(" ")}
          </Notice>
        )}
        {phase !== "published" && phase !== "queued" && (
          <FixFirstList
            check={check}
            error={checkError}
            onOpen={(r, line) => {
              onOpenEntry?.(r, line);
              onClose();
            }}
          />
        )}
        {view && <EntryChangeCard view={view} open />}
        {heldCount > 0 && phase === "review" && (
          <Text className="pr-muted">{`Also pushes ${plural(heldCount, "waiting change")}`}</Text>
        )}
        {view?.others.map((f) => (
          <ChangeCard
            key={f.path}
            kind={f.kind}
            title={f.path.split("/").pop() ?? f.path}
            path={f.path}
            summary={
              f.kind === "deleted"
                ? undefined
                : [formatSize(f.size), f.lfs && "Git LFS"].filter(Boolean).join(" · ")
            }
          />
        ))}
        {loaded && phase === "review" && (
          <MessageField value={message} onChange={setMessage} suggested={loaded.changes.message} />
        )}
        {!online && phase === "review" && (
          <Notice kind="info" title="You're offline.">
            Publishing will wait until you're back online. Your work stays on this device.
          </Notice>
        )}
        {phase === "queued" && (
          <Notice kind="info" title="Waiting for a connection">
            It will publish when you're back online. Nothing has gone live yet.
            {active.length > 0 &&
              ` The entry will be posted to ${say(active)} once it is published.`}
          </Notice>
        )}
        {error && (
          <Notice kind="error" title="Publish failed.">
            {error}
          </Notice>
        )}
        {atproto?.show && phase !== "published" && phase !== "queued" && (
          <label style={{ display: "flex", gap: 6, alignItems: "center", fontSize: 12 }}>
            <input
              type="checkbox"
              checked={atproto.checked}
              onChange={(e) => atproto.onChange(e.target.checked)}
            />{" "}
            Also publish to atproto
          </label>
        )}
        {crosspost && phase === "review" && previewsLoading && (
          <div className="pr-review-skel" aria-hidden="true">
            <span className="ctl-skel" style={{ width: "40%" }} />
            <span className="ctl-skel" style={{ width: "70%" }} />
          </div>
        )}
        {crosspost && phase === "review" && !previewsLoading && (
          <CrossPublishRows
            bridge={bridge}
            previews={previews}
            edits={edits}
            asks={asks}
            onEdit={(id, text) =>
              setEdits((e) => {
                const next = { ...e };
                if (text === null) delete next[id];
                else next[id] = text;
                return next;
              })
            }
            onAsk={(id, ask) => setAsks((l) => (ask ? [...l, id] : l.filter((x) => x !== id)))}
            onSkip={crosspost.onSkip}
            onSignIn={crosspost.onSignIn}
          />
        )}
        {phase === "publishing" && (
          <View gap="1" role="status" aria-live="polite">
            <Step state="now">{`Pushing to ${branch}…`}</Step>
            <Step state="later">Deploying</Step>
            <Step state="later">Live</Step>
          </View>
        )}
        {phase === "published" && <Steps branch={branch} deploy={deploy} />}
        {phase === "published" &&
          result?.crosspost?.map((o) => <CrossOutcomeNotice key={o.dest} outcome={o} />)}
      </View>
    </Dialog>
  );
}

/** Stands in for the change card and the message box while the changes load, so the dialog keeps its size. */
function ReviewSkeleton() {
  return (
    <div className="pr-review-skel" role="status" aria-label="Loading the changes">
      <div className="pr-review-skel-card">
        <span className="ctl-skel" style={{ width: 56, height: 18 }} />
        <span className="ctl-skel" style={{ width: "45%", height: 14 }} />
      </div>
      <div className="pr-review-skel-body">
        <span className="ctl-skel" style={{ width: "92%" }} />
        <span className="ctl-skel" style={{ width: "78%" }} />
        <span className="ctl-skel" style={{ width: "85%" }} />
        <span className="ctl-skel" style={{ width: "60%" }} />
      </div>
      <span className="ctl-skel" style={{ width: "100%", height: 36, borderRadius: 8 }} />
    </div>
  );
}

const destName = (id: string, name: string) => (id === "fediverse" ? "the fediverse" : name);

/** "Bluesky", "Bluesky and the fediverse", "a, b and c". */
function say(list: CrossPreview[]): string {
  const names = list.map((d) => destName(d.dest, d.name));
  return names.length < 2
    ? names.join("")
    : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
}

function CrossOutcomeNotice({ outcome: o }: { outcome: CrossOutcome }) {
  const where = destName(
    o.dest,
    o.dest === "bluesky"
      ? "Bluesky"
      : o.dest === "micropub"
        ? "Micropub"
        : o.dest === "devto"
          ? "dev.to"
          : o.dest,
  );
  if (o.state === "posted")
    return o.detail ? (
      <Notice kind="warn" title={`Posted to ${where}, without some images.`}>
        {o.detail} {o.url}
      </Notice>
    ) : (
      <Notice kind="info" title={`Posted to ${where}.`}>
        {o.url}
      </Notice>
    );
  if (o.state === "signedout")
    return (
      <Notice kind="warn" title={`Not posted to ${where}: signed out.`}>
        The entry is published. Sign in again in Settings, then retry from Cross-posts on the entry.
      </Notice>
    );
  return (
    <Notice kind="warn" title={`Not posted to ${where} yet.`}>
      The entry is published. {o.detail} Try again from Cross-posts on the entry.
    </Notice>
  );
}

function Steps({ branch, deploy }: { branch: string; deploy: ReturnType<typeof useDeployStatus> }) {
  const { status, error, settled } = deploy;
  const noHost =
    /needs a site on GitHub/.test(error) || (settled && !error && status?.state === "none");
  const label =
    error && !noHost
      ? "Deploy status unavailable"
      : status?.state === "pending"
        ? "Deploying"
        : status?.state === "failure"
          ? "Deploy failed"
          : status?.state === "success"
            ? "Deployed"
            : "Waiting for your host";
  return (
    <View gap="1" role="status" aria-live="polite">
      <Step state="done">{`Pushed to ${branch}`}</Step>
      {!noHost && (
        <Step
          state={
            status?.state === "success"
              ? "done"
              : status?.state === "failure" || (error && settled)
                ? "failed"
                : "now"
          }
        >
          {label}
        </Step>
      )}
      {!noHost && !error && (
        <Step state={status?.state === "success" ? "done" : "later"}>Live</Step>
      )}
      <Text fontFamily="body" fontSize={11} color="$muted">
        {noHost
          ? "Your host did not report a deploy for this commit."
          : "You can close this; the deploy keeps going."}
      </Text>
    </View>
  );
}

function Step({
  state,
  children,
}: {
  state: "done" | "now" | "failed" | "later";
  children: string;
}) {
  return (
    <View flexDirection="row" alignItems="center" gap="2">
      {state === "now" ? (
        <Spinner />
      ) : (
        <Text
          fontFamily="body"
          fontSize={12}
          color={state === "done" ? "$green" : state === "failed" ? "$red" : "$faint"}
          aria-hidden
        >
          {state === "done" ? "✓" : state === "failed" ? "✗" : "○"}
        </Text>
      )}
      <Text fontFamily="body" fontSize={12} color={state === "later" ? "$faint" : "$text"}>
        {children}
      </Text>
    </View>
  );
}
