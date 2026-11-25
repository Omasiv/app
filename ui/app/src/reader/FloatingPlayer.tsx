import {
  Button,
  Cover,
  FloatingPanel,
  IconButton,
  Popover,
  Progress,
  RowButton,
  Slider,
} from "@pressroom/components";
import { useState } from "react";
import { Icon } from "./icons";
import { clock } from "./AudioPlayer";
import {
  nextSpeed,
  playTrack,
  seek,
  skipNext,
  stopTrack,
  toggle,
  unqueue,
  useAudioSession,
} from "./audioSession";

/**
 * The player that follows you: shown wherever you are while something is loaded and its post is
 * not the one open. Compact (cover, title, play) until you press expand. Choosing the title goes
 * back to the post.
 */
export function FloatingPlayer({ onOpen }: { onOpen(sourceId: string, itemId: string): void }) {
  const s = useAudioSession();
  const t = s.track;
  const [open, setOpen] = useState(false);
  if (!t || s.shown.includes(t.url)) return null;
  const share = s.length > 0 ? s.at / s.length : 0;
  return (
    <FloatingPanel label="Now playing" storageKey="pr-reader-float-pos" width={open ? 420 : 280}>
      <div className="rd-float-top">
        <Cover src={t.image} size={32} />
        <button
          type="button"
          className="rd-float-info"
          title="Go to the post"
          onClick={() => onOpen(t.sourceId, t.itemId)}
        >
          <b>{t.title}</b>
          <span>{t.from}</span>
        </button>
        {open && (
          <IconButton label="Back 15 seconds" onPress={() => seek(s.at - 15)}>
            <Icon name="back15" />
          </IconButton>
        )}
        <IconButton label={s.playing ? "Pause" : "Play"} onPress={toggle}>
          <Icon name={s.playing ? "pause" : "play"} />
        </IconButton>
        {open && (
          <>
            <IconButton label="Forward 30 seconds" onPress={() => seek(s.at + 30)}>
              <Icon name="fwd30" />
            </IconButton>
            {s.queue.length > 0 && (
              <>
                <IconButton label="Next episode" onPress={skipNext}>
                  <Icon name="skip" />
                </IconButton>
                <Popover
                  placement="top"
                  trigger={
                    <Button
                      size="small"
                      variant="ghost"
                      title="Up next"
                      aria-label={`Up next, ${s.queue.length} queued`}
                    >
                      {`${s.queue.length} next`}
                    </Button>
                  }
                >
                  <ul className="rd-queue" aria-label="Up next">
                    {s.queue.map((q) => (
                      <li key={q.url}>
                        <RowButton onPress={() => playTrack(q)}>
                          <span className="rd-queue-t">
                            <b>{q.title}</b>
                            <span>{q.from}</span>
                          </span>
                        </RowButton>
                        <IconButton
                          label={`Remove ${q.title} from the queue`}
                          onPress={() => unqueue(q.url)}
                        >
                          <Icon name="close" />
                        </IconButton>
                      </li>
                    ))}
                  </ul>
                </Popover>
              </>
            )}
            <Button
              size="small"
              variant="ghost"
              title="Playback speed"
              aria-label={`Speed ${s.speed}×. Change speed`}
              onPress={nextSpeed}
            >
              {`${s.speed}×`}
            </Button>
            <IconButton label="Stop and close" onPress={stopTrack}>
              <Icon name="close" />
            </IconButton>
          </>
        )}
        <IconButton label={open ? "Smaller" : "Expand"} onPress={() => setOpen((v) => !v)}>
          <Icon name={open ? "shrink" : "expand"} />
        </IconButton>
      </div>
      {open ? (
        <div className="rd-float-seek">
          <span aria-hidden="true">{clock(s.at)}</span>
          <Slider
            label="Position"
            value={Math.min(s.at, s.length > 0 ? s.length : 0)}
            max={s.length > 0 ? s.length : 1}
            valueText={`${clock(s.at)}${s.length > 0 ? ` of ${clock(s.length)}` : ""}`}
            disabled={s.length <= 0}
            onChange={seek}
          />
          <span aria-hidden="true">{s.length > 0 ? clock(s.length) : "--:--"}</span>
        </div>
      ) : (
        <div className="rd-float-prog">
          <Progress value={share} label="Played" />
        </div>
      )}
    </FloatingPanel>
  );
}
