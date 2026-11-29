package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestPrepareSiteCopyNoWritesAndUsesPinnedDraft(t *testing.T) {
	_, _, s, source := contentSite(t)
	_, destURL := seedFiles(t, contentFiles)
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/2026-01-05-hello.md")
	fields := map[string]any{"title": "Saved draft", "date": "2026-01-05", "tags": []any{"a", "b"}}
	draft := save(
		t,
		s,
		source.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Fields: fields, Body: strp("Draft body\n")},
	)
	request := SiteCopyPrepareRequest{
		Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: draft.Draft.Rev},
		Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
	}
	before := s.siteCopyOperationCountForTest()
	plan, err := s.PrepareSiteCopy(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if plan.SourceRev != draft.Draft.Rev || plan.SourceFields[0].Value != "Saved draft" {
		t.Fatalf(
			"plan did not pin the saved draft: rev=%q fields=%+v",
			plan.SourceRev,
			plan.SourceFields,
		)
	}
	if before != s.siteCopyOperationCountForTest() {
		t.Fatal("prepare changed operation state")
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, "site-copies")); !os.IsNotExist(err) {
		t.Fatalf("prepare created receipt storage: %v", err)
	}
	if _, err = s.PrepareSiteCopy(context.Background(), SiteCopyPrepareRequest{Source: SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base}, Destination: request.Destination}); err == nil {
		t.Fatal("stale base accepted")
	} else {
		var conflict *ConflictError
		if !errors.As(err, &conflict) || conflict.Kind != ConflictStale {
			t.Fatalf("stale source error = %v, want tagged stale ConflictError", err)
		}
	}
}

func (s *Service) siteCopyOperationCountForTest() int {
	s.siteCopyMu.Lock()
	defer s.siteCopyMu.Unlock()
	return len(s.siteCopyOps)
}

