# 0245: Pinned collections sync through CloudKit

- Status: accepted
- Date: 2026-12-26
- Deciders: the user
- Supersedes: ADR 0244, point 3, and in point 4 that a pin of a collection that is gone goes by itself
- Related: 0099, 0109, 0110, 0122

## Context

Pins were in the settings of one device. The user wants the same pins on every device, which 0244 gave as its reason to
look at this again.

## Decision

1. **Pins are records of the device state**, which one CloudKit record already holds (ADR 0122): the site, the collection,
   its label and icon, when it was pinned, when it changed, and whether it was unpinned. A site has the same id on every
   device (ADR 0109), so a pin does too.
2. **The merge rules are those of ADR 0099.** The later change wins for each pin, and an unpinned one stays as a removal so
   that it reaches the other devices. The order is the one they were pinned in, over all devices.
3. **A pin is saved on the device first**, then sent. It follows the device's iCloud setting (ADR 0110): with sync off, the
   pins stay on the device.
4. **Reading a site no longer removes a pin.** A collection that is not there may only be missing from this device's older
   copy, and the removal would reach every device. The person unpins it. Labels and icons are still brought up to date.
5. **Removing a site takes its pins away on every device**, as the site itself goes.
6. **Pins in the settings move once** to the synced list at the next launch, and leave the settings when it is saved.

## Consequences

- The CloudKit schema does not change: the state is one `Data` field.
- A build from before this decision saves the list without pins. The next sync of a newer build puts its own back.
- A device with an older copy of a site can bring back an older label until a device with a newer copy opens the site.
- A pin of a deleted collection stays until it is unpinned.

## Alternatives considered

- **Keep the list of pins as one value**: two devices that pin at the same time would lose one of the changes.
- **Write the pins to the site's repository**: they are the person's choice, and a site can have several people.

## Verification

`PinTests` (OmasivSync) and `PinnedCollectionTests` (OmasivUI), with two devices on one in-memory backing. Not yet checked
with iCloud on two devices.
