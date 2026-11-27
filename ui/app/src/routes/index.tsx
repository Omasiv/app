import type { RouteObject } from "react-router";
import { RouteError } from "../errors";
import { Frame } from "./Frame";
import { HomeRoute } from "./HomeRoute";
import { DevRoute } from "./DevRoute";
import { Loading, Welcome } from "./Welcome";
import {
  CollectionRoute,
  DraftsRoute,
  EntryRoute,
  FileRoute,
  HealthRoute,
  DeploysRoute,
  LibraryRoute,
  LibraryNotesRoute,
  LibraryMapsRoute,
  LibraryMapRoute,
  ScratchpadRoute,
  MediaRoute,
  ReaderRoute,
  NewEntryRoute,
  ExploreRoute,
  OverviewRoute,
  SettingsRoute,
  SiteLayout,
  TaxonomiesRoute,
} from "./SiteRoutes";

/**
 * The app's routes (ADR 0038). Home and sites are separate layouts inside the same window; sign-in
 * and add-site have no window chrome at all. `root` holds the shared state and renders the outlet.
 */
export const appRoutes = (root: RouteObject["element"]): RouteObject[] =>
  withErrors([
    {
      element: root,
      // Above every screen: the shell itself failed, so only a reload helps.
      errorElement: <RouteError whole />,
      children: [
        { path: "loading", element: <Loading /> },
        { path: "welcome/:step", element: <Welcome /> },
        {
          element: <Frame mode="home" />,
          children: [
            { path: "home", element: <HomeRoute /> },
            { path: "dev", element: <DevRoute /> },
            { path: "library", element: <LibraryRoute /> },
            { path: "library/notes", element: <LibraryNotesRoute /> },
            { path: "library/notes/:noteId", element: <LibraryNotesRoute /> },
            { path: "library/scratchpad", element: <ScratchpadRoute /> },
            { path: "library/maps", element: <LibraryMapsRoute /> },
            { path: "library/maps/:mapId", element: <LibraryMapRoute /> },
            { path: "reader", element: <ReaderRoute /> },
            { path: "reader/explore", element: <ExploreRoute /> },
            { path: "settings/:tab", element: <SettingsRoute /> },
          ],
        },
        {
          element: <Frame mode="site" />,
          children: [
            {
              path: "sites/:siteId",
              element: <SiteLayout />,
              children: [
                { path: "overview", element: <OverviewRoute /> },
                { path: "media", element: <MediaRoute /> },
                { path: "taxonomies", element: <TaxonomiesRoute /> },
                { path: "collections/:collection", element: <CollectionRoute /> },
                { path: "collections/:collection/new", element: <NewEntryRoute /> },
                { path: "entry", element: <EntryRoute /> },
                { path: "drafts", element: <DraftsRoute /> },
                { path: "health", element: <HealthRoute /> },
                { path: "deploys", element: <DeploysRoute /> },
                { path: "files/:name", element: <FileRoute /> },
                { path: "settings/:tab", element: <SettingsRoute /> },
              ],
            },
          ],
        },
        { path: "*", element: <Loading /> },
      ],
    },
  ]);

/**
 * Every screen gets its own error screen, drawn inside the window's frame (so the sidebar and the
 * way out stay); a layout route without an address passes it on to its children.
 */
function withErrors(routes: RouteObject[]): RouteObject[] {
  return routes.map((r) => {
    const children = r.children ? withErrors(r.children) : undefined;
    const leaf = r.path !== undefined && !r.errorElement;
    return {
      ...r,
      ...(leaf ? { errorElement: <RouteError /> } : {}),
      ...(children ? { children } : {}),
    } as RouteObject;
  });
}
