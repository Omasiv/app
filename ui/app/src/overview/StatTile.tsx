import type { ReactNode } from "react";

interface StatTileProps { label: string; value: ReactNode; onOpen?(): void }
export function StatTile({ label, value, onOpen }: StatTileProps) {
 return <div className="pr-overview-stat"><span>{label}</span>{onOpen
  ? <button type="button" onClick={onOpen}>{value}</button>
  : <strong>{value}</strong>}</div>;
}
