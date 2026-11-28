import type { ReactNode } from "react";
import { Button } from "@pressroom/components";

interface StatTileProps {
  label: string;
  value: ReactNode;
  /** What to know about it: when it was checked, whether it is out of date. */
  note?: ReactNode;
  onOpen?(): void;
}

/** One line of the site's status: what it is, the number or state, and a note after it. */
export function StatTile({ label, value, note, onOpen }: StatTileProps) {
  return (
    <div className="pr-overview-stat">
      <span className="pr-ov-label">{label}</span>
      {onOpen ? (
        <Button variant="link" onPress={onOpen}>
          {value}
        </Button>
      ) : (
        <strong className="pr-ov-value">{value}</strong>
      )}
      {note && <span className="pr-ov-note">{note}</span>}
    </div>
  );
}
