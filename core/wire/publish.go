package wire

// The publish and sync operations (ADR 0045) push to origin. A path that needs a choice takes one of these sides.
const (
	SideMine   = "mine"   // the draft's version
	SideTheirs = "theirs" // the other version: the publish branch's, or origin's draft when syncing
)
