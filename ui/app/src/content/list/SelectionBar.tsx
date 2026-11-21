export interface SelectionBarProps {
  count: number;
  busy: boolean;
  onTag(): void;
  onMove(): void;
  onSetField(): void;
  onDelete(): void;
  onPublish(): void;
  /** Absent when the site cross-posts nowhere. */
  onCrossPost?(): void;
  /** Skip or un-skip a destination for the selection. */
  onCrossSkip?(): void;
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
  onCrossPost,
  onCrossSkip,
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
      {onCrossPost && (
        <button type="button" disabled={busy} onClick={onCrossPost}>
          Cross-post…
        </button>
      )}
      {onCrossSkip && (
        <button type="button" disabled={busy} onClick={onCrossSkip}>
          Skip cross-post…
        </button>
      )}
      <button type="button" disabled={busy} className="pr-primary" onClick={onPublish}>
        Publish {count}
      </button>
      <button type="button" aria-label="Clear selection" onClick={onClear}>
        Clear <kbd>esc</kbd>
      </button>
    </div>
  );
}
