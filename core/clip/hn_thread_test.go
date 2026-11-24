package clip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const algoliaStory = `{"id":7,"type":"story","author":"pg","title":"A story","url":"https://a.example/x",
"points":79,"created_at_i":1700000000,"text":null,"children":[
 {"id":8,"type":"comment","author":"ann","text":"<p>First</p>","created_at_i":1700000100,"children":[
   {"id":9,"type":"comment","author":"bob","text":"Reply","created_at_i":1700000200,"children":[]}]},
 {"id":10,"type":"comment","author":null,"text":null,"created_at_i":1700000300,"children":[]},
 {"id":11,"type":"comment","author":null,"text":null,"created_at_i":1700000400,"children":[
   {"id":12,"type":"comment","author":"cy","text":"Under a removed one","created_at_i":1700000500,"children":[]}]}
]}`

func TestHNThreadOf(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/items/7" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(algoliaStory))
	}))
	defer srv.Close()
	th, err := HNThreadOf(context.Background(), srv.Client(), srv.URL, 7)
	if err != nil {
		t.Fatal(err)
	}
	if th.Title != "A story" || th.URL != "https://a.example/x" || th.Points != 79 ||
		th.Author != "pg" {
		t.Fatalf("story = %+v", th)
	}
	if th.Comments != 5 {
		t.Fatalf("Comments = %d, want every comment counted (5)", th.Comments)
	}
	// The removed comment with no replies is dropped; the one with a reply stays, marked.
	if len(th.Replies) != 2 || th.Replies[0].Author != "ann" || len(th.Replies[0].Replies) != 1 {
		t.Fatalf("replies = %+v", th.Replies)
	}
	if !th.Replies[1].Removed || th.Replies[1].Replies[0].Author != "cy" {
		t.Fatalf("removed comment = %+v", th.Replies[1])
	}
	if _, err := HNThreadOf(context.Background(), srv.Client(), srv.URL, 99); err == nil {
		t.Fatal("a missing item should be an error")
	}
}
