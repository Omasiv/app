package schema

import (
	"slices"
	"strings"
)

// Icons are the sidebar icons a collection can name in omasiv.yml, in the order a picker shows them (ADR 0203). The
// shells draw each in their own way; a name not listed here is ignored, and the icon is guessed.
var Icons = []string{
	"doc", "pen", "folder", "briefcase", "note", "clock", "library", "link", "person", "calendar", "book", "media",
	"code", "quote", "tag", "feed", "site",
}

// iconWords are words in a collection's name or label that say what it holds. The first icon whose words match wins.
var iconWords = []struct {
	icon  string
	words []string
}{
	{"pen", []string{"write", "writing", "blog", "post", "article", "essay", "journal", "news", "story", "stories", "column", "newsletter"}},
	{"briefcase", []string{"work", "job", "career", "experience", "portfolio", "client", "case", "employment"}},
	{"folder", []string{"project", "app", "product", "side"}},
	{"note", []string{"note", "memo", "idea", "scratch", "thought", "til", "fragment"}},
	{"clock", []string{"now", "today", "update", "changelog", "log", "timeline", "history", "uses"}},
	{"library", []string{"reference", "bookmark", "reading", "saved", "favorite", "favourite", "library", "read"}},
	{"link", []string{"link", "resource", "website", "site", "directory"}},
	{"person", []string{"author", "people", "person", "team", "speaker", "member", "about", "bio", "staff", "contributor"}},
	{"calendar", []string{"event", "talk", "schedule", "meetup", "conference", "workshop", "appearance"}},
	{"book", []string{"doc", "guide", "tutorial", "course", "wiki", "handbook", "learn", "lesson", "manual", "page"}},
	{"media", []string{"gallery", "photo", "image", "art", "picture", "design", "illustration"}},
	{"code", []string{"code", "snippet", "recipe", "script", "plugin", "package"}},
	{"quote", []string{"testimonial", "quote", "review", "feedback", "praise"}},
	{"tag", []string{"tag", "category", "topic", "taxonomy"}},
}

// SidebarIcon is the collection's icon: the one it names when that is one of Icons, else one guessed from what it is
// called and, failing that, from its fields: dated entries read as writing, picture-led ones as media.
func (c Collection) SidebarIcon() string {
	if slices.Contains(Icons, c.Icon) {
		return c.Icon
	}
	return GuessIcon(c)
}

// GuessIcon is the icon a collection gets when it names none.
func GuessIcon(c Collection) string {
	have := map[string]bool{}
	for _, w := range iconWordsOf(c.Name + " " + c.Label) {
		have[w] = true
	}
	for _, g := range iconWords {
		for _, w := range g.words {
			if have[stem(w)] {
				return g.icon
			}
		}
	}
	types, names := map[FieldType]bool{}, map[string]bool{}
	for _, f := range c.Fields {
		types[f.Type] = true
		names[strings.ToLower(f.Name)] = true
	}
	switch {
	case types[Date] || types[DateTime]:
		return "pen"
	case types[Image] && !types[Markdown]:
		return "media"
	case names["url"] || names["link"]:
		return "link"
	}
	return "doc"
}

// iconWordsOf splits a name into lower-case words, each stemmed.
func iconWordsOf(s string) []string {
	parts := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' })
	for i, p := range parts {
		parts[i] = stem(p)
	}
	return parts
}

// stem makes "projects" and "project", or "stories" and "story", the same word.
func stem(w string) string {
	switch {
	case len(w) > 3 && strings.HasSuffix(w, "ies"):
		return w[:len(w)-3] + "y"
	case len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss"):
		return w[:len(w)-1]
	}
	return w
}
