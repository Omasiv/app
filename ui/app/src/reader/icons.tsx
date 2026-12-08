import {
  AlignLeft,
  Bookmark,
  Check,
  ChevronLeft,
  ChevronRight,
  ClipboardPaste,
  Copy,
  ExternalLink,
  FastForward,
  FileText,
  Folder,
  Globe,
  Headphones,
  Heart,
  Library,
  Link,
  List,
  Mail,
  Maximize2,
  Minimize2,
  Monitor,
  MessageSquare,
  Pause,
  Play,
  Plus,
  Quote,
  RefreshCw,
  Reply,
  Rewind,
  Rss,
  Search,
  SkipForward,
  SlidersHorizontal,
  Star,
  Trash2,
  TriangleAlert,
  X,
  type LucideIcon,
} from "lucide-react";
import { BlueskyIcon } from "@omasiv/components";

const ICONS = {
  globe: Globe,
  text: AlignLeft,
  rss: Rss,
  search: Search,
  check: Check,
  refresh: RefreshCw,
  plus: Plus,
  close: X,
  open: ExternalLink,
  star: Star,
  reply: Reply,
  like: Heart,
  bookmark: Bookmark,
  quote: Quote,
  warn: TriangleAlert,
  mail: Mail,
  sliders: SlidersHorizontal,
  link: Link,
  folder: Folder,
  library: Library,
  standard: FileText,
  device: Monitor,
  comment: MessageSquare,
  play: Play,
  pause: Pause,
  skip: SkipForward,
  back15: Rewind,
  fwd30: FastForward,
  headphones: Headphones,
  list: List,
  copy: Copy,
  trash: Trash2,
  paste: ClipboardPaste,
  prev: ChevronLeft,
  next: ChevronRight,
  expand: Maximize2,
  shrink: Minimize2,
} satisfies Record<string, LucideIcon>;

export type IconName = keyof typeof ICONS | "bluesky";

/** A small stroked icon from the reader's set; decorative unless it has a label. */
export function Icon({ name, label }: { name: IconName; label?: string }) {
  const aria = {
    "aria-hidden": label ? undefined : true,
    "aria-label": label,
    role: label ? "img" : undefined,
  };
  if (name === "bluesky") {
    return <BlueskyIcon className="ctl-svg" size={16} {...aria} />;
  }
  const Glyph = ICONS[name];
  return <Glyph className="ctl-svg" size={16} strokeWidth={1.75} {...aria} />;
}
