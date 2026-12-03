import {
  Service,
  MapOp as BoundMapOp,
  type MapView as BoundMapView,
} from "../../../bindings/github.com/omasiv/app/core/api";
import {
  EdgeKind as BoundEdgeKind,
  NodeType as BoundNodeType,
} from "../../../bindings/github.com/omasiv/app/core/maps";
import type { Bridge, MapEdgeKind, MapNodeType, MapOp, MapView } from "@omasiv/bridge";

// Mind maps: the list, the graph and its edits, layout and scope. The model lives in core/maps.

// The core's node types and edge kinds are generated enums; the bridge uses string unions with the same values.
const toBoundMapOp = (o: MapOp): BoundMapOp =>
  new BoundMapOp({
    ...o,
    node: o.node ? { ...o.node, type: o.node.type as BoundNodeType } : o.node,
    edge: o.edge ? { ...o.edge, kind: o.edge.kind as BoundEdgeKind } : o.edge,
  });
const toMapView = (x: BoundMapView): MapView => ({
  ...x,
  graph: {
    ...x.graph,
    nodes: x.graph.nodes.map((n) => ({ ...n, type: n.type as MapNodeType })),
    edges: x.graph.edges.map((e) => ({ ...e, kind: e.kind as MapEdgeKind })),
    excluded: x.graph.excluded.map((e) => ({ ...e, kind: e.kind as MapEdgeKind })),
  },
});

export const mapsBridge = {
  listMaps: async () => Service.ListMaps(),
  getMap: async (id) => toMapView(await Service.GetMap(id)),
  createMap: async (input) => toMapView(await Service.CreateMap(input)),
  deleteMap: async (id, expectedRevision) => Service.DeleteMap(id, expectedRevision),
  refreshMap: async (id) => toMapView(await Service.RefreshMap(id)),
  exportMap: async (id) => ({ ...(await Service.ExportMap(id)) }),
  renderMap: async (id) => ({ ...(await Service.RenderMap(id)) }),
  editMap: async (id, expectedRevision, ops) =>
    toMapView(await Service.EditMap(id, expectedRevision, ops.map(toBoundMapOp))),
  saveMapLayout: async (id, expectedRevision, layout) =>
    toMapView(await Service.SaveMapLayout(id, expectedRevision, layout)),
  updateMapScope: async (id, expectedRevision, scope) =>
    toMapView(await Service.UpdateMapScope(id, expectedRevision, scope)),
} satisfies Partial<Bridge>;
