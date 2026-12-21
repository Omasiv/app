# 0165: Video episodes play in the player; YouTube videos play in the post when tapped

- Status: accepted
- Date: 2026-12-21
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0154, 0161, 0162

## Context

A post's video file opened in the browser, and the player took only audio. YouTube's channel feeds gave a thumbnail and a
link, and a YouTube player inside a blog post was dropped when its HTML became Markdown, so the video was lost.

YouTube gives no file to play, only its own player, and its terms allow neither another player nor playing in the
background.

## Decision

1. **A video file is an episode**, in the same player as audio: the pill, up next, speed, the sleep timer, chapters and
   AirPlay. In the full player a video fills the window in Apple's own player (AVKit), letterboxed on black, with the
   system's controls, which hide by themselves, full screen and Picture in Picture. Speed and the sleep timer, which
   those controls lack, are beside AirPlay and the list at the top; the list opens over the video at the side. While a video plays,
   these buttons hide with Apple's controls after three seconds with nothing moved, and a move or a tap brings them
   back; they stay while it is paused or the list is open. Upright
   on a phone the video is at the top, with the title and the list under it. With no picture shown it plays on as sound.
2. **A YouTube player in a post's HTML becomes the video's thumbnail linking to it**, `[![title](thumbnail)](watch
   address)`, the same as a channel's own feed gives. Other iframes are dropped as before. A post with no YouTube player
   is converted as before, byte for byte.
3. **The app plays a YouTube link on a thumbnail in the post when it is tapped**: YouTube's player from
   `youtube-nocookie.com` takes the thumbnail's place. Nothing is asked of YouTube until then. "Open in YouTube" is under
   it. It is never in the pill, up next or the background.
4. Playing YouTube through the app's own player was rejected: it breaks YouTube's terms and risks App Store review.

## Consequences

- The Markdown stays readable anywhere: a YouTube video is a linked picture.
- A post kept on the device before this change may keep its old text, without the video, until it is fetched again.
- On the Mac, Picture in Picture is the player's button; it does not start by itself.
- Revisit trigger: other players (Vimeo, PeerTube) in posts.

## Verification

`TestYoutubeEmbeds`, `TestFillBodyKeepsAYoutubeVideo` (core); `audioAndVideoAreEpisodes` and `YouTubeTests` (OmasivUI).
Playback on devices is checked by the user.
