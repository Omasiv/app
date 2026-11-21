import type { ReactElement } from "react";
import type { Bridge, EntryRef } from "@pressroom/bridge";
import { BlueskyDialog } from "../content/BlueskyDialog";
import { DevtoPost } from "../content/DevtoPost";
import { FediversePost } from "../content/FediversePost";
import { MicropubPost } from "../content/MicropubPost";
import type { StatusExtra } from "./words";

export interface PostDialogProps {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  onDone(url: string): void;
  onCancel(): void;
}

/**
 * What the interface knows about one cross-post destination (ADR 0060). A new destination is
 * one entry here plus its post dialog; the list, panel cards and publish rows read this table.
 */
export interface DestDescriptor {
  id: string;
  name: string;
  /** One character on the icon tile. */
  mark: string;
  /** The tile's background. */
  color: string;
  /** What a post sends, in a phrase. */
  sends: string;
  /** The destination's own dialog, to write the post by hand. */
  Post(props: PostDialogProps): ReactElement;
  /** Posts again where the service already has the post: writes only the link. */
  saveLink?(bridge: Bridge, siteId: string, ref: EntryRef): Promise<void>;
  /** Facts the core's state does not carry, read just before the card is drawn. */
  check?(bridge: Bridge, siteId: string, ref: EntryRef): Promise<StatusExtra>;
}

export const DESTINATIONS: DestDescriptor[] = [
  {
    id: "bluesky",
    name: "Bluesky",
    mark: "B",
    color: "#1185fe",
    sends: "A short post with a link back to the entry",
    Post: (p) => (
      <BlueskyDialog
        bridge={p.bridge}
        siteId={p.siteId}
        entryRef={p.entryRef}
        onCancel={p.onCancel}
        onDone={(x) => p.onDone(x.url)}
      />
    ),
  },
  {
    id: "fediverse",
    name: "Fediverse",
    mark: "M",
    color: "#6364ff",
    sends: "A post with a link back to the entry",
    Post: (p) => (
      <FediversePost
        bridge={p.bridge}
        siteId={p.siteId}
        entryRef={p.entryRef}
        onCancel={p.onCancel}
        onDone={(x) => p.onDone(x.url)}
      />
    ),
    saveLink: async (b, siteId, ref) => {
      await b.postEntryToFediverse(siteId, ref, { text: "", visibility: "" });
    },
  },
  {
    id: "micropub",
    name: "Micropub",
    mark: "µ",
    color: "#d9622b",
    sends: "A post with a link back to the entry",
    Post: (p) => (
      <MicropubPost
        bridge={p.bridge}
        siteId={p.siteId}
        entryRef={p.entryRef}
        onCancel={p.onCancel}
        onDone={(x) => p.onDone(x.url)}
      />
    ),
    saveLink: async (b, siteId, ref) => {
      await b.postEntryToMicropub(siteId, ref, { text: "" });
    },
  },
  {
    id: "devto",
    name: "dev.to",
    mark: "V",
    color: "#3b49df",
    sends: "The whole article, with a link back to your site",
    Post: (p) => (
      <DevtoPost
        bridge={p.bridge}
        siteId={p.siteId}
        entryRef={p.entryRef}
        onCancel={p.onCancel}
        onDone={(x) => p.onDone(x.url)}
      />
    ),
    saveLink: async (b, siteId, ref) => {
      await b.postEntryToDevto(siteId, ref);
    },
    check: async (b, siteId, ref) => {
      const p = await b.previewDevtoArticle(siteId, ref);
      return { shortcodes: p.warnings?.length ?? 0 };
    },
  },
];

/** The descriptor for a destination id; an unknown id still gets a plain one. */
export function destinationFor(id: string, name = id): DestDescriptor {
  return (
    DESTINATIONS.find((d) => d.id === id) ?? {
      id,
      name,
      mark: name.slice(0, 1).toUpperCase(),
      color: "var(--faint)",
      sends: "A post",
      Post: () => <></>,
    }
  );
}
