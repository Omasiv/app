import { Badge, Card, Menu } from "@pressroom/components";
import type { MapSummary, MapView } from "@pressroom/bridge";
import { useEffect, useMemo, useRef } from "react";
import { whenText } from "../library/badges";
import { draftOf, scopeLine } from "./scopeDraft";
import { thumbnail, THUMB_H, THUMB_W } from "./thumbnail";
import { MAP_WORDS as W } from "./words";

export interface MapCardProps {
  map: MapSummary;
  /** The map as read, once it has been (a card reads its map when it scrolls into view). */
  view?: MapView;
  failed?: boolean;
  /** The card came into view: read its map. */
  onVisible(): void;
  onOpen(): void;
  onEditScope(): void;
  onRefresh(): void;
  onDelete(): void;
}

/** A static picture of a map: dots by kind on thin links, from saved positions or a fixed layout. */
export function MapThumb({ view }: { view?: MapView }) {
  const thumb = useMemo(
    () => (view ? thumbnail(view.graph.nodes, view.graph.edges) : null),
    [view],
  );
  return (
    <svg
      className="pr-thumb"
      viewBox={`0 0 ${THUMB_W} ${THUMB_H}`}
      preserveAspectRatio="xMidYMid meet"
      aria-hidden="true"
      data-thumb={thumb ? thumb.dots.length : "pending"}
    >
      {thumb?.lines.map((l, i) => (
        <line key={i} className="pr-thumb-line" x1={l.x1} y1={l.y1} x2={l.x2} y2={l.y2} />
      ))}
      {thumb?.dots.map((d) => (
        <circle
          key={d.key}
          className={`pr-map-dot pr-map-k-${d.type}`}
          cx={d.x}
          cy={d.y}
          r={3.2}
          data-thumb-dot={d.type}
        />
      ))}
    </svg>
  );
}

/** One map on the Maps page: its picture, scope, size and when it changed; click to open. */
export function MapCard({
  map,
  view,
  failed,
  onVisible,
  onOpen,
  onEditScope,
  onRefresh,
  onDelete,
}: MapCardProps) {
  const ref = useRef<HTMLDivElement>(null);
  // The picture is read when the card scrolls into view; without observers it is read at once.
  useEffect(() => {
    const el = ref.current;
    if (!el || typeof IntersectionObserver === "undefined") {
      onVisible();
      return;
    }
    const watch = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting)) {
        onVisible();
        watch.disconnect();
      }
    });
    watch.observe(el);
    return () => watch.disconnect();
    // Reports once per mounted card.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  const scope = view ? scopeLine(draftOf(view.scope)) || W.noScope : "";
  const issues = view?.diagnostics.length ?? 0;
  return (
    <Card
      openLabel={W.openMap(map.title)}
      onOpen={onOpen}
      media={
        <div ref={ref} className="pr-thumb-box">
          {failed ? (
            <span className="pr-thumb-note">{W.previewFailed}</span>
          ) : (
            <MapThumb view={view} />
          )}
        </div>
      }
      actions={
        <Menu
          label={W.mapActions(map.title)}
          items={[
            { label: W.openItem, onSelect: onOpen },
            { label: W.editScope, onSelect: onEditScope },
            { label: W.refreshItem, onSelect: onRefresh },
            { label: W.deleteItem, onSelect: onDelete, danger: true },
          ]}
        />
      }
    >
      <strong className="pr-card-title">{map.title}</strong>
      {scope && <span className="pr-card-line">{scope}</span>}
      <span className="pr-card-line">
        {W.nodes(map.nodes)}
        {view ? `, ${W.links(view.graph.edges.length)}` : ""}
      </span>
      <span className="pr-card-line pr-card-foot">
        {W.updated(whenText(map.updated))}
        {issues > 0 && <Badge state="warn">{W.issues(issues)}</Badge>}
      </span>
    </Card>
  );
}
