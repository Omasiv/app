import { Button, Dialog, toast, type ContextMenuItem } from "@pressroom/components";
import { useEffect, useState } from "react";
import type { Bridge, Subscription } from "@pressroom/bridge";
import { errorText } from "@pressroom/bridge";

/** The Reader's feed actions run from the sidebar (any screen) and are done by `FeedActionHost`. */
export const FEED_ACTION = "pr-feed-action";
/** Sent when the host changed subscriptions or read marks: the Reader reloads its lists. */
export const READER_CHANGED = "pr-reader-changed";

type Kind = "markRead" | "refresh" | "pause" | "resume" | "openSite" | "copyAddress" | "unfollow";

export const feedAction = (type: Kind, source: Subscription): void => {
  window.dispatchEvent(new CustomEvent(FEED_ACTION, { detail: { type, source } }));
};

/** Several feeds at once (all, a folder): the menu on the Feed row and on a folder. */
export const GROUP_ACTION = "pr-feed-group-action";
/** Asks the Reader to open its Add feed or Manage feeds view, from anywhere. */
export const READER_REQUEST = "pr-reader-request";
let pendingRequest: "add" | "manage" | null = null;

type GroupKind = "markRead" | "refresh";

export const groupAction = (type: GroupKind, sources: Subscription[], label: string): void => {
  window.dispatchEvent(new CustomEvent(GROUP_ACTION, { detail: { type, sources, label } }));
};

/** Open Add feed or Manage feeds in the Reader. Pair with a move to the Reader when elsewhere. */
export const requestReader = (what: "add" | "manage"): void => {
  pendingRequest = what;
  window.dispatchEvent(new Event(READER_REQUEST));
};
/** What was asked for while the Reader was not open; reading it clears it. */
export const takeReaderRequest = (): "add" | "manage" | null => {
  const r = pendingRequest;
  pendingRequest = null;
  return r;
};

/** The right-click list for the Feed row (everything) or a folder's feeds. */
export function groupMenu(
  sources: Subscription[],
  label: string,
  extra: ContextMenuItem[] = [],
): ContextMenuItem[] {
  return [
    {
      label: `Mark ${label} as read`,
      disabled: sources.reduce((n, s) => n + s.unread, 0) === 0,
      onSelect: () => groupAction("markRead", sources, label),
    },
    {
      label: `Refresh ${label}`,
      disabled: sources.length === 0,
      onSelect: () => groupAction("refresh", sources, label),
    },
    ...extra,
  ];
}

/** The right-click list for a feed in the sidebar. */
export function feedMenu(s: Subscription): ContextMenuItem[] {
  return [
    {
      label: "Mark all as read",
      disabled: s.unread === 0,
      onSelect: () => feedAction("markRead", s),
    },
    { label: "Refresh", onSelect: () => feedAction("refresh", s) },
    s.options.paused
      ? { label: "Resume checking", onSelect: () => feedAction("resume", s) }
      : { label: "Pause checking", onSelect: () => feedAction("pause", s) },
    {
      label: "Open website",
      separatorBefore: true,
      disabled: !s.siteUrl,
      onSelect: () => feedAction("openSite", s),
    },
    { label: "Copy feed address", onSelect: () => feedAction("copyAddress", s) },
    {
      label: "Unfollow…",
      danger: true,
      separatorBefore: true,
      onSelect: () => feedAction("unfollow", s),
    },
  ];
}

/** Does what the sidebar's feed menu asks, wherever you are, and asks before an unfollow. */
export function FeedActionHost({ bridge }: { bridge: Bridge }) {
  const [asking, setAsking] = useState<Subscription | null>(null);
  useEffect(() => {
    const changed = () => window.dispatchEvent(new Event(READER_CHANGED));
    const group = async (ev: Event) => {
      const { type, sources, label } = (
        ev as CustomEvent<{ type: GroupKind; sources: Subscription[]; label: string }>
      ).detail;
      try {
        if (type === "markRead") {
          let n = 0;
          for (const s of sources) {
            if (s.unread === 0) continue;
            const unread = await bridge.listFeedItems({
              sourceId: s.id,
              unreadOnly: true,
              limit: 2000,
            });
            await bridge.markFeedItems(
              unread.map((x) => ({ sourceId: x.sourceId, itemId: x.id })),
              true,
            );
            n += unread.length;
          }
          toast({ title: `Marked ${n} read in ${label}.`, kind: "success" });
        } else {
          const done = await bridge.refreshFeeds(sources.map((s) => s.id));
          const added = done.reduce((n, r) => n + r.added, 0);
          const failed = done.filter((r) => r.error).length;
          toast(
            failed
              ? { title: `Refreshed ${label}: ${failed} could not be fetched.`, kind: "warn" }
              : {
                  title: added ? `${added} new in ${label}.` : `${label} is up to date.`,
                  kind: "success",
                },
          );
        }
        changed();
      } catch (e) {
        toast({ title: errorText(e), kind: "error" });
      }
    };
    window.addEventListener(GROUP_ACTION, group);
    const fail = (e: unknown) => toast({ title: errorText(e), kind: "error" });
    const on = async (ev: Event) => {
      const { type, source: s } = (ev as CustomEvent<{ type: Kind; source: Subscription }>).detail;
      try {
        switch (type) {
          case "markRead": {
            const unread = await bridge.listFeedItems({
              sourceId: s.id,
              unreadOnly: true,
              limit: 2000,
            });
            await bridge.markFeedItems(
              unread.map((x) => ({ sourceId: x.sourceId, itemId: x.id })),
              true,
            );
            toast({ title: `Marked ${unread.length} read in ${s.title}.`, kind: "success" });
            changed();
            break;
          }
          case "refresh": {
            const [r] = await bridge.refreshFeeds([s.id]);
            toast(
              r?.error
                ? { title: `${s.title}: ${r.error}`, kind: "warn" }
                : {
                    title: r?.added ? `${r.added} new in ${s.title}.` : `${s.title} is up to date.`,
                    kind: "success",
                  },
            );
            changed();
            break;
          }
          case "pause":
          case "resume":
            await bridge.setFeedOptions(s.id, { ...s.options, paused: type === "pause" });
            changed();
            break;
          case "openSite":
            if (s.siteUrl) await bridge.openUrl(s.siteUrl);
            break;
          case "copyAddress":
            await navigator.clipboard.writeText(s.url);
            toast({ title: "Feed address copied.", kind: "success" });
            break;
          case "unfollow":
            setAsking(s);
            break;
        }
      } catch (e) {
        fail(e);
      }
    };
    window.addEventListener(FEED_ACTION, on);
    return () => {
      window.removeEventListener(FEED_ACTION, on);
      window.removeEventListener(GROUP_ACTION, group);
    };
  }, [bridge]);

  return (
    <Dialog
      alert
      open={!!asking}
      onOpenChange={(o) => !o && setAsking(null)}
      title={`Unfollow ${asking?.title ?? ""}?`}
      description="Its posts and read marks leave this device. You can follow it again later."
      actions={
        <>
          <Button onPress={() => setAsking(null)}>Keep</Button>
          <Button
            variant="danger"
            onPress={() => {
              const s = asking;
              setAsking(null);
              if (!s) return;
              bridge.unsubscribe(s.id).then(
                () => window.dispatchEvent(new Event(READER_CHANGED)),
                (e) => toast({ title: errorText(e), kind: "error" }),
              );
            }}
          >
            Unfollow
          </Button>
        </>
      }
    />
  );
}
