// Package fakedevto is an in-process dev.to (Forem API v1) for tests (hard
// rule 7): the key check and article creation, answered with 201. Every
// request to its host is served through Client's transport.
package fakedevto

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

const (
	// Host is the one host the fake answers for.
	Host = "dev.to"
	// Key is the API key the fake accepts until Revoke.
	Key = "key-devto"
)

// Article is an article the fake created.
type Article struct {
	ID                     int64
	URL                    string
	Title, Body, Canonical string
	Description, Cover     string
	Tags                   []string
	Published              bool
	User                   string // the account that made it
}

// Server is the fake. Safe for concurrent use.
type Server struct {
	mu       sync.Mutex
	articles []Article
	revoked  bool
	drop     bool
	// NoURL makes creation answer 201 without a url.
	NoURL bool
	// users maps keys to usernames; Key is tester's.
	users map[string]string
}

// AddKey accepts another key, for the account username.
func (s *Server) AddKey(key, username string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.users == nil {
		s.users = map[string]string{}
	}
	s.users[key] = username
}

// New returns a fake dev.to.
func New() *Server { return &Server{} }

// Client returns an http.Client whose every request is answered by the fake.
func (s *Server) Client() *http.Client {
	return &http.Client{
		Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			s.serve(rec, r)
			s.mu.Lock()
			drop := s.drop && r.Method == http.MethodPost
			if drop {
				s.drop = false
			}
			s.mu.Unlock()
			if drop {
				return nil, errors.New("fakedevto: connection reset")
			}
			return rec.Result(), nil
		}),
	}
}

// Articles returns the articles created, oldest first.
func (s *Server) Articles() []Article {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Article(nil), s.articles...)
}

// Revoke makes every request answer 401.
func (s *Server) Revoke() { s.mu.Lock(); s.revoked = true; s.mu.Unlock() }

// DropNextResponse makes the next creation succeed on the server but fail on the wire.
func (s *Server) DropNextResponse() { s.mu.Lock(); s.drop = true; s.mu.Unlock() }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Hostname() != Host {
		http.NotFound(w, r)
		return
	}
	user := "tester"
	if k := r.Header.Get("api-key"); k != Key {
		user = s.users[k]
	}
	if s.revoked || user == "" {
		http.Error(w, `{"error":"unauthorized","status":401}`, http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/api/users/me":
		_, _ = fmt.Fprintf(w, `{"type_of":"user","id":1,"username":%q}`, user)
	case r.Method == http.MethodPost && r.URL.Path == "/api/articles":
		var in struct {
			Article struct {
				Title       string          `json:"title"`
				Body        string          `json:"body_markdown"`
				Published   bool            `json:"published"`
				Canonical   string          `json:"canonical_url"`
				Description string          `json:"description"`
				Cover       string          `json:"main_image"`
				Tags        json.RawMessage `json:"tags"`
			} `json:"article"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil ||
			strings.TrimSpace(in.Article.Title) == "" {
			http.Error(
				w,
				`{"error":"title can't be blank","status":422}`,
				http.StatusUnprocessableEntity,
			)
			return
		}
		a := Article{
			ID:          int64(len(s.articles) + 1),
			Title:       in.Article.Title,
			Body:        in.Article.Body,
			Canonical:   in.Article.Canonical,
			Description: in.Article.Description,
			Cover:       in.Article.Cover,
			Published:   in.Article.Published,
			Tags:        tags(in.Article.Tags),
			User:        user,
		}
		a.URL = "https://" + Host + "/" + user + "/post-" + string(rune('a'+len(s.articles)))
		s.articles = append(s.articles, a)
		w.WriteHeader(http.StatusCreated)
		if s.NoURL {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": a.ID})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": a.ID, "url": a.URL})
	default:
		http.NotFound(w, r)
	}
}

// tags reads either form dev.to's own docs describe: an array or a comma list.
func tags(raw json.RawMessage) []string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var csv string
	if json.Unmarshal(raw, &csv) == nil && csv != "" {
		for _, t := range strings.Split(csv, ",") {
			list = append(list, strings.TrimSpace(t))
		}
	}
	return list
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
