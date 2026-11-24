import { useCallback, useEffect, useMemo, useState } from "react";
import { Text, View } from "@tamagui/core";
import { Button, Dialog, Kbd, Notice } from "@pressroom/components";
import { useCommands } from "@pressroom/commands";
import { conflictOf, errorText, type Bridge, type DraftRef } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { EntryChangeCard } from "./ReviewCards";
import { describeChange, loadChange, plural, repoOf, type Loaded } from "./review/change";
import { Spinner } from "../loading";

export interface PublishManyProps {
  bridge: Bridge;
  siteId: string;
  drafts: DraftRef[];
  /** Selected entries that cannot be published, shown with the reason. */
  skipped?: Array<{ title: string; reason: string }>;
  onClose(): void;
  /** Every draft has been tried; `failed` lists the entry paths that were not published. */
  onPublished(failed: string[]): void;
}

type Result = { state: "done" } | { state: "queued" } | { state: "failed"; detail: string };

/** Publishes several drafts one after the other, after a review of each. */
export function PublishMany({
  bridge,
  siteId,
  drafts,
  skipped = [],
  onClose,
  onPublished,
}: PublishManyProps) {
  const [loaded, setLoaded] = useState<Record<string, Loaded | string>>({});
  const [results, setResults] = useState<Record<string, Result>>({});
  const [phase, setPhase] = useState<"review" | "publishing" | "done">("review");
  const online = useOnline();

  useEffect(() => {
    let live = true;
    for (const d of drafts) {
      loadChange(bridge, siteId, d).then(
        (l) => live && setLoaded((cur) => ({ ...cur, [d.name]: l })),
        (e) => live && setLoaded((cur) => ({ ...cur, [d.name]: errorText(e) })),
      );
    }
    return () => {
      live = false;
    };
  }, [bridge, siteId, drafts]);

  const go = useCallback(async () => {
    setPhase("publishing");
    const failed: string[] = [];
    for (const d of drafts) {
      let r: Result = { state: "done" };
      if (typeof loaded[d.name] !== "object") {
        // Its changes could not be read, so it is not published unseen.
        setResults((cur) => ({
          ...cur,
          [d.name]: { state: "failed", detail: "couldn't be read" },
        }));
        failed.push(d.entry.path);
        continue;
      }
      try {
        const pr = await bridge.publish(siteId, d);
        if (pr.queued) r = { state: "queued" };
      } catch (e) {
        const kind = conflictOf(e)?.kind;
        r = {
          state: "failed",
          detail:
            kind === "path"
              ? "changed on the published site: open it to choose a version"
              : kind === "stale"
                ? "changed since it was opened: open it again"
                : errorText(e),
        };
      }
      if (r.state === "failed") failed.push(d.entry.path);
      setResults((cur) => ({ ...cur, [d.name]: r }));
    }
    setPhase("done");
    onPublished(failed);
  }, [bridge, siteId, drafts, loaded, onPublished]);

  // Ready once every draft has been read or has failed to be; those that failed are left out.
  const ready =
    phase === "review" &&
    drafts.every((d) => loaded[d.name] !== undefined) &&
    drafts.some((d) => typeof loaded[d.name] === "object");
  useCommands([
    {
      id: "publish-many.confirm",
      title: "Publish",
      keys: "$mod+Enter",
      group: "Publish",
      allowInInputs: true,
      enabled: ready,
      run: () => void go(),
    },
  ]);

  const site = useMemo(
    () => Object.values(loaded).find((l): l is Loaded => typeof l === "object")?.site ?? null,
    [loaded],
  );
  return (
    <Dialog
      open
      width={720}
      title={`Publish ${plural(drafts.length, "change")} to ${site?.name ?? "the site"}`}
      description={
        site
          ? `Merges into ${site.branch || "main"} on ${repoOf(site.repoUrl)}. Your host deploys from there.`
          : undefined
      }
      onOpenChange={(o) => {
        if (!o && phase !== "publishing") onClose();
      }}
      actions={
        phase === "done" ? (
          <Button variant="primary" onPress={onClose}>
            Close
          </Button>
        ) : (
          <>
            <Button onPress={onClose} disabled={phase === "publishing"}>
              Cancel
            </Button>
            <Button variant="primary" onPress={() => void go()} disabled={!ready}>
              {online ? "Publish" : "Publish when online"} <Kbd>⌘↵</Kbd>
            </Button>
          </>
        )
      }
    >
      <View gap="2.5" maxHeight={460} overflow="scroll">
        {!online && phase === "review" && (
          <Notice kind="info" title="You're offline.">
            Publishing will wait until you're back online. Your work stays on this device.
          </Notice>
        )}
        {drafts.map((d) => {
          const l = loaded[d.name];
          const r = results[d.name];
          return (
            <View key={d.name} gap="1" data-draft={d.name}>
              {l === undefined ? (
                <Spinner label={`Loading ${d.name}`} />
              ) : typeof l === "string" ? (
                <Notice kind="error" title={`Couldn't read ${d.entry.path}.`}>
                  {l}
                </Notice>
              ) : (
                <EntryChangeCard view={describeChange(l)} />
              )}
              {phase !== "review" && (
                <Text
                  fontFamily="body"
                  fontSize={12}
                  color={r?.state === "failed" ? "$red" : r?.state === "done" ? "$green" : "$muted"}
                  role="status"
                >
                  {r
                    ? r.state === "done"
                      ? "Published"
                      : r.state === "queued"
                        ? "Will publish when you're back online"
                        : `Not published: ${r.detail}`
                    : "Waiting"}
                </Text>
              )}
            </View>
          );
        })}
        {skipped.map((s) => (
          <Text
            key={s.title}
            fontFamily="body"
            fontSize={12}
            color="$muted"
          >{`Skipped ${s.title}: ${s.reason}`}</Text>
        ))}
      </View>
    </Dialog>
  );
}
