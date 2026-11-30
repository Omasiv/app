package notify

import "fmt"

// CrosspostBody words the summary of a cross-post run: what went up and what failed.
func CrosspostBody(posted, failed int) string {
	switch {
	case failed == 0:
		return fmt.Sprintf("Posted %s.", count(posted, "post"))
	case posted == 0:
		return fmt.Sprintf("%s failed.", count(failed, "post"))
	default:
		return fmt.Sprintf("Posted %s, %d failed.", count(posted, "post"), failed)
	}
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// Targets the messages lead to. The dev test sends everything to the developer tools.
const (
	TargetUpdates = "/settings/about"
	TargetDev     = "/dev"
)

// UpdateReady is the message for an update that is downloaded and ready to restart into.
func UpdateReady(version string) Message {
	return Message{
		Title:  "omasiv " + version + " is ready",
		Body:   "Restart to finish updating.",
		Target: TargetUpdates,
	}
}

// CrosspostDone is the summary of a cross-post run for one site. target is where it leads.
func CrosspostDone(site, target string, posted, failed int) Message {
	return Message{
		Title:  site + ": cross-post finished",
		Body:   CrosspostBody(posted, failed),
		Target: target,
	}
}

// SyncFailed is the message for a site that has started failing to sync. signIn says the person
// must sign in again; otherwise message is the reason.
func SyncFailed(site, target, message string, signIn bool) Message {
	body := message
	if signIn {
		body = "Sign in again to keep syncing."
	}
	return Message{Title: site + ": sync failed", Body: body, Target: target}
}

// Sample is a message of kind, for testing the path it takes. ok is false for an unknown kind.
func Sample(k Kind) (m Message, ok bool) {
	switch k {
	case KindUpdate:
		m = UpdateReady("9.9.9")
	case KindCrosspost:
		m = CrosspostDone("Sample site", TargetDev, 4, 1)
	case KindSync:
		m = SyncFailed("Sample site", TargetDev, "The host did not answer (sample).", false)
	default:
		return Message{}, false
	}
	m.Target = TargetDev // a click on a sample opens the developer tools
	return m, true
}
