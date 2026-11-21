import { isNoLibrary, type Bridge } from "@pressroom/bridge";
import type { ReferenceSource } from "@pressroom/editor";

/** Saved items in the library, for the editor's Reference picker. */
export function librarySource(bridge: Bridge): ReferenceSource {
  return {
    list: async () => {
      try {
        const items = await bridge.listSaved();
        return items.map((x) => ({
          id: x.id,
          title: x.title,
          url: x.url,
          site: x.site,
          ...(x.discussion ? { discussion: x.discussion } : {}),
          ...(x.note ? { note: x.note } : {}),
        }));
      } catch (e) {
        if (isNoLibrary(e))
          throw new Error("Set up a library to reference saved items (Library in the sidebar).");
        throw e;
      }
    },
    copy: async (id) => {
      const it = await bridge.getSaved(id);
      return { text: it.copyText, highlights: it.highlightList.map((h) => h.text) };
    },
  };
}
