import { useEffect, useState } from "react";
import { errorText, type Bridge, type EditorPayload, type MediaItem } from "@omasiv/bridge";
import { CommandProvider } from "@omasiv/commands";
import { Button, Notice, ToastProvider } from "@omasiv/components";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { fileToBase64 } from "../content/media";
import { useOnline } from "../sync/useOnline";
import { ImageEditor } from "./ImageEditor";
import { fileFromBase64 } from "./mediaFacts";

/**
 * The image editor window (desktop/imageeditor). It takes the image the main window handed over,
 * edits it with the same editor the library uses, and sends the result back to the main window.
 */
export function EditorWindow({
  bridge,
  preferences,
}: {
  bridge: Bridge;
  preferences: PreferenceStore;
}) {
  return (
    <ThemeProvider store={preferences}>
      <ToastProvider>
        <CommandProvider>
          <EditorBody bridge={bridge} />
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>
  );
}

interface Opened {
  payload: EditorPayload;
  item?: MediaItem;
  file?: File;
}

function EditorBody({ bridge }: { bridge: Bridge }) {
  const api = bridge.imageEditor;
  const online = useOnline();
  const [opened, setOpened] = useState<Opened | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!api) {
      setError("The image editor is not available here.");
      return;
    }
    let live = true;
    (async () => {
      try {
        const payload = await api.take();
        const next: Opened =
          payload.kind === "file"
            ? { payload, file: fileFromBase64(payload.data ?? "", payload.name, payload.mime) }
            : { payload, item: await findStored(bridge, payload) };
        if (live) setOpened(next);
      } catch (e) {
        if (live) setError(errorText(e));
      }
    })();
    return () => {
      live = false;
    };
  }, [api, bridge]);

  if (error || !api) {
    return (
      <div className="ie-window-status">
        <Notice kind="error">{error || "The image could not be opened."}</Notice>
        <Button onPress={() => void api?.close()}>Close</Button>
      </div>
    );
  }
  if (!opened) {
    return <p className="ie-window-status">Opening the image…</p>;
  }
  return (
    <ImageEditor
      inWindow
      bridge={bridge}
      siteId={opened.payload.siteId}
      online={online}
      item={opened.item}
      file={opened.file}
      onClose={() => void api.close()}
      onSaved={(ref, converted) =>
        void api.finish({
          kind: converted ? "converted" : "saved",
          ref: converted ?? ref,
        })
      }
      onUse={(edited) =>
        void fileToBase64(edited).then((data) =>
          api.finish({ kind: "used", edited: { name: edited.name, mime: edited.type, data } }),
        )
      }
      onDirtyChange={(dirty) => void api.setDirty(dirty)}
    />
  );
}

/**
 * Finds the stored image by id in its target. The list is paged, so this follows the cursor until
 * the image turns up.
 */
async function findStored(bridge: Bridge, payload: EditorPayload): Promise<MediaItem> {
  let cursor: string | undefined;
  for (;;) {
    const page = await bridge.listMedia(payload.siteId, {
      target: payload.target || undefined,
      cursor,
      limit: 200,
    });
    const hit = page.items.find((i) => i.id === payload.itemId);
    if (hit) return hit;
    if (!page.nextCursor) throw new Error("That image is no longer in the library.");
    cursor = page.nextCursor;
  }
}
