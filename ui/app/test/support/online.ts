/** Makes the window report itself online or offline (what useOnline reads). */
export const setOnline = (v: boolean) =>
  Object.defineProperty(navigator, "onLine", { value: v, configurable: true });
