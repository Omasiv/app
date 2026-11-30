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
