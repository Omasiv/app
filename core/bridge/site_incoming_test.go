package bridge

import (
	"os"
	"os/exec"
	"testing"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestSiteIncomingSaysWhenAFetchWouldBringSomething(t *testing.T) {
	srv := testgit.New(t)
	url := readSite(t, srv, readFiles())
	dir := cloneFor(t, url)
	incoming := func(want bool, when string) {
		t.Helper()
		var in wire.SyncIncoming
		mustValue(t, SiteIncoming(dir, "", ""), &in)
		if in.Incoming != want {
			t.Fatalf("%s: incoming = %v, want %v", when, in.Incoming, want)
		}
	}
	incoming(false, "just cloned")

	other := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", other, "-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("clone", "-q", url, ".")
	git("commit", "-q", "--allow-empty", "-m", "elsewhere")
	git("push", "-q", url, "main")
	incoming(true, "a commit on the remote")

	if r := Fetch(dir, "", "", nil); r.Code != "" {
		t.Fatalf("Fetch: %+v", r)
	}
	incoming(false, "after fetch")
}
