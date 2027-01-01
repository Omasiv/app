# 0287: A Bluesky post takes a link card or pictures, chosen in the publish sheet

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none. Amends 0199 (what the sheet shows of a post) and 0253 (what a job holds).
- Related: 0028, 0030, 0199, 0253

## Context

A Bluesky post has one embed: a link card, or up to four pictures. The collection's `linkCard` setting decides, and a post without text takes its pictures
in any case. The publish sheet counted the body's pictures and said "1 picture attached" also when the card went. The only way to send the
pictures of one post was to change the setting for all of them.

## Decision

1. **The sheet says what goes**: "Link card attached", or how many pictures. A picture that will be left out is not counted.
2. **A switch between Link Card and Pictures** is in the Bluesky part when the entry has a picture that can go. It starts on what the collection's setting
   gives, is for this post only, and doesn't change the setting.
3. **With pictures, the link goes at the end of the text** where the collection uses cards and the text does not have it, as before. The sheet
   counts it, so that a text that gets too long is stopped there and not by Bluesky.
4. **An Outbox job has `embed`**: "card", "pictures", or "" for the collection's setting, which a bulk send and every older job have.
5. **A card needs text.** The sheet says so, as Bluesky's post would be refused by the core.

## Consequences

- The choice goes with the job to the user's other devices. A device with an older build that sends the job does not know it, and uses the setting.
- A bulk send has no switch. It says how many pictures go for a post that has no text.
- Revisit trigger: another service gets cards that the app makes.

## Alternatives considered

- **Send both**: Bluesky has no embed with a card and pictures.
- **Change the collection's setting from the sheet**: a choice for one post would change the next ones.

## Verification

`TestOutboxTakesACardOrPictures` (core/bridge), `CrossPublishTests` (OmasivUI).
