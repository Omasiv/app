/** The largest file the app sends to the core (the core refuses more). */
export const MAX_UPLOAD = 20 << 20;

/** A file's bytes as base64, for the bridge. */
export function fileToBase64(file: File): Promise<string> {
  if (file.size > MAX_UPLOAD)
    return Promise.reject(new Error(`${file.name} is larger than ${MAX_UPLOAD >> 20} MB`));
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => {
      const s = String(r.result);
      resolve(s.slice(s.indexOf(",") + 1));
    };
    r.onerror = () => reject(r.error ?? new Error(`could not read ${file.name}`));
    r.readAsDataURL(file);
  });
}
