import {
  Filter,
  Maximize,
  PanelRight,
  Plus,
  RefreshCw,
  Search,
  Share2,
  Shuffle,
  SlidersHorizontal,
  Upload,
  ZoomIn,
  ZoomOut,
} from "lucide-react";
import { liftLucide } from "@omasiv/components";

/** The map toolbox's icons, 16 px. Decorative: the button carries the name. */
export const SearchIcon = liftLucide("SearchIcon", Search);
export const AddIcon = liftLucide("AddIcon", Plus);
export const ConnectIcon = liftLucide("ConnectIcon", Share2);
export const ZoomInIcon = liftLucide("ZoomInIcon", ZoomIn);
export const ZoomOutIcon = liftLucide("ZoomOutIcon", ZoomOut);
export const FitIcon = liftLucide("FitIcon", Maximize);
export const RearrangeIcon = liftLucide("RearrangeIcon", Shuffle);
export const RefreshIcon = liftLucide("RefreshIcon", RefreshCw);
export const PanelIcon = liftLucide("PanelIcon", PanelRight);
export const ExportIcon = liftLucide("ExportIcon", Upload);
export const FilterIcon = liftLucide("FilterIcon", Filter);
export const DisplayIcon = liftLucide("DisplayIcon", SlidersHorizontal);
