import { Notice } from "@pressroom/components";
import { errorText, type Bridge } from "@pressroom/bridge";
import { useEffect, useState } from "react";
import { MAP_WORDS as W } from "./words";

/** One map. A placeholder until the canvas lands: it reads the map and shows its title. */
export function MapScreen({ bridge, mapId }: { bridge: Bridge; mapId: string }) {
  const [title, setTitle] = useState<string | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    bridge.getMap(mapId).then(
      (m) => live && setTitle(m.title),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, mapId]);

  if (error) return <Notice kind="error">{error}</Notice>;
  if (title === null) return <p className="pr-status">{W.mapLoading}</p>;
  return (
    <section aria-label={title} className="pr-maps">
      <h2>{title}</h2>
    </section>
  );
}
