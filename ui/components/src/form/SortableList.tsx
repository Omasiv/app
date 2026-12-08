import { useState, type ReactNode } from "react";
import { DragDropProvider } from "@dnd-kit/react";
import { isSortable, useSortable } from "@dnd-kit/react/sortable";
import { GripIcon } from "../icons";
import { orderedAnnouncement } from "./OrderedList";

export interface SortableListProps<T> {
  /** Names the list for screen readers. */
  label: string;
  items: T[];
  /** A key that stays with the item as it moves. */
  idOf(item: T): string;
  /** An item's name, for the grip's label and the announcement. */
  nameOf(item: T): string;
  /** An item moved from one zero-based position to another. */
  onReorder(from: number, to: number): void;
  /** One row's content. The grip is placed in front of it. */
  renderItem(item: T, index: number): ReactNode;
}

/** A list whose rows are reordered by dragging their grip, or from the keyboard. */
export function SortableList<T>({
  label,
  items,
  idOf,
  nameOf,
  onReorder,
  renderItem,
}: SortableListProps<T>) {
  const [announcement, setAnnouncement] = useState("");
  return (
    <DragDropProvider
      // Clearing on start makes an identical next announcement a change the live region reads out.
      onDragStart={() => setAnnouncement("")}
      onDragEnd={(event) => {
        if (event.canceled || !isSortable(event.operation.source)) return;
        const { initialIndex, index } = event.operation.source;
        if (initialIndex === index) return;
        onReorder(initialIndex, index);
        setAnnouncement(
          orderedAnnouncement(label, nameOf(items[initialIndex]), index, items.length),
        );
      }}
    >
      <ol aria-label={label} className="om-sortable">
        {items.map((item, index) => (
          <SortableRow key={idOf(item)} id={idOf(item)} index={index} name={nameOf(item)}>
            {renderItem(item, index)}
          </SortableRow>
        ))}
      </ol>
      <div aria-live="polite" className="om-ordered-announce">
        {announcement}
      </div>
    </DragDropProvider>
  );
}

function SortableRow({
  id,
  index,
  name,
  children,
}: {
  id: string;
  index: number;
  name: string;
  children: ReactNode;
}) {
  const { ref, handleRef, isDragging } = useSortable({ id, index });
  return (
    <li ref={ref} className="om-sortable-row" data-dragging={isDragging || undefined}>
      <button
        type="button"
        ref={handleRef}
        className="om-ordered-grip"
        aria-label={`Reorder ${name}`}
      >
        <GripIcon size={14} />
      </button>
      <div className="om-sortable-content">{children}</div>
    </li>
  );
}
