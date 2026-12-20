package bridge

import (
	"bytes"
	"context"
	"time"

	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// readerName is the Reader repository's folder and setting name under the data directory.
const readerName = "reader"

// readerReadme is the first file of a new Reader repository.
const readerReadme = "# Reader\n\nThe feeds followed with omasiv, as `subscriptions.opml`. Any feed reader can import it.\n"

func readerSlot(dataDir string) account.Slot {
	return account.Slot{Name: readerName, DataDir: dataDir}
}

func readerRepoWire(st account.Setting) wire.ReaderRepo {
	return wire.ReaderRepo{Set: st.Set, RepoURL: st.RepoURL, Branch: st.Branch, AccountID: st.AccountID, LastSync: st.LastSync}
}

// ReaderRepoStatus returns the Reader's repository on this device. Set is false when there is none.
func ReaderRepoStatus(dataDir string) *Reply {
	st, err := readerSlot(dataDir).Status()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoCreate makes a device-only Reader repository whose first commit holds an empty subscriptions file.
func ReaderRepoCreate(dataDir string) *Reply {
	var opml bytes.Buffer
	if err := reader.WriteOPML(&opml, "Subscriptions", nil); err != nil {
		return failureReply(err)
	}
	seed := map[string][]byte{"README.md": []byte(readerReadme), reader.SubscriptionsFile: opml.Bytes()}
	sig := repo.Signature{Name: "omasiv", When: time.Now()}
	st, err := readerSlot(dataDir).Create(seed, "Start the reader", sig)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoAttach gives the device-only Reader repository a remote at url and pushes it there.
func ReaderRepoAttach(dataDir, url, accountID, username, token string, events EventCallback) *Reply {
	st, err := readerSlot(dataDir).Attach(context.Background(), url, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoSet clones the Reader repository at url on branch, which must exist there, as this device's Reader repository.
func ReaderRepoSet(dataDir, url, branch, accountID, username, token string, events EventCallback) *Reply {
	st, err := readerSlot(dataDir).Set(context.Background(), url, branch, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoReplace downloads the Reader repository at url in place of the linked one that is here. A failure changes nothing. Changes that
// were not synced are lost, so the shell asks first.
func ReaderRepoReplace(dataDir, url, branch, accountID, username, token string, events EventCallback) *Reply {
	st, err := readerSlot(dataDir).Replace(context.Background(), url, branch, accountID, options(username, token, events))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoUnlink takes the remote away and keeps the local Reader repository.
func ReaderRepoUnlink(dataDir string) *Reply {
	st, err := readerSlot(dataDir).Unlink()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(readerRepoWire(st))}
}

// ReaderRepoRemove deletes the Reader repository on this device. A device-only one is refused unless
// onlyCopy is set, as for LibraryRemove.
func ReaderRepoRemove(dataDir string, onlyCopy bool) *Reply {
	if err := readerSlot(dataDir).Remove(onlyCopy); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}
