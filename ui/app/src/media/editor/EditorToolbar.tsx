import {
  Button,
  CropIcon,
  ExportIcon,
  FlipHorizontalIcon,
  FlipVerticalIcon,
  FrameIcon,
  IconButton,
  PillBar,
  PillBarDivider,
  ResizeIcon,
  RotateLeftIcon,
  RotateRightIcon,
} from "@omasiv/components";
import { TOOLS, toolLabel, type ToolId } from "./tools";

const ICONS: Record<ToolId, typeof CropIcon> = {
  crop: CropIcon,
  size: ResizeIcon,
  frame: FrameIcon,
  output: ExportIcon,
};

/**
 * The floating tool bar: rotate and flip, then the tools. Choosing a tool opens its card; choosing
 * the open tool closes it. A dot marks each tool that has changes.
 */
export function EditorToolbar({
  value,
  onChange,
  changed,
  flipH,
  flipV,
  onRotate,
  onFlipH,
  onFlipV,
}: {
  value: ToolId | null;
  onChange(tool: ToolId | null): void;
  changed: ReadonlySet<ToolId>;
  flipH: boolean;
  flipV: boolean;
  onRotate(degrees: 90 | -90): void;
  onFlipH(): void;
  onFlipV(): void;
}) {
  return (
    <PillBar label="Image tools">
      <IconButton label="Rotate left" onPress={() => onRotate(-90)}>
        <RotateLeftIcon />
      </IconButton>
      <IconButton label="Rotate right" onPress={() => onRotate(90)}>
        <RotateRightIcon />
      </IconButton>
      <IconButton label="Flip horizontally" pressed={flipH} onPress={onFlipH}>
        <FlipHorizontalIcon />
      </IconButton>
      <IconButton label="Flip vertically" pressed={flipV} onPress={onFlipV}>
        <FlipVerticalIcon />
      </IconButton>
      <PillBarDivider />
      {TOOLS.map((t) => {
        const Icon = ICONS[t.id];
        const on = value === t.id;
        const dot = changed.has(t.id);
        return (
          <Button
            key={t.id}
            aria-pressed={on}
            aria-label={dot ? `${toolLabel(t.id)}, changed` : toolLabel(t.id)}
            title={toolLabel(t.id)}
            onPress={() => onChange(on ? null : t.id)}
          >
            <span className="ie-tool-inner">
              <Icon />
              <span className="ie-lab">{t.label}</span>
              {dot && <span className="ie-dot" aria-hidden="true" />}
            </span>
          </Button>
        );
      })}
    </PillBar>
  );
}
