package bridge

import (
	"context"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// libraryName is the library's folder and setting name under the data directory.
const libraryName = "library"

// libraryReadme is the first file of a new library.
const libraryReadme = "# Library\n\nLinks and notes saved with omasiv.\n"

func librarySlot(dataDir string) account.Slot {
	return account.Slot{Name: libraryName, DataDir: dataDir}
}

func libraryWire(st account.Setting) wire.LibraryStatus {
	return wire.LibraryStatus{Set: st.Set, RepoURL: st.RepoURL, Branch: st.Branch, AccountID: st.AccountID, LastSync: st.LastSync}
}

// LibraryStatus returns the library on this device. Set is false when there is none.
func LibraryStatus(dataDir string) *Reply {
	st, err := librarySlot(dataDir).Status()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibraryCreate makes a device-only library with its first commit, so it works before any remote is set up.
func LibraryCreate(dataDir string) *Reply {
	sig := repo.Signature{Name: "omasiv", When: time.Now()}
	st, err := librarySlot(dataDir).Create(map[string][]byte{"README.md": []byte(libraryReadme)}, "Start the library", sig)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibraryAttach gives the device-only library a remote at url and pushes it there. The remote must not have the branch
// yet; a remote that already has it is refused, and the library stays device-only.
func LibraryAttach(dataDir, url, accountID, username, token string, events EventCallback) *Reply {
	st, err := librarySlot(dataDir).Attach(context.Background(), url, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibrarySet clones the library at url on branch, which must exist there, as this device's library.
func LibrarySet(dataDir, url, branch, accountID, username, token string, events EventCallback) *Reply {
	st, err := librarySlot(dataDir).Set(context.Background(), url, branch, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibraryReplace downloads the library at url in place of the linked one that is here. A failure changes nothing. Changes that
// were not synced are lost, so the shell asks first.
func LibraryReplace(dataDir, url, branch, accountID, username, token string, events EventCallback) *Reply {
	st, err := librarySlot(dataDir).Replace(context.Background(), url, branch, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibraryUnlink takes the remote away and keeps the local library, which is device-only again.
func LibraryUnlink(dataDir string) *Reply {
	st, err := librarySlot(dataDir).Unlink()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(libraryWire(st))}
}

// LibraryRemove deletes the library on this device. A device-only library is refused unless onlyCopy is set,
// which says that the user agreed to lose the only copy.
func LibraryRemove(dataDir string, onlyCopy bool) *Reply {
	if err := librarySlot(dataDir).Remove(onlyCopy); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}
