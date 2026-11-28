import { useCommands } from "@pressroom/commands";
import type { MapGraphNode } from "@pressroom/bridge";

export interface MapCommandActions {
  refreshing: boolean;
  /** The selected node, when a connection can start from it (none is in progress). */
  connectable: MapGraphNode | null;
  search(): void;
  addNode(): void;
  editScope(): void;
  refresh(): void;
  /** An export is running. */
  exporting: boolean;
  /** Asks where to save the SVG or the Mermaid render (the same as the toolbox's Save as). */
  saveAs(kind: "svg" | "mermaid"): void;
  startConnect(node: MapGraphNode): void;
  /** A connection is being drawn: Escape stops it. */
  connecting: boolean;
  cancelConnect(): void;
}

/**
 * The map screen's actions in the command registry, so the palette lists them while the map is
 * open. No shortcuts: the screen has none of its own yet. "New map" is a global palette action
 * and works from here without registering anything.
 */
export function useMapCommands(a: MapCommandActions): void {
  useCommands([
    {
      id: "map.search",
      title: "Search map",
      group: "Map",
      keys: "/",
      aliases: ["find node", "search nodes"],
      run: a.search,
    },
    {
      id: "map.add-node",
      title: "Add node",
      group: "Map",
      aliases: ["new node", "add idea"],
      run: a.addNode,
    },
    {
      id: "map.edit-scope",
      title: "Edit scope",
      group: "Map",
      aliases: ["scope", "change scope"],
      run: a.editScope,
    },
    {
      id: "map.refresh",
      title: "Refresh map",
      group: "Map",
      aliases: ["reload map", "refresh"],
      enabled: !a.refreshing,
      run: a.refresh,
    },
    {
      id: "map.export-svg",
      title: "Export map as SVG",
      group: "Map",
      aliases: ["export svg", "save svg", "save map image"],
      enabled: !a.exporting,
      run: () => a.saveAs("svg"),
    },
    {
      id: "map.export-mermaid",
      title: "Export map as Mermaid",
      group: "Map",
      aliases: ["export mermaid", "mermaid diagram", "save mermaid"],
      enabled: !a.exporting,
      run: () => a.saveAs("mermaid"),
    },
    {
      id: "map.cancel-connect",
      title: "Cancel connecting",
      group: "Map",
      keys: "Escape",
      palette: false,
      allowInInputs: true,
      enabled: a.connecting,
      run: a.cancelConnect,
    },
    {
      id: "map.connect",
      title: "Connect nodes",
      group: "Map",
      aliases: ["connect", "link nodes"],
      enabled: !!a.connectable,
      run: () => {
        if (a.connectable) a.startConnect(a.connectable);
      },
    },
  ]);
}
