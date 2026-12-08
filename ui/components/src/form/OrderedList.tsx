import { useState } from "react";
import { DragDropProvider } from "@dnd-kit/react";
import { isSortable, useSortable } from "@dnd-kit/react/sortable";
import { IconButton } from "../controls/IconButton";
import { CloseIcon, GripIcon } from "../icons";

export interface OrderedItem {
  id: string;
  label: string;
}

/** What a screen reader says after a row moves: `to` is the row's new zero-based index. */
export function orderedAnnouncement(
  label: string,
  item: string,
  to: number,
  count: number,
): string {
  return `${label}: ${item} moved to position ${to + 1} of ${count}`;
}

export interface OrderedListProps {
  /** Names the list for screen readers. */
  label: string;
  items: OrderedItem[];
  /** The fewest items the list keeps: at this count, no row can be removed. */
  minItems?: number;
  /** An item moved from one position to another. */
  onReorder(from: number, to: number): void;
  onRemove(id: string): void;
}

/** A list whose rows are reordered by dragging their grip, or from the keyboard. */
export function OrderedList({ label, items, minItems = 0, onReorder, onRemove }: OrderedListProps) {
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
        setAnnouncement(orderedAnnouncement(label, items[initialIndex].label, index, items.length));
      }}
    >
      <ol aria-label={label} className="om-ordered">
        {items.map((item, index) => (
          <OrderedRow
            key={item.id}
            item={item}
            index={index}
            locked={items.length <= minItems}
            onRemove={onRemove}
          />
        ))}
      </ol>
      <div aria-live="polite" className="om-ordered-announce">
        {announcement}
      </div>
    </DragDropProvider>
  );
}

function OrderedRow({
  item,
  index,
  locked,
  onRemove,
}: {
  item: OrderedItem;
  index: number;
  locked: boolean;
  onRemove(id: string): void;
}) {
  const { ref, handleRef, isDragging } = useSortable({ id: item.id, index });
  return (
    <li ref={ref} className="om-ordered-row" data-dragging={isDragging || undefined}>
      <button
        type="button"
        ref={handleRef}
        className="om-ordered-grip"
        aria-label={`Reorder ${item.label}`}
      >
        <GripIcon size={14} />
      </button>
      <span className="om-ordered-label">{item.label}</span>
      <IconButton
        label={`Remove ${item.label}`}
        disabled={locked}
        onPress={() => onRemove(item.id)}
      >
        <CloseIcon size={14} />
      </IconButton>
    </li>
  );
}
