import { useCallback, useEffect, useState } from "react";
import { NARROW, useWidth } from "./useWidth";

// The sidebar's open or folded state. It is remembered on this device, but three things fold it
// for as long as they last: the entry editor, a narrow window and reading mode.

const SIDEBAR_KEY = "omasiv.sidebar";
const readSidebar = () => {
  try {
    return localStorage.getItem(SIDEBAR_KEY) !== "closed";
  } catch {
    return true;
  }
};

export function useSidebarLayout(editing: boolean) {
  const [sidebarOpen, setSidebarOpen] = useState(readSidebar);
  // The entry editor needs the width: it starts on the icon rail, whatever the saved choice is.
  // Opening the sidebar there is for this visit only; the saved choice is not touched.
  // A narrow window folds the sidebar too; opening it then is for this visit only as well.
  const narrow = useWidth() < NARROW;
  // Reading mode in the Reader folds the sidebar for as long as it is on.
  const [reading, setReading] = useState(false);
  const forced = editing || narrow || reading;
  const [wideInEditor, setWideInEditor] = useState(false);
  useEffect(() => {
    if (!forced) setWideInEditor(false);
  }, [forced]);
  const toggleSidebar = useCallback(() => {
    if (forced) {
      setWideInEditor((w) => !w);
      return;
    }
    setSidebarOpen((open) => {
      try {
        localStorage.setItem(SIDEBAR_KEY, open ? "closed" : "open");
      } catch {
        // A remembered layout is a convenience only.
      }
      return !open;
    });
  }, [forced]);
  const sidebarShown = forced ? wideInEditor : sidebarOpen;
  return { sidebarShown, toggleSidebar, reading, setReading };
}
