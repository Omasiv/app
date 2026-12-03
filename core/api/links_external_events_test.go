package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// The app is told when a site's external pass starts, after each link is checked, and when it
// ends: one announcement for the start, one per link, and one for the end.
func TestExternalCheckAnnouncesItsProgress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()
	var urls []string
	for i := 0; i < 6; i++ {
		urls = append(urls, fmt.Sprintf("%s/p/%d", srv.URL, i))
	}

	var mu sync.Mutex
	var announced []string
	s, site := linkSite(t, Options{
		LinkClient:      plainClient(5 * time.Second),
		AllowLocalLinks: true,
		OnExternalCheckChanged: func(id string) {
			mu.Lock()
			defer mu.Unlock()
			announced = append(announced, id)
		},
	}, urls)
	if err := s.StartExternalCheck(site.ID); err != nil {
		t.Fatal(err)
	}
	st := waitIdle(t, s, site.ID)
	if st.Done != len(urls) {
		t.Fatalf("status = %+v", st)
	}

	// the end is announced just after the pass is marked idle, so wait for the full count
	want := len(urls) + 2 // start, one per link, and the end
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(announced)
		mu.Unlock()
		if n == want {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("announced %d changes, want %d", n, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, id := range announced {
		if id != site.ID {
			t.Fatalf("announced site %q, want %q", id, site.ID)
		}
	}
}