func TestSiteCopyReceiptRejectsCorruptAndFutureVersion(t *testing.T) {
	s := newService(t, t.TempDir())
	id := "018f47d2-3c71-7a1d-8a01-b20d0d8ee9f3"
	dir := filepath.Join(s.dataDir, "site-copies")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := s.siteCopyReceiptPath(id)
	if err := os.WriteFile(path, []byte("not-json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSiteCopyOperation(context.Background(), id); err == nil {
		t.Fatal("corrupt receipt accepted")
	}
	if err := os.WriteFile(path, []byte(`{"version":99,"operationId":"018f47d2-3c71-7a1d-8a01-b20d0d8ee9f3"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetSiteCopyOperation(context.Background(), id); err == nil ||
		!strings.Contains(err.Error(), "unsupported site copy receipt version") {
		t.Fatalf("future-version receipt error = %v", err)
	}
}

func TestReviewSiteCopyRejectsForgedPlan(t *testing.T) {
	_, _, s, source := contentSite(t)
	_, destURL := seedFiles(t, contentFiles)
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/2026-01-05-hello.md")
	plan, err := s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{
			Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	plan.DestinationFields = nil
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{
			Plan:    plan,
			Choices: SiteCopyChoices{Slug: "copy", Mappings: plan.SuggestedMappings},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if review.Fields["title"] != "Hello" {
		t.Fatalf("review trusted caller-modified destination schema: fields=%v", review.Fields)
	}
}

func TestCreateSiteCopyRetryAndRestart(t *testing.T) {
	_, _, s, source := contentSite(t)
	_, destURL := seedFiles(t, contentFiles)
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/2026-01-05-hello.md")
	request := SiteCopyPrepareRequest{
		Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
		Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
	}
	plan, err := s.PrepareSiteCopy(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	choices := SiteCopyChoices{Slug: "copied-hello", Mappings: plan.SuggestedMappings}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !review.CanCreate {
		t.Fatalf("review blocked: %+v", review.Diagnostics)
	}
	create := SiteCopyCreateRequest{
		OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fa",
		Plan:        plan,
		Choices:     choices,
		ReviewToken: review.Token,
	}
	result, err := s.CreateSiteCopy(context.Background(), create)
	if err != nil {
		t.Fatal(err)
	}
	if result.State != "draft" || result.Draft == nil {
		t.Fatalf("create = %+v", result)
	}
	retried, err := s.CreateSiteCopy(context.Background(), create)
	if err != nil {
		t.Fatal(err)
	}
	if retried.Draft == nil || retried.Draft.Rev != result.Draft.Rev {
		t.Fatalf("retry created a different draft: %+v", retried)
	}
	second := create
	second.OperationID = "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fc"
	if _, err = s.CreateSiteCopy(context.Background(), second); err == nil {
		t.Fatal("a second operation claimed or overwrote the first operation's slug")
	}
	created := open(t, s, destination.ID, "posts", result.Draft.Entry.Path)
	updated := save(
		t,
		s,
		destination.ID,
		EntryEdit{
			Ref:    created.Ref,
			Base:   created.Base,
			Fields: map[string]any{"title": "Edited copy"},
			Body:   strp(created.Body),
		},
	)
	status, err := s.GetSiteCopyOperation(context.Background(), create.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if status.State != "draft" || status.Draft == nil || status.Draft.Rev != updated.Draft.Rev {
		t.Fatalf("edited copy status = %+v", status)
	}
	if _, err = s.Publish(context.Background(), destination.ID, updated.Draft, PublishOptions{}); err != nil {
		t.Fatal(err)
	}
	status, err = s.GetSiteCopyOperation(context.Background(), create.OperationID)
	if err != nil || status.State != "published" {
		t.Fatalf("published copy status = %+v, %v", status, err)
	}
	var lastCreateRequest SiteCopyCreateRequest
	createAnother := func(operationID, slug string) SiteCopyResult {
		t.Helper()
		plan, err := s.PrepareSiteCopy(context.Background(), SiteCopyPrepareRequest{
			Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		})
		if err != nil {
			t.Fatal(err)
		}
		choices := SiteCopyChoices{Slug: slug, Mappings: plan.SuggestedMappings}
		review, err := s.ReviewSiteCopy(
			context.Background(),
			SiteCopyReviewRequest{Plan: plan, Choices: choices},
		)
		if err != nil || !review.CanCreate {
			t.Fatalf("review %s: %+v, %v", slug, review, err)
		}
		lastCreateRequest = SiteCopyCreateRequest{
			OperationID: operationID, Plan: plan, Choices: choices, ReviewToken: review.Token,
		}
		result, err := s.CreateSiteCopy(context.Background(), lastCreateRequest)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	deleted := createAnother("018f47d2-3c71-7a1d-8a01-b20d0d8ee9f4", "deleted-copy")
	if err = s.DiscardDraft(context.Background(), destination.ID, *deleted.Draft); err != nil {
		t.Fatal(err)
	}
	deletedStatus, err := s.GetSiteCopyOperation(context.Background(), deleted.OperationID)
	if err != nil || deletedStatus.State != "deleted" {
		t.Fatalf("discarded copy status = %+v, %v", deletedStatus, err)
	}
	unavailable := createAnother("018f47d2-3c71-7a1d-8a01-b20d0d8ee9f5", "removed-copy")
	if err = s.withSiteRepo(destination.ID, "remove copied draft externally", func(repo *gitsync.Repo, _ string, _ fs.FS) error {
		return repo.DiscardDraft(context.Background(), unavailable.Draft.Name, unavailable.Draft.Rev)
	}); err != nil {
		t.Fatal(err)
	}
	unavailableStatus, err := s.GetSiteCopyOperation(context.Background(), unavailable.OperationID)
	if err != nil || unavailableStatus.State != "unavailable" {
		t.Fatalf("externally removed copy status = %+v, %v", unavailableStatus, err)
	}
	retriedUnavailable, err := s.CreateSiteCopy(context.Background(), lastCreateRequest)
	if err != nil || retriedUnavailable.State != "unavailable" {
		t.Fatalf(
			"direct retry after external deletion = %+v, %v; want unavailable",
			retriedUnavailable,
			err,
		)
	}
	restarted, err := New(s.dataDir, s.store, Options{})
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := restarted.CreateSiteCopy(context.Background(), create)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.State != "published" {
		t.Fatalf("restart recovery = %+v", recovered)
	}
	if _, err = restarted.GetSiteCopyOperation(context.Background(), create.OperationID); err != nil &&
		!errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if got := open(t, restarted, source.ID, "posts", e.Ref.Path); got.Fields["title"] != "Hello" {
		t.Fatalf("source changed: %+v", got.Fields)
	}
	changed := create
	changed.Choices = choices
	changed.Choices.Slug = "different-payload"
	if _, err = restarted.CreateSiteCopy(context.Background(), changed); err == nil {
		t.Fatal("completed operation accepted a changed payload")
	}
}

func TestCreateSiteCopyConcurrentDirections(t *testing.T) {
	_, _, s, first := contentSite(t)
	_, secondURL := seedFiles(t, contentFiles)
	second, err := s.AddSite(context.Background(), secondURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	firstEntry := open(t, s, first.ID, "posts", "content/posts/2026-01-05-hello.md")
	secondEntry := open(t, s, second.ID, "posts", "content/posts/2026-01-05-hello.md")
	type operation struct {
		request SiteCopyCreateRequest
		err     error
	}
	requests := make([]SiteCopyCreateRequest, 2)
	for i, pair := range []struct {
		source, dest string
		entry        Entry
		id           string
		slug         string
	}{
		{first.ID, second.ID, firstEntry, "018f47d2-3c71-7a1d-8a01-b20d0d8ee9f1", "from-first"},
		{second.ID, first.ID, secondEntry, "018f47d2-3c71-7a1d-8a01-b20d0d8ee9f2", "from-second"},
	} {
		plan, e := s.PrepareSiteCopy(
			context.Background(),
			SiteCopyPrepareRequest{
				Source: SiteCopySource{
					SiteID: pair.source,
					Entry:  pair.entry.Ref,
					Base:   pair.entry.Base,
				},
				Destination: SiteCopyDestination{SiteID: pair.dest, Collection: "posts"},
			},
		)
		if e != nil {
			t.Fatal(e)
		}
		choices := SiteCopyChoices{Slug: pair.slug, Mappings: plan.SuggestedMappings}
		review, e := s.ReviewSiteCopy(
			context.Background(),
			SiteCopyReviewRequest{Plan: plan, Choices: choices},
		)
		if e != nil || !review.CanCreate {
			t.Fatalf("review %d: %+v, %v", i, review, e)
		}
		requests[i] = SiteCopyCreateRequest{
			OperationID: pair.id,
			Plan:        plan,
			Choices:     choices,
			ReviewToken: review.Token,
		}
	}
	start := make(chan struct{})
	results := make(chan operation, len(requests))
	for _, request := range requests {
		go func(request SiteCopyCreateRequest) {
			<-start
			_, err := s.CreateSiteCopy(context.Background(), request)
			results <- operation{request: request, err: err}
		}(request)
	}
	close(start)
	for range requests {
		select {
		case result := <-results:
			if result.err != nil {
				t.Errorf("concurrent copy %s: %v", result.request.OperationID, result.err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("opposite-direction copies deadlocked")
		}
	}
}

func TestCreateSiteCopyManagedS3FieldMapping(t *testing.T) {
	var mu sync.Mutex
	objects := map[string][]byte{"/source-bucket/cats/photo.jpg": []byte("original")}
	puts, putWrites, gets := 0, 0, 0
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodGet:
			gets++
			data, ok := objects[r.URL.Path]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(data)
		case http.MethodPut:
			puts++
			if r.Header.Get("If-None-Match") != "*" {
				t.Errorf("conditional create header missing")
			}
			data, _ := io.ReadAll(r.Body)
			if _, ok := objects[r.URL.Path]; ok {
				w.WriteHeader(http.StatusPreconditionFailed)
				return
			}
			objects[r.URL.Path] = data
			putWrites++
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer httpServer.Close()
	sourceConfig := fmt.Sprintf(
		"version: 1\nmedia:\n  - name: origin\n    storage: s3\n    output: https://cdn.test/assets\n    s3: {bucket: source-bucket, endpoint: %q, publicUrl: https://cdn.test/assets, prefix: old}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n      - {name: cover, type: image, media: origin}\n",
		httpServer.URL,
	)
	destConfig := fmt.Sprintf(
		"version: 1\nmedia:\n  - name: destination\n    storage: s3\n    output: https://cdn.test/assets\n    s3: {bucket: destination-bucket, endpoint: %q, publicUrl: https://cdn.test/assets, prefix: '{year}/{month}'}\n  - {name: local, input: static/images, output: /images}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n      - {name: hero, type: image, media: destination}\n",
		httpServer.URL,
	)
	entry := "---\ntitle: Original\ncover: https://cdn.test/assets/cats/photo.jpg?width=640#crop\n---\nBody\n"
	_, sourceURL := seedFiles(
		t,
		map[string]string{"pressroom.yml": sourceConfig, "content/posts/source.md": entry},
	)
	_, destURL := seedFiles(t, map[string]string{"pressroom.yml": destConfig})
	s := newService(t, t.TempDir())
	source, err := s.AddSite(context.Background(), sourceURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	identity, err := s.AddStorage(
		AddStorageRequest{
			Label:     "fake",
			Endpoint:  httpServer.URL,
			AccessKey: "access",
			Secret:    "secret",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.BindStorage(source.ID, "origin", identity.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.BindStorage(destination.ID, "destination", identity.ID); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/source.md")
	request := SiteCopyPrepareRequest{
		Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
		Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
	}
	plan, err := s.PrepareSiteCopy(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Assets) != 1 || plan.Assets[0].Kind != "s3" ||
		plan.Assets[0].ObjectKey != "cats/photo.jpg" {
		t.Fatalf("managed S3 URL not inventoried: %+v", plan.Assets)
	}
	asset := plan.Assets[0]
	if len(plan.MediaGroups) != 1 || len(plan.MediaGroups[0].EligibleTargets) != 1 ||
		plan.MediaGroups[0].EligibleTargets[0].Name != "destination" {
		t.Fatalf("S3 source eligible targets = %+v, want only the S3 destination", plan.MediaGroups)
	}
	choices := SiteCopyChoices{
		Slug: "copied",
		Mappings: []SiteCopyMapping{
			{SourcePath: []string{"title"}, DestinationPath: []string{"title"}},
			{SourcePath: []string{"cover"}, DestinationPath: []string{"hero"}},
		},
		Media: []SiteCopyMediaChoice{{GroupID: asset.ID, Action: "copy", Target: "destination"}},
	}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !review.CanCreate {
		t.Fatalf("review blockers: %+v", review.Diagnostics)
	}
	wrongStorageChoices := choices
	wrongStorageChoices.Slug = "wrong-storage"
	wrongStorageChoices.Media = []SiteCopyMediaChoice{
		{GroupID: asset.ID, Action: "copy", Target: "local"},
	}
	wrongReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: wrongStorageChoices},
	)
	if err != nil || wrongReview.CanCreate {
		t.Fatalf("S3-to-repository media choice = %+v, %v; want a blocker", wrongReview, err)
	}
	createRequest := SiteCopyCreateRequest{
		OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fb",
		Plan:        plan,
		Choices:     choices,
		ReviewToken: review.Token,
	}
	copyTime := time.Date(2026, time.January, 31, 23, 59, 0, 0, time.UTC)
	s.now = func() time.Time { return copyTime }
	s.siteCopyTransitionHook = func(stage string) error {
		if stage == "after-put" {
			return errors.New("injected lost PUT response")
		}
		return nil
	}
	if _, err = s.CreateSiteCopy(context.Background(), createRequest); err == nil {
		t.Fatal("after-PUT failure hook did not interrupt")
	}
	copyTime = time.Date(2026, time.February, 1, 0, 1, 0, 0, time.UTC)
	s.siteCopyTransitionHook = func(stage string) error {
		if stage == "after-save-draft" {
			return errors.New("injected lost git response")
		}
		return nil
	}
	if _, err = s.CreateSiteCopy(context.Background(), createRequest); err == nil {
		t.Fatal("after-commit failure hook did not interrupt")
	}
	s.siteCopyTransitionHook = nil
	result, err := s.CreateSiteCopy(context.Background(), createRequest)
	if err != nil {
		t.Fatal(err)
	}
	copied := open(t, s, destination.ID, "posts", result.Draft.Entry.Path)
	if copied.Fields["cover"] != nil {
		t.Fatalf("source field reintroduced: %v", copied.Fields)
	}
	if got, want := copied.Fields["hero"], "https://cdn.test/assets/2026/01/018f47d2-3c71-7a1d-8a01-b20d0d8ee9fb/"+asset.ID+"-photo.jpg?width=640#crop"; got != want {
		t.Fatalf("mapped field = %v, want %s", got, want)
	}
	// A destination path claimed while an object is uploading must remain untouched.
	conflictPlan, err := s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{Source: request.Source, Destination: request.Destination},
	)
	if err != nil {
		t.Fatal(err)
	}
	conflictChoices := choices
	conflictChoices.Slug = "during-upload"
	conflictReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: conflictPlan, Choices: conflictChoices},
	)
	if err != nil || !conflictReview.CanCreate {
		t.Fatalf("conflict review: %+v, %v", conflictReview, err)
	}
	conflictRequest := SiteCopyCreateRequest{
		OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9f8",
		Plan:        conflictPlan,
		Choices:     conflictChoices,
		ReviewToken: conflictReview.Token,
	}
	conflictInjected := false
	s.siteCopyTransitionHook = func(stage string) error {
		if stage != "after-put" || conflictInjected {
			return nil
		}
		conflictInjected = true
		return s.withSiteRepo(
			destination.ID,
			"inject destination collision",
			func(repo *gitsync.Repo, _ string, _ fs.FS) error {
				_, err := repo.SaveDraft(
					context.Background(),
					"posts/during-upload",
					gitsync.Change{
						Files: map[string][]byte{
							"content/posts/during-upload.md": []byte("---\ntitle: Existing\n---\n"),
						},
						Message: "Unrelated destination draft", Author: gitsync.Author{Name: "Test", Email: "test@example.test"},
					},
				)
				return err
			},
		)
	}
	if _, err = s.CreateSiteCopy(context.Background(), conflictRequest); err == nil {
		t.Fatal("creation succeeded after destination path changed during upload")
	} else if !errors.Is(err, ErrExists) {
		t.Fatalf("destination collision error = %v, want actionable path collision", err)
	}
	if !conflictInjected {
		t.Fatal("destination collision hook did not run")
	}
	status, err := s.GetSiteCopyOperation(context.Background(), conflictRequest.OperationID)
	if err != nil || status.State != "incomplete" {
		t.Fatalf("stale destination operation = %+v, %v", status, err)
	}
	s.siteCopyTransitionHook = nil
	// Same endpoint and bucket reuse the existing object despite different upload prefixes.
	_, sameBucketURL := seedFiles(
		t,
		map[string]string{
			"pressroom.yml": strings.Replace(destConfig, "destination-bucket", "source-bucket", 1),
		},
	)
	sameBucket, err := s.AddSite(context.Background(), sameBucketURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.BindStorage(sameBucket.ID, "destination", identity.ID); err != nil {
		t.Fatal(err)
	}
	sameRequest := request
	sameRequest.Destination.SiteID = sameBucket.ID
	samePlan, err := s.PrepareSiteCopy(context.Background(), sameRequest)
	if err != nil {
		t.Fatal(err)
	}
	sameChoices := choices
	sameChoices.Slug = "same-bucket-copy"
	sameReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: samePlan, Choices: sameChoices},
	)
	if err != nil {
		t.Fatal(err)
	}
	sameResult, err := s.CreateSiteCopy(
		context.Background(),
		SiteCopyCreateRequest{
			OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fc",
			Plan:        samePlan,
			Choices:     sameChoices,
			ReviewToken: sameReview.Token,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if sameResult.Reused != 1 {
		t.Fatalf("same storage result = %+v", sameResult)
	}
	sameEntry := open(t, s, sameBucket.ID, "posts", sameResult.Draft.Entry.Path)
	if got, want := sameEntry.Fields["hero"], "https://cdn.test/assets/cats/photo.jpg?width=640#crop"; got != want {
		t.Fatalf("same bucket URL=%v want %s", got, want)
	}
	mu.Lock()
	defer mu.Unlock()
	if puts != 3 || putWrites != 2 || gets != 4 {
		t.Fatalf(
			"retry reconciliation counts: GET=%d PUT attempts=%d writes=%d",
			gets,
			puts,
			putWrites,
		)
	}
	if string(objects["/source-bucket/cats/photo.jpg"]) != "original" {
		t.Fatal("source object changed")
	}
}

func TestReviewSiteCopyResolvesDestinationRelationAndRef(t *testing.T) {
	sourceConfig := "version: 1\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n      - {name: related, type: relation, to: posts}\n      - {name: record, type: ref, file: data/items.yml, key: items}\n"
	destConfig := strings.Replace(sourceConfig, "file: data/items.yml", "file: data/items.yml", 1)
	files := map[string]string{
		"pressroom.yml":           sourceConfig,
		"content/posts/source.md": "---\ntitle: Source\nrelated: content/posts/valid.md\nrecord: published-key\n---\nBody\n",
		"content/posts/valid.md":  "---\ntitle: Valid\n---\n",
		"data/items.yml":          "items:\n  published-key:\n    title: Valid\n",
	}
	_, sourceURL := seedFiles(t, files)
	_, destURL := seedFiles(
		t,
		map[string]string{
			"pressroom.yml":              destConfig,
			"content/posts/valid.md":     files["content/posts/valid.md"],
			"content/posts/alternate.md": "---\ntitle: Alternate\n---\n",
			"data/items.yml":             files["data/items.yml"],
		},
	)
	s := newService(t, t.TempDir())
	source, err := s.AddSite(context.Background(), sourceURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/source.md")
	plan, err := s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{
			Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	choices := SiteCopyChoices{
		Slug: "copy",
		Mappings: []SiteCopyMapping{
			{SourcePath: []string{"title"}, DestinationPath: []string{"title"}},
			{SourcePath: []string{"related"}, DestinationPath: []string{"related"}},
			{SourcePath: []string{"record"}, DestinationPath: []string{"record"}},
		},
	}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !review.CanCreate || review.Fields["related"] != "content/posts/valid.md" ||
		review.Fields["record"] != "published-key" {
		t.Fatalf("resolved references review = %+v", review)
	}
	overrideChoices := choices
	overrideChoices.Fields = map[string]any{"related": "content/posts/alternate.md"}
	overrideReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: overrideChoices},
	)
	if err != nil || !overrideReview.CanCreate ||
		overrideReview.Fields["related"] != "content/posts/alternate.md" {
		t.Fatalf(
			"explicit relation override review = %+v, %v; want override to win",
			overrideReview,
			err,
		)
	}
	e.Fields["related"] = "content/posts/missing.md"
	saved := save(
		t,
		s,
		source.ID,
		EntryEdit{
			Ref:    e.Ref,
			Base:   e.Base,
			Fields: map[string]any{"related": "content/posts/missing.md"},
			Body:   strp(e.Body),
		},
	)
	plan, err = s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{
			Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: saved.Draft.Rev},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	review, err = s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil {
		t.Fatal(err)
	}
	if review.CanCreate {
		t.Fatal("unresolved relation value accepted")
	}
}

func TestCreateSiteCopyRepositoryMediaAndCanonicalContentLinks(t *testing.T) {
	config := func(target, field, mediaName string) string {
		return fmt.Sprintf(
			"version: 1\nmedia:\n  - {name: %s, input: static/images, output: /images}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    url: /articles/{slug}/\n    fields:\n      - {name: title, type: string}\n      - {name: %s, type: image, media: %s}\n      - {name: canonical, type: string}\n",
			target,
			field,
			mediaName,
		)
	}
	body := "![cover](/images/photo.jpg?width=2#crop)\n\n[more](../other.md?view=1#section)\n"
	files := map[string]string{
		"pressroom.yml":           config("origin", "cover", "origin"),
		"content/posts/source.md": "---\ntitle: Original\ncover: /images/photo.jpg\n---\n" + body,
		"static/images/photo.jpg": "original repo bytes",
	}
	_, sourceURL := seedFiles(t, files)
	destinationConfig := strings.Replace(
		config("destination", "hero", "destination"),
		"collections:",
		"  - name: remote\n    storage: s3\n    output: https://cdn.example/remote\n    s3: {bucket: remote, endpoint: https://s3.example, publicUrl: https://cdn.example/remote}\ncollections:",
		1,
	)
	_, destURL := seedFiles(
		t,
		map[string]string{"pressroom.yml": destinationConfig},
	)
	s := newService(t, t.TempDir())
	source, err := s.AddSite(context.Background(), sourceURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := s.AddSite(context.Background(), destURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetLiveURL(source.ID, "https://source.example"); err != nil {
		t.Fatal(err)
	}
	e := open(t, s, source.ID, "posts", "content/posts/source.md")
	plan, err := s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{
			Source:      SiteCopySource{SiteID: source.ID, Entry: e.Ref, Base: e.Base},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if plan.CanonicalURL != "https://source.example/articles/source/" {
		t.Fatalf("canonical URL=%q", plan.CanonicalURL)
	}
	var image SiteCopyAsset
	for _, asset := range plan.Assets {
		if asset.Kind == "image" {
			image = asset
		}
	}
	if image.ID == "" || image.SourcePath != "static/images/photo.jpg" {
		t.Fatalf("repo media inventory = %+v", image)
	}
	if len(plan.MediaGroups) != 1 || len(plan.MediaGroups[0].EligibleTargets) != 1 ||
		plan.MediaGroups[0].EligibleTargets[0].Name != "destination" {
		t.Fatalf(
			"repository source eligible targets = %+v, want only the repository destination",
			plan.MediaGroups,
		)
	}
	choices := SiteCopyChoices{
		Slug: "copy",
		Mappings: []SiteCopyMapping{
			{SourcePath: []string{"title"}, DestinationPath: []string{"title"}},
			{SourcePath: []string{"cover"}, DestinationPath: []string{"hero"}},
		},
		Media: []SiteCopyMediaChoice{
			{GroupID: image.ID, Action: "copy", Target: "destination"},
		},
		CanonicalField: []string{"canonical"},
	}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !review.CanCreate {
		t.Fatalf("review blocked: %+v", review.Diagnostics)
	}
	wrongStorageChoices := choices
	wrongStorageChoices.Slug = "wrong-storage"
	wrongStorageChoices.Media = []SiteCopyMediaChoice{
		{GroupID: image.ID, Action: "copy", Target: "remote"},
	}
	wrongReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: wrongStorageChoices},
	)
	if err != nil || wrongReview.CanCreate {
		t.Fatalf("repository-to-S3 media choice = %+v, %v; want a blocker", wrongReview, err)
	}
	result, err := s.CreateSiteCopy(
		context.Background(),
		SiteCopyCreateRequest{
			OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fd",
			Plan:        plan,
			Choices:     choices,
			ReviewToken: review.Token,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	dest := open(t, s, destination.ID, "posts", result.Draft.Entry.Path)
	if dest.Fields["cover"] != nil || dest.Fields["hero"] != "/images/photo.jpg" ||
		dest.Fields["canonical"] != plan.CanonicalURL {
		t.Fatalf("destination fields=%+v", dest.Fields)
	}
	if !strings.Contains(dest.Body, "https://source.example/articles/other.md?view=1#section") ||
		!strings.Contains(dest.Body, "/images/photo.jpg?width=2#crop") {
		t.Fatalf("destination links lost fidelity: %s", dest.Body)
	}
	if string(files["static/images/photo.jpg"]) != "original repo bytes" {
		t.Fatal("source fixture bytes unexpectedly changed")
	}
	var copied []byte
	err = s.withSiteRepo(
		destination.ID,
		"check copied media",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			drafts, e := draftViews(repo)
			if e != nil {
				return e
			}
			for _, d := range drafts {
				if d.info.Name == result.Draft.Name {
					copied, e = fs.ReadFile(d.fs, "static/images/photo.jpg")
					return e
				}
			}
			return ErrNotFound
		},
	)
	if err != nil || string(copied) != "original repo bytes" {
		t.Fatalf("copied media=%q err=%v", copied, err)
	}
	updatedSource := save(
		t,
		s,
		source.ID,
		EntryEdit{
			Ref:    e.Ref,
			Base:   e.Base,
			Fields: e.Fields,
			Body:   strp("No embedded image reference.\n"),
		},
	)
	overridePlan, err := s.PrepareSiteCopy(
		context.Background(),
		SiteCopyPrepareRequest{
			Source: SiteCopySource{
				SiteID: source.ID,
				Entry:  e.Ref,
				Base:   updatedSource.Draft.Rev,
			},
			Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	overrideChoices := SiteCopyChoices{
		Slug: "field-override",
		Mappings: []SiteCopyMapping{
			{SourcePath: []string{"title"}, DestinationPath: []string{"title"}},
			{SourcePath: []string{"cover"}, DestinationPath: []string{"hero"}},
		},
		Fields: map[string]any{"hero": "https://override.example/photo.jpg"},
	}
	overrideReview, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: overridePlan, Choices: overrideChoices},
	)
	if err != nil || !overrideReview.CanCreate {
		t.Fatalf(
			"explicit image field override review = %+v, %v; want create without a media choice",
			overrideReview,
			err,
		)
	}
	overrideResult, err := s.CreateSiteCopy(
		context.Background(),
		SiteCopyCreateRequest{
			OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8ee9fe",
			Plan:        overridePlan,
			Choices:     overrideChoices,
			ReviewToken: overrideReview.Token,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	overrideEntry := open(t, s, destination.ID, "posts", overrideResult.Draft.Entry.Path)
	if overrideEntry.Fields["hero"] != "https://override.example/photo.jpg" {
		t.Fatalf(
			"explicit field override = %v, want source image not to overwrite it",
			overrideEntry.Fields["hero"],
		)
	}
}

func TestCreateSiteCopyMediaSizeLimits(t *testing.T) {
	tests := []struct {
		name       string
		sizes      []int
		wantCreate bool
		wantError  string
	}{
		{name: "single asset at limit", sizes: []int{20 << 20}, wantCreate: true},
		{name: "single asset above limit", sizes: []int{(20 << 20) + 1}, wantError: "20 MiB"},
		{
			name:       "operation at limit",
			sizes:      []int{16 << 20, 16 << 20, 16 << 20, 16 << 20, 16 << 20, 16 << 20, 4 << 20},
			wantCreate: true,
		},
		{
			name: "operation above limit",
			sizes: []int{
				16 << 20,
				16 << 20,
				16 << 20,
				16 << 20,
				16 << 20,
				16 << 20,
				(4 << 20) + 1,
			},
			wantError: "100 MiB",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s, sourceID, destinationID, entry, plan, choices, review := siteCopySizeFixture(
				t,
				test.sizes,
			)
			result, err := s.CreateSiteCopy(context.Background(), SiteCopyCreateRequest{
				OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8eea00",
				Plan:        plan,
				Choices:     choices,
				ReviewToken: review.Token,
			})
			if test.wantCreate {
				if err != nil || result.State != "draft" {
					t.Fatalf(
						"CreateSiteCopy(%s bytes) = %+v, %v; want draft",
						test.name,
						result,
						err,
					)
				}
				if _, err := os.Stat(filepath.Join(s.dataDir, "site-copies")); err != nil {
					t.Fatalf("CreateSiteCopy(%s bytes) receipt missing: %v", test.name, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf(
					"CreateSiteCopy(%s bytes) error = %v, want %q limit error",
					test.name,
					err,
					test.wantError,
				)
			}
			if drafts := siteCopyDraftCount(t, s, destinationID); drafts != 0 {
				t.Fatalf(
					"CreateSiteCopy(%s bytes) created drafts %+v after limit rejection",
					test.name,
					drafts,
				)
			}
			if got := open(t, s, sourceID, "posts", entry.Ref.Path); got.Fields["title"] != "Sized" {
				t.Fatalf(
					"CreateSiteCopy(%s bytes) changed source title to %v",
					test.name,
					got.Fields["title"],
				)
			}
		})
	}
}

func TestCreateSiteCopyMappedMarkdownFieldPreservesText(t *testing.T) {
	const sourceConfig = "version: 1\nmedia:\n  - {name: origin, input: static/images, output: /images}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n      - name: seo\n        type: object\n        fields:\n          - {name: summary, type: markdown}\n"
	const destinationConfig = "version: 1\nmedia:\n  - {name: destination, input: static/images, output: /images}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n      - {name: description, type: markdown}\n"
	const summary = "Before ![photo](/images/photo.png?width=400#crop) after text."
	_, sourceURL := seedFiles(t, map[string]string{
		"pressroom.yml":           sourceConfig,
		"content/posts/source.md": "---\ntitle: Original\nseo:\n  summary: \"" + summary + "\"\n---\nBody\n",
		"static/images/photo.png": "original bytes",
	})
	_, destinationURL := seedFiles(t, map[string]string{"pressroom.yml": destinationConfig})
	s := newService(t, t.TempDir())
	source, err := s.AddSite(context.Background(), sourceURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := s.AddSite(context.Background(), destinationURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	entry := open(t, s, source.ID, "posts", "content/posts/source.md")
	plan, err := s.PrepareSiteCopy(context.Background(), SiteCopyPrepareRequest{
		Source:      SiteCopySource{SiteID: source.ID, Entry: entry.Ref, Base: entry.Base},
		Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.SourceFields) != 2 ||
		strings.Join(plan.SourceFields[1].Path, ".") != "seo.summary" {
		t.Fatalf(
			"PrepareSiteCopy nested source fields = %+v, want leaf path seo.summary",
			plan.SourceFields,
		)
	}
	if got := plan.SourceFields[1].Value; got != summary {
		t.Fatalf("PrepareSiteCopy nested source value = %#v, want %#v", got, summary)
	}
	if len(plan.Assets) != 1 || len(plan.Assets[0].Occurrences) != 1 ||
		strings.Join(plan.Assets[0].Occurrences[0].FieldPath, ".") != "seo.summary" {
		t.Fatalf(
			"PrepareSiteCopy markdown field asset = %+v, want one nested Markdown occurrence",
			plan.Assets,
		)
	}
	choices := SiteCopyChoices{
		Slug: "mapped-markdown",
		Mappings: []SiteCopyMapping{
			{SourcePath: []string{"title"}, DestinationPath: []string{"title"}},
			{SourcePath: []string{"seo", "summary"}, DestinationPath: []string{"description"}},
		},
		Media: []SiteCopyMediaChoice{
			{GroupID: plan.Assets[0].ID, Action: "copy", Target: "destination"},
		},
	}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil || !review.CanCreate {
		t.Fatalf("ReviewSiteCopy mapped Markdown = %+v, %v", review, err)
	}
	result, err := s.CreateSiteCopy(context.Background(), SiteCopyCreateRequest{
		OperationID: "018f47d2-3c71-7a1d-8a01-b20d0d8eea01",
		Plan:        plan, Choices: choices, ReviewToken: review.Token,
	})
	if err != nil {
		t.Fatal(err)
	}
	created := open(t, s, destination.ID, "posts", result.Draft.Entry.Path)
	want := "Before ![photo](/images/photo.png?width=400#crop) after text."
	if created.Fields["description"] != want {
		t.Fatalf("CreateSiteCopy description = %q, want %q", created.Fields["description"], want)
	}
}

func siteCopySizeFixture(
	t *testing.T,
	sizes []int,
) (*Service, string, string, Entry, SiteCopyPlan, SiteCopyChoices, SiteCopyReview) {
	t.Helper()
	config := "version: 1\nmedia:\n  - {name: images, input: static/images, output: /images}\ncollections:\n  - name: posts\n    path: content/posts\n    filename: \"{slug}.md\"\n    fields:\n      - {name: title, type: string}\n"
	files := map[string]string{
		"pressroom.yml": config,
	}
	var body strings.Builder
	assetFiles := map[string][]byte{}
	for index, size := range sizes {
		name := fmt.Sprintf("asset-%02d.bin", index)
		body.WriteString(fmt.Sprintf("![asset %d](/images/%s)\n", index, name))
		assetFiles[path.Join("static/images", name)] = []byte(strings.Repeat("x", size))
	}
	entryData := []byte("---\ntitle: Sized\n---\n" + body.String())
	files["content/posts/source.md"] = string(entryData)
	_, sourceURL := seedFiles(t, files)
	_, destinationURL := seedFiles(t, map[string]string{"pressroom.yml": config})
	s := newService(t, t.TempDir())
	source, err := s.AddSite(context.Background(), sourceURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := s.AddSite(context.Background(), destinationURL, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	assetFiles["content/posts/source.md"] = entryData
	var draftRev string
	err = s.withSiteRepo(
		source.ID,
		"seed local site copy media draft",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			var saveErr error
			draftRev, saveErr = repo.SaveDraft(context.Background(), "posts/source", gitsync.Change{
				Files: assetFiles, Message: "Seed local test media", Author: gitsync.Author{Name: "Test", Email: "test@example.test"},
			})
			return saveErr
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	entry := open(t, s, source.ID, "posts", "content/posts/source.md")
	if entry.Base != draftRev {
		t.Fatalf("siteCopySizeFixture source base = %s, want local draft %s", entry.Base, draftRev)
	}
	plan, err := s.PrepareSiteCopy(context.Background(), SiteCopyPrepareRequest{
		Source:      SiteCopySource{SiteID: source.ID, Entry: entry.Ref, Base: entry.Base},
		Destination: SiteCopyDestination{SiteID: destination.ID, Collection: "posts"},
	})
	if err != nil {
		t.Fatal(err)
	}
	choices := SiteCopyChoices{Slug: "sized-copy", Mappings: plan.SuggestedMappings}
	for _, asset := range plan.Assets {
		choices.Media = append(
			choices.Media,
			SiteCopyMediaChoice{GroupID: asset.ID, Action: "copy", Target: "images"},
		)
	}
	review, err := s.ReviewSiteCopy(
		context.Background(),
		SiteCopyReviewRequest{Plan: plan, Choices: choices},
	)
	if err != nil || !review.CanCreate {
		t.Fatalf("siteCopySizeFixture review = %+v, %v", review, err)
	}
	return s, source.ID, destination.ID, entry, plan, choices, review
}

func siteCopyDraftCount(t *testing.T, s *Service, siteID string) int {
	t.Helper()
	count := 0
	err := s.withSiteRepo(
		siteID,
		"count site copy test drafts",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			drafts, err := repo.ListDrafts()
			if err == nil {
				count = len(drafts)
			}
			return err
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return count
}
