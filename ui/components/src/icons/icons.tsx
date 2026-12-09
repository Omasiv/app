import {
  ArrowDown,
  ArrowUp,
  Bookmark,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  ChevronsUpDown,
  Cloud,
  Columns2,
  Crop,
  EllipsisVertical,
  File,
  FileOutput,
  Focus,
  Folder,
  Frame,
  FlipHorizontal,
  FlipVertical,
  Image,
  Info,
  LayoutGrid,
  List,
  Maximize,
  Minus,
  PaintBucket,
  PanelLeft,
  Paperclip,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  RotateCw,
  Scaling,
  Search,
  Star,
  Table,
  Trash2,
  TriangleAlert,
  Upload,
  X,
  GripVertical,
  Settings,
  Zap,
} from "lucide-react";
import { liftLucide } from "./createIcon";

export {
  AstroIcon,
  EleventyIcon,
  GitHubIcon,
  GitIcon,
  GitLabIcon,
  HugoIcon,
  JekyllIcon,
  ZolaIcon,
  BlueskyIcon,
  AstroLogo,
} from "./brands";

export const SearchIcon = liftLucide("SearchIcon", Search);
export const GridIcon = liftLucide("GridIcon", LayoutGrid);
export const ListIcon = liftLucide("ListIcon", List);
export const FullscreenIcon = liftLucide("FullscreenIcon", Maximize);
export const PlusIcon = liftLucide("PlusIcon", Plus);
export const CloseIcon = liftLucide("CloseIcon", X);
export const GripIcon = liftLucide("GripIcon", GripVertical);
export const CheckIcon = liftLucide("CheckIcon", Check);
export const TrashIcon = liftLucide("TrashIcon", Trash2);
export const RefreshIcon = liftLucide("RefreshIcon", RefreshCw);
export const WarnIcon = liftLucide("WarnIcon", TriangleAlert);
export const InfoIcon = liftLucide("InfoIcon", Info);
export const ChevronLeftIcon = liftLucide("ChevronLeftIcon", ChevronLeft);
export const ChevronRightIcon = liftLucide("ChevronRightIcon", ChevronRight);
export const ChevronDownIcon = liftLucide("ChevronDownIcon", ChevronDown);
export const ChevronUpIcon = liftLucide("ChevronUpIcon", ChevronUp);
export const ChevronsUpDownIcon = liftLucide("ChevronsUpDownIcon", ChevronsUpDown);
export const ArrowUpIcon = liftLucide("ArrowUpIcon", ArrowUp);
export const ArrowDownIcon = liftLucide("ArrowDownIcon", ArrowDown);
export const SidebarIcon = liftLucide("SidebarIcon", PanelLeft);
export const FolderIcon = liftLucide("FolderIcon", Folder);
export const FileIcon = liftLucide("FileIcon", File);
export const StarIcon = liftLucide("StarIcon", Star);
export const BoltIcon = liftLucide("BoltIcon", Zap);
export const CloudIcon = liftLucide("CloudIcon", Cloud);
export const MoreVerticalIcon = liftLucide("MoreVerticalIcon", EllipsisVertical);

/** The editor's Add menu: an image, an upload, a paperclip, a reference, a table and a rule. */
export const MediaIcon = liftLucide("MediaIcon", Image);
export const UploadIcon = liftLucide("UploadIcon", Upload);
export const AttachIcon = liftLucide("AttachIcon", Paperclip);
export const ReferenceIcon = liftLucide("ReferenceIcon", Bookmark);
export const TableIcon = liftLucide("TableIcon", Table);
export const DividerIcon = liftLucide("DividerIcon", Minus);

/** Focus mode: one paragraph in view, picked out of the page. */
export const FocusIcon = liftLucide("FocusIcon", Focus);

/** The image editor's tools. */
export const RotateLeftIcon = liftLucide("RotateLeftIcon", RotateCcw);
export const RotateRightIcon = liftLucide("RotateRightIcon", RotateCw);
export const FlipHorizontalIcon = liftLucide("FlipHorizontalIcon", FlipHorizontal);
export const FlipVerticalIcon = liftLucide("FlipVerticalIcon", FlipVertical);
export const CropIcon = liftLucide("CropIcon", Crop);
export const ResizeIcon = liftLucide("ResizeIcon", Scaling);
export const FrameIcon = liftLucide("FrameIcon", Frame);
export const FillIcon = liftLucide("FillIcon", PaintBucket);
export const ExportIcon = liftLucide("ExportIcon", FileOutput);
export const PencilIcon = liftLucide("PencilIcon", Pencil);
export const SettingsIcon = liftLucide("SettingsIcon", Settings);
export const SplitIcon = liftLucide("SplitIcon", Columns2);
