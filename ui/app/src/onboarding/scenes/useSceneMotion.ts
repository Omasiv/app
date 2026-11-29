import { useEffect, useState } from "react";

const REDUCED_MOTION = "(prefers-reduced-motion: reduce)";

function canAnimate(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") return false;
  if (document.hidden) return false;
  return !window.matchMedia(REDUCED_MOTION).matches;
}

// Whether a scene may animate: motion is allowed and the page is visible.
export function useSceneMotion(): { animate: boolean } {
  const [animate, setAnimate] = useState(canAnimate);

  useEffect(() => {
    if (typeof window === "undefined" || typeof window.matchMedia !== "function") return;
    const query = window.matchMedia(REDUCED_MOTION);
    const update = () => setAnimate(canAnimate());
    query.addEventListener("change", update);
    document.addEventListener("visibilitychange", update);
    return () => {
      query.removeEventListener("change", update);
      document.removeEventListener("visibilitychange", update);
    };
  }, []);

  return { animate };
}
