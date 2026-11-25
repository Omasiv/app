import { Button, Cover, IconButton, Slider } from "@pressroom/components";
import type { FeedEnclosure } from "@pressroom/bridge";
import { useEffect } from "react";
import { Icon } from "./icons";
import { Spinner } from "../loading";
import { loadSpot } from "./audioMemory";
import {
  enqueue,
  nextSpeed,
  playTrack,
  seek,
  showing,
  toggle,
  unqueue,
  useAudioSession,
  type Track,
} from "./audioSession";
import { secure } from "./episode";

/** 3723 -> "1:02:03", 95 -> "1:35". */
export function clock(total: number): string {
  const s = Math.max(0, Math.floor(total));
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const r = String(s % 60).padStart(2, "0");
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${r}` : `${m}:${r}`;
}

/** 3723 -> "1 h 2 min", 1830 -> "31 min", 40 -> "1 min". For lists, where a clock is too exact. */
export function runtime(seconds: number): string {
  const min = Math.max(1, Math.round(seconds / 60));
  return min >= 60
    ? `${Math.floor(min / 60)} h ${min % 60 ? `${min % 60} min` : ""}`.trim()
    : `${min} min`;
}

/**
 * An episode's header: cover, show, title and the player. The sound belongs to the app's one
 * player (`audioSession`), so it carries on when you leave the post; this is its face while the
 * post is open. Nothing loads until you press play, and nothing starts by itself.
 */
export function EpisodeHeader({
  enclosure,
  track,
  meta,
  onOpen,
}: {
  enclosure: FeedEnclosure;
  track: Track;
  /** The date and length line under the title. */
  meta: string;
  /** Opens the file in the browser, for when it won't play here. */
  onOpen(): void;
}) {
  const s = useAudioSession();
  const mine = s.track?.url === enclosure.url;
  useEffect(() => showing(enclosure.url), [enclosure.url]);
  const at = mine ? s.at : loadSpot(enclosure.url);
  const length = mine && s.length > 0 ? s.length : enclosure.seconds;
  const playing = mine && s.playing;
  const waiting = mine && s.waiting;
  const failed = mine && s.failed;
  const queued = s.queue.some((q) => q.url === track.url);
  const press = () => (mine ? toggle() : playTrack(track));
  const jump = (to: number) => {
    if (!mine) playTrack(track);
    seek(to);
  };
  const resume = !mine && at > 0;
  return (
    <header className="rd-ep" aria-label={`Episode: ${track.title}`}>
      <Cover src={enclosure.image} size={168} radius={14} fallback={<Icon name="headphones" />} />
      <div className="rd-ep-main">
        <span className="rd-ep-show">{track.from}</span>
        <h1>{track.title}</h1>
        {meta && <span className="rd-ep-meta">{meta}</span>}
        <div className="rd-ep-ctl">
          <Button
            variant="primary"
            icon={waiting ? <Spinner /> : <Icon name={playing ? "pause" : "play"} />}
            aria-label={playing ? "Pause" : "Play"}
            onPress={press}
          >
            {playing ? "Pause" : resume ? `Resume ${clock(at)}` : "Play"}
          </Button>
          <IconButton label="Back 15 seconds" onPress={() => jump(at - 15)}>
            <Icon name="back15" />
          </IconButton>
          <IconButton label="Forward 30 seconds" onPress={() => jump(at + 30)}>
            <Icon name="fwd30" />
          </IconButton>
          <Button
            size="small"
            variant="ghost"
            aria-label={`Speed ${s.speed}×. Change speed`}
            title="Playback speed"
            onPress={nextSpeed}
          >
            {`${s.speed}×`}
          </Button>
          <IconButton
            label={queued ? "Remove from the queue" : "Add to queue"}
            onPress={() => (queued ? unqueue(track.url) : enqueue(track))}
          >
            <Icon name={queued ? "check" : "list"} />
          </IconButton>
        </div>
        <div className="rd-ep-seekrow">
          <span className="rd-ep-time" aria-hidden="true">
            {clock(at)}
          </span>
          <Slider
            label="Position"
            value={Math.min(at, length > 0 ? length : 0)}
            max={length > 0 ? length : 1}
            valueText={`${clock(at)}${length > 0 ? ` of ${clock(length)}` : ""}`}
            disabled={length <= 0}
            onChange={jump}
          />
          <span className="rd-ep-time" aria-hidden="true">
            {length > 0 ? clock(length) : "--:--"}
          </span>
        </div>
        {failed && (
          <p className="rd-audio-err" role="alert">
            This file can't be played here.{" "}
            <Button variant="link" onPress={onOpen}>
              Open it in your browser
            </Button>
          </p>
        )}
      </div>
    </header>
  );
}

/** A video attachment: the plain player, in the body. */
export function VideoAttachment({ enclosure, title }: { enclosure: FeedEnclosure; title: string }) {
  return (
    <section className="rd-audio" aria-label={`Player: ${title}`}>
      <video
        className="rd-video-frame"
        controls
        preload="none"
        poster={enclosure.image ? secure(enclosure.image) : undefined}
        src={enclosure.url}
        playsInline
      />
    </section>
  );
}
