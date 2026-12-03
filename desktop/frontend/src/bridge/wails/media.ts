import {
  EntryRef as BoundEntryRef,
  ImageEdit as BoundImageEdit,
  ImageFix as BoundImageFix,
  MediaFileUpload as BoundMediaFileUpload,
  MediaMetadata as BoundMediaMetadata,
  MediaMetadataEdit as BoundMediaMetadataEdit,
  MediaQuery as BoundMediaQuery,
  MediaReplace as BoundMediaReplace,
  MediaUpload as BoundMediaUpload,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import { Edit as BoundMediaEdit } from "../../../bindings/github.com/omasiv/app/core/media";
import type { Bridge } from "@omasiv/bridge";
import { toDraftRef, toRef } from "./shared";

// Media and images: uploads, image edits and conversions, storage bindings, the media library and
// the image fixes on an entry.

export const mediaBridge = {
  addMedia: async (siteId, up) => {
    const r = await Service.AddMedia(
      siteId,
      new BoundMediaUpload({
        attachment: up.attachment ?? false,
        entry: new BoundEntryRef(up.entry),
        base: up.base,
        name: up.name,
        data: up.data,
        media: up.media ?? "",
      }),
    );
    return {
      url: r.url,
      path: r.path,
      width: r.width,
      height: r.height,
      ...(r.draft ? { draft: toDraftRef(r.draft) } : {}),
      ...(r.warnings?.length ? { warnings: [...r.warnings] } : {}),
      ...(r.boundTo ? { boundTo: r.boundTo } : {}),
    };
  },
  uploadMedia: async (siteId, up) => {
    const r = await Service.UploadMedia(
      siteId,
      new BoundMediaFileUpload({
        attachment: up.attachment ?? false,
        name: up.name,
        data: up.data,
        media: up.media ?? "",
        folder: up.folder ?? "",
      }),
    );
    return {
      url: r.url,
      path: r.path,
      width: r.width,
      height: r.height,
      ...(r.warnings?.length ? { warnings: [...r.warnings] } : {}),
    };
  },
  previewImageEdit: async (siteId, e) => {
    const r = await Service.PreviewImageEdit(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return {
      mime: r.mime,
      ext: r.ext,
      data: r.data,
      width: r.width,
      height: r.height,
      size: r.size,
      originalSize: r.originalSize,
    };
  },
  previewImageData: async (data, edit) => {
    const r = await Service.PreviewImageData(
      data,
      BoundMediaEdit.createFrom(JSON.parse(JSON.stringify(edit))),
    );
    return {
      mime: r.mime,
      ext: r.ext,
      data: r.data,
      width: r.width,
      height: r.height,
      size: r.size,
      originalSize: r.originalSize,
    };
  },
  saveImageEdit: async (siteId, e) => {
    const r = await Service.SaveImageEdit(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return { url: r.url, path: r.path, width: r.width, height: r.height };
  },
  convertImage: async (siteId, e) => {
    const r = await Service.ConvertImage(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return JSON.parse(JSON.stringify(r));
  },
  deleteMedia: async (siteId, paths) => {
    await Service.DeleteMedia(siteId, paths);
  },
  deleteStorageMedia: async (siteId, target, keys) => {
    await Service.DeleteStorageMedia(siteId, target, keys);
  },
  replaceMedia: async (siteId, up) => {
    const r = await Service.ReplaceMedia(
      siteId,
      new BoundMediaReplace({ path: up.path, data: up.data }),
    );
    return { url: r.url, path: r.path, width: r.width, height: r.height };
  },
  pdfThumbnail: async (siteId, target, name, revision) => {
    const r = await Service.PDFThumbnail(siteId, target, name, revision);
    return { mime: r.mime, data: r.data };
  },
  getMedia: async (siteId, ref, src) => {
    const r = await Service.GetMedia(siteId, new BoundEntryRef(ref), src);
    return { mime: r.mime, data: r.data };
  },
  listMedia: async (siteId, query) => {
    const page = await Service.ListMedia(siteId, new BoundMediaQuery(query));
    return {
      ...page,
      items: (page.items ?? []).map((item) => ({
        ...item,
        targets: item.targets ?? [],
        versions: item.versions ?? [],
        usage: item.usage ?? [],
        modified: item.modified ? String(item.modified) : undefined,
      })),
      targetStatuses: page.targetStatuses ?? [],
    };
  },
  saveMediaMetadata: async (siteId, edit) =>
    toDraftRef(
      await Service.SaveMediaMetadata(
        siteId,
        new BoundMediaMetadataEdit({
          ...edit,
          metadata: new BoundMediaMetadata(edit.metadata),
        }),
      ),
    ),
  mediaStatus: async (siteId) =>
    ((await Service.MediaStatus(siteId)) ?? []).map((t) => ({
      name: t.name,
      default: t.default,
      storage: t.storage === "s3" ? ("s3" as const) : ("repo" as const),
      input: t.input,
      output: t.output,
      inferred: t.inferred,
      ...(t.bucket ? { bucket: t.bucket } : {}),
      ...(t.endpoint ? { endpoint: t.endpoint } : {}),
      ...(t.boundTo ? { boundTo: t.boundTo } : {}),
    })),
  bindStorage: (siteId, media, storageId) => Service.BindStorage(siteId, media, storageId),
  entryImages: async (siteId, ref) =>
    ((await Service.EntryImages(siteId, new BoundEntryRef(ref))) ?? []).map((item) => ({
      ...item,
      ref: toRef(item.ref),
    })),
  fixImage: async (siteId, fix) => {
    const result = await Service.FixImage(
      siteId,
      new BoundImageFix({ ...fix, ref: new BoundEntryRef(fix.ref) }),
    );
    return { draft: toDraftRef(result.draft), changed: result.changed };
  },
} satisfies Partial<Bridge>;
