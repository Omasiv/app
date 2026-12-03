import type { Bridge } from "@omasiv/bridge";
import { accountsBridge } from "./accounts";
import { appBridge } from "./app";
import { atprotoBridge } from "./atproto";
import { blueskyBridge } from "./bluesky";
import { cleanupBridge } from "./cleanup";
import { contentBridge } from "./content";
import { crosspostBridge } from "./crosspost";
import { deployBridge } from "./deploy";
import { devtoBridge } from "./devto";
import { feedBridge } from "./feed";
import { fediverseBridge } from "./fediverse";
import { libraryBridge } from "./library";
import { linksBridge } from "./links";
import { mapsBridge } from "./maps";
import { mediaBridge } from "./media";
import { micropubBridge } from "./micropub";
import { notesBridge } from "./notes";
import { outboxBridge } from "./outbox";
import { previewBridge } from "./preview";
import { queueBridge } from "./queue";
import { readerBridge } from "./reader";
import { schemaBridge } from "./schema";
import { searchBridge } from "./search";
import { seoBridge } from "./seo";
import { sitecopyBridge } from "./sitecopy";
import { sitesBridge } from "./sites";
import { taxonomyBridge } from "./taxonomy";

// The desktop shell's Bridge, assembled from one module per scope. Each scope's module is typed
// with `satisfies Partial<Bridge>`, so a misspelt key fails there and a missing one fails here.
export const wailsBridge: Bridge = {
  ...appBridge,
  ...sitesBridge,
  ...searchBridge,
  ...accountsBridge,
  ...schemaBridge,
  ...taxonomyBridge,
  ...contentBridge,
  ...linksBridge,
  ...previewBridge,
  ...queueBridge,
  ...mediaBridge,
  ...feedBridge,
  ...readerBridge,
  ...cleanupBridge,
  ...libraryBridge,
  ...notesBridge,
  ...mapsBridge,
  ...sitecopyBridge,
  ...seoBridge,
  ...deployBridge,
  ...atprotoBridge,
  ...blueskyBridge,
  ...fediverseBridge,
  ...micropubBridge,
  ...devtoBridge,
  ...crosspostBridge,
  ...outboxBridge,
};
