import { Button, IconButton, Menu, PillBar, PillBarDivider, Popover } from "@pressroom/components";
import { useState, type RefObject } from "react";
import type { AddStart } from "./AddNodeDialog";
import type { MapDisplay } from "./mapDisplay";
import type { MapCanvasHandle } from "./MapCanvas";
import { MapDisplayPanel } from "./MapDisplayPanel";
import {
  AddIcon,
  ConnectIcon,
  DisplayIcon,
  FitIcon,
  RearrangeIcon,
  RefreshIcon,
  ScopeIcon,
  ZoomInIcon,
  ZoomOutIcon,
} from "./MapIcons";
import { MAP_WORDS as W } from "./words";

export interface MapToolboxProps {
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
  onEditScope(): void;
  display: MapDisplay;
  onDisplay(patch: Partial<MapDisplay>): void;
  onResetDisplay(): void;
}

/** The floating toolbox over the canvas: add, connect, view, and map-level tools. */
export function MapToolbox(p: MapToolboxProps) {
  const [displayOpen, setDisplayOpen] = useState(false);
  return (
    <PillBar label={W.toolsLabel}>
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
      <IconButton label={W.editScope} onPress={p.onEditScope}>
        <ScopeIcon />
      </IconButton>
      <Popover
        open={displayOpen}
        onOpenChange={setDisplayOpen}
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
        <MapDisplayPanel display={p.display} onChange={p.onDisplay} onReset={p.onResetDisplay} />
      </Popover>
    </PillBar>
  );
}
