import {
  Button,
  IconButton,
  Menu,
  PillBar,
  PillBarDivider,
  Popover,
  SearchPill,
  RowButton,
} from "@pressroom/components";
import type { MapGraphNode } from "@pressroom/bridge";
import { useEffect, useRef, useState, type RefObject } from "react";
import { nodeLabel } from "./nodeLabel";
import type { AddStart } from "./AddNodeDialog";
import type { MapDisplay } from "./mapDisplay";
import { isFiltering, type MapFilter } from "./mapFilter";
import { MapFilterPanel } from "./MapFilterPanel";
import type { MapCanvasHandle } from "./MapCanvas";
import { MapDisplayPanel } from "./MapDisplayPanel";
import {
  AddIcon,
  ConnectIcon,
  DisplayIcon,
  ExportIcon,
  FitIcon,
  RearrangeIcon,
  RefreshIcon,
  FilterIcon,
  SearchIcon,
  ZoomInIcon,
  ZoomOutIcon,
} from "./MapIcons";
import type { MapExporter } from "./useMapExport";
import { MAP_WORDS as W } from "./words";

/** The search field of the toolbox: open or not, what is typed, what it found. */
export interface MapSearchControl {
  open: boolean;
  query: string;
  matches: MapGraphNode[];
  setOpen(open: boolean): void;
  setQuery(query: string): void;
  /** Selects a node and brings it into view. */
  pick(node: MapGraphNode): void;
}

export interface MapToolboxProps {
  search: MapSearchControl;
  /** Zoom and fit act on the canvas. */
  canvas: RefObject<MapCanvasHandle | null>;
  /** An edit is running: editing tools wait. */
  busy: boolean;
  /** The zoom now, 1 being 100%. */
  zoom: number;
  onAdd(start: AddStart): void;
  /** Connect works from the selected node; pressed while a connection is being drawn. */
  connect: { enabled: boolean; active: boolean; toggle(): void };
  onRearrange(): void;
  refreshing: boolean;
  onRefresh(): void;
  exporter: MapExporter;
  onEditScope(): void;
  filter: MapFilter;
  onFilter(patch: Partial<MapFilter>): void;
  display: MapDisplay;
  onDisplay(patch: Partial<MapDisplay>): void;
  onResetDisplay(): void;
  /** The minimap is showing. */
  minimapShown: boolean;
}

/** The floating toolbox over the canvas: add, connect, view, and map-level tools. */
export function MapToolbox(p: MapToolboxProps) {
  const [displayOpen, setDisplayOpen] = useState(false);
  const s = p.search;
  const input = useRef<HTMLInputElement>(null);
  /** Where Enter goes next among the matches. */
  const [at, setAt] = useState(0);
  useEffect(() => setAt(0), [s.query]);
  useEffect(() => {
    if (s.open) input.current?.focus();
  }, [s.open]);
  const close = () => {
    s.setOpen(false);
    s.setQuery("");
  };
  return (
    <>
      <PillBar label={W.toolsLabel}>
        <IconButton
          label={W.searchTool}
          pressed={s.open}
          onPress={() => (s.open ? close() : s.setOpen(true))}
        >
          <SearchIcon />
        </IconButton>
        {s.open && (
          <SearchPill
            label={W.searchLabel}
            placeholder={W.searchPlaceholder}
            value={s.query}
            onChange={s.setQuery}
            inputRef={input}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.preventDefault();
                e.stopPropagation();
                close();
              } else if (e.key === "Enter" && s.matches.length > 0) {
                e.preventDefault();
                s.pick(s.matches[at % s.matches.length]!);
                setAt(at + 1);
              }
            }}
          />
        )}
        <PillBarDivider />
        <MapToolsBody {...p} displayOpen={displayOpen} setDisplayOpen={setDisplayOpen} />
      </PillBar>
      {s.open && s.query.trim() !== "" && (
        <ul className="pr-map-search-results" aria-label={W.searchResults}>
          {s.matches.length === 0 && <li className="pr-map-search-none">{W.noMatches}</li>}
          {s.matches.slice(0, 8).map((n) => (
            <li key={n.key}>
              <RowButton appearance="mapSearch" onPress={() => s.pick(n)}>
                <span className={`pr-map-dot pr-map-k-${n.type}`} aria-hidden="true" />
                {nodeLabel(n)}
              </RowButton>
            </li>
          ))}
          {s.matches.length > 8 && (
            <li className="pr-map-search-none">{W.matchCount(s.matches.length)}</li>
          )}
        </ul>
      )}
    </>
  );
}

