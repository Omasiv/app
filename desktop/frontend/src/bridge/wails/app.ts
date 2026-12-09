import { Browser, Dialogs, Events, Window } from "@wailsio/runtime";
import { ExportSaver } from "../../../bindings/github.com/omasiv/app/desktop/platform";
import { Lister as FontLister } from "../../../bindings/github.com/omasiv/app/desktop/fonts";
import { Page as CapturePage } from "../../../bindings/github.com/omasiv/app/desktop/capture";
import { Page as ImageEditorPage } from "../../../bindings/github.com/omasiv/app/desktop/imageeditor";
import { Page as NotifyPage } from "../../../bindings/github.com/omasiv/app/desktop/notify";
import { Page as UpdatesPage } from "../../../bindings/github.com/omasiv/app/desktop/updates";
import type { Status as BoundUpdateStatus } from "../../../bindings/github.com/omasiv/app/desktop/updates";
import { Service } from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Bridge,
  EditorPayload,
  EditorResult,
  NotificationKind,
  NotificationOutcome,
  NotificationStatus,
  UpdateStatus,
} from "@omasiv/bridge";

// The shell's own surface: window, menus, dialogs, capture, the image editor, updates,
// notifications and app-wide maintenance.

/** The bound update status as the bridge type. The field names and phase values match. */
function toUpdateStatus(s: BoundUpdateStatus): UpdateStatus {
  return {
    currentVersion: s.currentVersion,
    channel: s.channel as UpdateStatus["channel"],
    phase: s.phase as UpdateStatus["phase"],
    availableVersion: s.availableVersion,
    signed: s.signed,
    automatic: s.automatic,
    lastChecked: s.lastChecked,
    error: s.error,
  };
}

// The image editor's bindings use Go's field names (Go structs carry no JSON tags); the bridge uses
// the camelCase contract in @omasiv/bridge. These map between the two.
function toBoundPayload(p: EditorPayload) {
  return {
    Kind: p.kind,
    SiteID: p.siteId,
    ItemID: p.itemId ?? "",
    Target: p.target ?? "",
    Key: p.key ?? "",
    Name: p.name,
    Mime: p.mime,
    Data: p.data ?? "",
  };
}

function fromBoundPayload(p: {
  Kind: string;
  SiteID: string;
  ItemID: string;
  Target: string;
  Key: string;
  Name: string;
  Mime: string;
  Data: string;
}): EditorPayload {
  return {
    kind: p.Kind as EditorPayload["kind"],
    siteId: p.SiteID,
    itemId: p.ItemID || undefined,
    target: p.Target || undefined,
    key: p.Key || undefined,
    name: p.Name,
    mime: p.Mime,
    data: p.Data || undefined,
  };
}

function toBoundResult(r: EditorResult) {
  return {
    Kind: r.kind,
    Ref: r.ref,
    Edited: r.edited ? { Name: r.edited.name, Mime: r.edited.mime, Data: r.edited.data } : null,
  };
}

function fromBoundResult(r: {
  Kind: string;
  Ref: unknown;
  Edited: { Name: string; Mime: string; Data: string } | null;
}): EditorResult {
  return {
    kind: r.Kind as EditorResult["kind"],
    ref: r.Ref,
    edited: r.Edited
      ? { name: r.Edited.Name, mime: r.Edited.Mime, data: r.Edited.Data }
      : undefined,
  };
}

export const appBridge = {
  capture: {
    shortcut: () => CapturePage.Shortcut(),
    problem: () => CapturePage.Problem(),
    setShortcut: (accel) => CapturePage.SetShortcut(accel),
    clearShortcut: () => CapturePage.ClearShortcut(),
    hide: () => CapturePage.Hide(),
    saved: () => CapturePage.Saved(),
    setDirty: (dirty) => CapturePage.SetDirty(dirty),
    onScratchpadChanged: (callback) => Events.On("scratchpad-changed", () => callback()),
  },
  imageEditor: {
    open: (payload) => ImageEditorPage.Open(toBoundPayload(payload)),
    take: async () => fromBoundPayload(await ImageEditorPage.Take()),
    finish: (result) => ImageEditorPage.Finish(toBoundResult(result)),
    close: () => ImageEditorPage.Close(),
    setDirty: (dirty) => ImageEditorPage.SetDirty(dirty),
    onResult: (callback) =>
      Events.On("image-editor-result", (event) => callback(fromBoundResult(event.data))),
  },
  updates: {
    status: async () => toUpdateStatus(await UpdatesPage.Status()),
    checkNow: () => UpdatesPage.CheckNow(),
    restart: () => UpdatesPage.Restart(),
    setChannel: (channel) => UpdatesPage.SetChannel(channel),
    setAutomatic: (on) => UpdatesPage.SetAutomatic(on),
    onChange: (callback) =>
      Events.On("updates:changed", (event) =>
        callback(toUpdateStatus(event.data as BoundUpdateStatus)),
      ),
  },
  notifications: {
    status: () => NotifyPage.Status() as Promise<NotificationStatus>,
    setPref: (kind: NotificationKind, on: boolean) => NotifyPage.SetPref(kind, on),
    allow: () => NotifyPage.Allow(),
    takeOpened: () => NotifyPage.TakeOpened(),
    test: (kind) => NotifyPage.Test(kind) as Promise<NotificationOutcome>,
    onOpened: (callback) =>
      Events.On("notification-opened", (event) => callback(String(event.data ?? ""))),
  },
  version: () => Service.Version(),
  setUnsavedChanges: (dirty) => {
    void Events.Emit("unsaved-changes", dirty);
  },
  onCloseRequested: (callback) =>
    Events.On("close-requested", (event) => callback(event.data === true)),
  onMenuCommand: (callback) =>
    Events.On("menu-command", (event) => {
      if (typeof event.data === "string") callback(event.data);
    }),
  setMenuEnabled: (ids) => {
    void Events.Emit("menu-enabled", ids);
  },
  confirmClose: (quit) => {
    void Events.Emit("close-confirmed", quit === true);
  },
  pickFolder: async () => {
    const dir = await Dialogs.OpenFile({
      CanChooseDirectories: true,
      CanChooseFiles: false,
      CanCreateDirectories: false,
      Title: "Open a folder",
      ButtonText: "Open",
    });
    return dir || null;
  },
  // The shell reads the platform's font list; a web page cannot.
  installedFonts: async () => FontLister.Families(),
  // The shell shows the dialog and writes the file; the page supplies only the bytes.
  saveExportFile: async ({ suggestedName, kind, data }) => ({
    ...(await ExportSaver.SaveExportAs(suggestedName, kind, data)),
  }),
  // The one way a page reaches the browser, so the scheme is checked here for every caller: only
  // web addresses leave the app (a javascript: or file: address is refused).
  openUrl: (url) =>
    /^https?:\/\//i.test(url.trim())
      ? Browser.OpenURL(url)
      : Promise.reject(new Error("Only web addresses open in the browser.")),
  setWindowVisible: (visible) => Service.SetWindowVisible(visible),
  toggleFullscreen: () => Window.ToggleFullscreen(),
  resetLocalData: () => Service.ResetLocalData(),
} satisfies Partial<Bridge>;
