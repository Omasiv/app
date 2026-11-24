import { Button, Kbd } from "@pressroom/components";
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
  onClear,
}: SelectionBarProps) {
  return (
    <div role="toolbar" aria-label="Selection" className="pr-selection">
      <strong>{count} selected</strong>
      <Button disabled={busy} onPress={onTag}>
        Tag
      </Button>
      <Button disabled={busy} onPress={onMove}>
        Move
      </Button>
      <Button disabled={busy} onPress={onSetField}>
        Set field
      </Button>
      <Button variant="danger" disabled={busy} onPress={onDelete}>
        Delete
      </Button>
      {onCrossPost && (
        <Button disabled={busy} onPress={onCrossPost}>
          Cross-post…
        </Button>
      )}
      <Button variant="primary" disabled={busy} onPress={onPublish}>
        Publish {count}
      </Button>
      <button type="button" aria-label="Clear selection" onClick={onClear}>
        Clear <Kbd>esc</Kbd>
      </button>
    </div>
  );
}