function MapToolsBody(
  p: MapToolboxProps & { displayOpen: boolean; setDisplayOpen(o: boolean): void },
) {
  const { displayOpen, setDisplayOpen } = p;
  const [filterOpen, setFilterOpen] = useState(false);
  return (
    <>
      <Menu
        label={W.addMenu}
        icon={<AddIcon />}
        disabled={p.busy}
        items={[
          { label: W.addPlanItem, onSelect: () => p.onAdd({ mode: "plan" }) },
          { label: W.addEntryItem, onSelect: () => p.onAdd({ mode: "library", type: "entry" }) },
          { label: W.addNoteItem, onSelect: () => p.onAdd({ mode: "library", type: "note" }) },
          { label: W.addSavedItem, onSelect: () => p.onAdd({ mode: "library", type: "saved" }) },
          { label: W.addLinkItem, onSelect: () => p.onAdd({ mode: "library", type: "url" }) },
        ]}
      />
      <IconButton
        label={W.connectTool}
        pressed={p.connect.active}
        disabled={p.busy || (!p.connect.enabled && !p.connect.active)}
        onPress={p.connect.toggle}
      >
        <ConnectIcon />
      </IconButton>
      <PillBarDivider />
      <IconButton label={W.zoomIn} onPress={() => p.canvas.current?.zoomIn()}>
        <ZoomInIcon />
      </IconButton>
      <IconButton label={W.zoomOut} onPress={() => p.canvas.current?.zoomOut()}>
        <ZoomOutIcon />
      </IconButton>
      <Button
        size="small"
        variant="ghost"
        aria-label={W.actualSize(Math.round(p.zoom * 100))}
        title={W.actualSize(Math.round(p.zoom * 100))}
        onPress={() => p.canvas.current?.actualSize()}
      >
        {`${Math.round(p.zoom * 100)}%`}
      </Button>
      <IconButton label={W.fitView} onPress={() => p.canvas.current?.fit()}>
        <FitIcon />
      </IconButton>
      <IconButton label={W.rearrange} onPress={p.onRearrange}>
        <RearrangeIcon />
      </IconButton>
      <PillBarDivider />
      <IconButton
        label={p.refreshing ? W.refreshing : W.refresh}
        disabled={p.refreshing}
        onPress={p.onRefresh}
      >
        <RefreshIcon />
      </IconButton>
      <Menu
        label={W.exportMenu}
        icon={<ExportIcon />}
        disabled={p.exporter.busy}
        items={[
          { label: W.saveSvgItem, onSelect: () => void p.exporter.saveAs("svg") },
          { label: W.saveMermaidItem, onSelect: () => void p.exporter.saveAs("mermaid") },
          { label: W.exportLibraryItem, onSelect: () => void p.exporter.exportToLibrary() },
          { label: W.copyMermaidItem, onSelect: () => void p.exporter.copyMermaid() },
        ]}
      />
      <Popover
        open={filterOpen}
        onOpenChange={setFilterOpen}
        label={W.filterTitle}
        placement="bottom"
        trigger={
          <IconButton
            label={W.filterTool}
            aria-haspopup="dialog"
            aria-expanded={filterOpen}
            pressed={filterOpen || isFiltering(p.filter)}
          >
            <FilterIcon />
          </IconButton>
        }
      >
        <MapFilterPanel filter={p.filter} onChange={p.onFilter} />
      </Popover>
      <Popover
        open={displayOpen}
        onOpenChange={setDisplayOpen}
        label={W.displayTitle}
        placement="bottom"
        trigger={
          <IconButton
            label={W.displayTool}
            aria-haspopup="dialog"
            aria-expanded={displayOpen}
            pressed={displayOpen}
          >
            <DisplayIcon />
          </IconButton>
        }
      >
        <MapDisplayPanel
          display={p.display}
          onChange={p.onDisplay}
          onReset={p.onResetDisplay}
          minimapShown={p.minimapShown}
          onEditScope={() => {
            setDisplayOpen(false);
            p.onEditScope();
          }}
        />
      </Popover>
    </>
  );
}
