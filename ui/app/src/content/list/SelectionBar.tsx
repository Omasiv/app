export interface SelectionBarProps {
  count: number;
  busy: boolean;
  onTag(): void;
  onMove(): void;
  onSetField(): void;
  onDelete(): void;
  onPublish(): void;
  onClear(): void;
}

/** The bar over the list while rows are selected. */
export function SelectionBar({
  count,
  busy,
  onTag,
  onMove,
  onSetField,
  onDelete,
  onPublish,
  onClear,
}: SelectionBarProps) {
  return (
    <div role="toolbar" aria-label="Selection" className="pr-selection">
      <strong>{count} selected</strong>
      <button type="button" disabled={busy} onClick={onTag}>
        Tag
      </button>
      <button type="button" disabled={busy} onClick={onMove}>
        Move
      </button>
      <button type="button" disabled={busy} onClick={onSetField}>
        Set field
      </button>
      <button type="button" disabled={busy} className="pr-danger" onClick={onDelete}>
        Delete
      </button>
      <button type="button" disabled={busy} className="pr-primary" onClick={onPublish}>
        Publish {count}
      </button>
      <button type="button" aria-label="Clear selection" onClick={onClear}>
        Clear <kbd>esc</kbd>
      </button>
    </div>
  );
}
