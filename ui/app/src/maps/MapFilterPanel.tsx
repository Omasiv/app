import { Button, Checkbox, Switch } from "@pressroom/components";
import type { ReactNode } from "react";
import { EDGE_KINDS } from "./mapFocus";
import { isFiltering, NODE_KINDS, toggleKind, type MapFilter } from "./mapFilter";
import { EdgeSwatch, Swatch } from "./MapLegend";
import { MAP_WORDS as W } from "./words";

export interface MapFilterPanelProps {
  filter: MapFilter;
  onChange(patch: Partial<MapFilter>): void;
}

/** One section: a heading with All and None, over rows of box, sample and label. */
function Group({
  title,
  what,
  onAll,
  onNone,
  children,
}: {
  title: string;
  what: string;
  onAll(): void;
  onNone(): void;
  children: ReactNode;
}) {
  return (
    <div role="group" aria-label={title} className="pr-map-filter-group">
      <div className="pr-map-filter-head">
        <span>{title}</span>
        <span className="pr-map-filter-bulk">
          <Button size="small" variant="link" aria-label={W.showAllOf(what)} onPress={onAll}>
            {W.all}
          </Button>
          <Button size="small" variant="link" aria-label={W.hideAllOf(what)} onPress={onNone}>
            {W.none}
          </Button>
        </span>
      </div>
      {children}
    </div>
  );
}

/** What to show: orphans, and each kind of node and edge, with its colour and shape. */
export function MapFilterPanel({ filter, onChange }: MapFilterPanelProps) {
  return (
    <div className="pr-map-display" role="dialog" aria-label={W.filterTitle}>
      <Switch
        label={W.hideOrphans}
        checked={filter.hideOrphans}
        onChange={(hideOrphans) => onChange({ hideOrphans })}
      />
      <Group
        title={W.filterNodes}
        what={W.filterNodes.toLowerCase()}
        onAll={() => onChange({ hiddenNodes: [] })}
        onNone={() => onChange({ hiddenNodes: [...NODE_KINDS] })}
      >
        {NODE_KINDS.map((type) => (
          <Checkbox
            key={type}
            checked={!filter.hiddenNodes.includes(type)}
            onChange={(on) => onChange({ hiddenNodes: toggleKind(filter.hiddenNodes, type, on) })}
            sample={<Swatch type={type} w={20} h={12} />}
            label={W.typeNames[type]}
          />
        ))}
      </Group>
      <Group
        title={W.filterEdges}
        what={W.filterEdges.toLowerCase()}
        onAll={() => onChange({ hiddenEdges: [] })}
        onNone={() => onChange({ hiddenEdges: [...EDGE_KINDS] })}
      >
        {EDGE_KINDS.map((kind) => (
          <Checkbox
            key={kind}
            checked={!filter.hiddenEdges.includes(kind)}
            onChange={(on) => onChange({ hiddenEdges: toggleKind(filter.hiddenEdges, kind, on) })}
            sample={<EdgeSwatch kind={kind} />}
            label={W.kindNames[kind]}
          />
        ))}
      </Group>
      <p className="pr-map-help">{W.filterNote}</p>
      <div className="pr-map-display-reset">
        <Button
          variant="link"
          disabled={!isFiltering(filter)}
          onPress={() => onChange({ hideOrphans: false, hiddenNodes: [], hiddenEdges: [] })}
        >
          {W.resetFilter}
        </Button>
      </div>
    </div>
  );
}
