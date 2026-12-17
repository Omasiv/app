package wire

import (
	"testing"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

// The wire codes must equal the codes the core returns. A change in one place without the other
// fails here.
func TestCodesMatchCore(t *testing.T) {
	pairs := map[string]string{
		CodeAuth:            string(repo.CodeAuth),
		CodeRepoNotFound:    string(repo.CodeRepoNotFound),
		CodeStale:           string(repo.CodeStale),
		CodeRejected:        string(repo.CodeRejected),
		CodeNotFound:        string(repo.CodeNotFound),
		CodeBlobNotLocal:    string(repo.CodeBlobNotLocal),
		CodeNetwork:         string(repo.CodeNetwork),
		CodeInvalid:         string(repo.CodeInvalid),
		CodeConflict:        site.CodeConflict,
		CodeSyncConflict:    site.CodeSyncConflict,
		CodeNoDraft:         site.CodeNoDraft,
		CodeNoPublishBranch: site.CodeNoPublishBranch,
		CodeUnknown:         site.CodeUnknown,
	}
	for wire, core := range pairs {
		if wire != core {
			t.Errorf("wire code %q != core code %q", wire, core)
		}
	}
}
