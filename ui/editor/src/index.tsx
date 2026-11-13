import { useEffect, useState } from "react";
import type { Bridge } from "@pressroom/bridge";
export function VersionBadge({ bridge }: { bridge: Bridge }) {
  const [v, setV] = useState("…");
  useEffect(() => { bridge.version().then(setV); }, [bridge]);
  return <span>core {v}</span>;
}
