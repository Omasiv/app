import { Menu } from "@pressroom/components";
import { SPEEDS } from "./audioMemory";
import { setSpeed, useAudioSession } from "./audioSession";

/** Playback speed: the current speed is the button; one press opens the list and one more picks. */
export function SpeedMenu({ placement = "bottom" }: { placement?: "top" | "bottom" }) {
  const { speed } = useAudioSession();
  return (
    <Menu
      label="Playback speed"
      placement={placement}
      trigger={`${speed}×`}
      items={SPEEDS.map((n) => ({
        label: `${n}×`,
        checked: n === speed,
        onSelect: () => setSpeed(n),
      }))}
    />
  );
}
