package reader

import "testing"

func TestYoutubeEmbeds(t *testing.T) {
	const thumb = `<p><a href="https://www.youtube.com/watch?v=abc123XYZ_-"><img src="https://i.ytimg.com/vi/abc123XYZ_-/hqdefault.jpg" alt="`
	tests := []struct {
		name, in, want string
	}{
		{"no iframe is unchanged", `<p>a <b>b</b></p>`, `<p>a <b>b</b></p>`},
		{"youtube", `<iframe src="https://www.youtube.com/embed/abc123XYZ_-?si=x" title="A &amp; B"></iframe>`, thumb + `A &amp; B"></a></p>`},
		{"no cookie, no title, no closing tag", `<IFRAME width=560 src='https://www.youtube-nocookie.com/embed/abc123XYZ_-'>`, thumb + `Video"></a></p>`},
		{"protocol relative", `<iframe src="//youtube.com/embed/abc123XYZ_-"></iframe>`, thumb + `Video"></a></p>`},
		{"other player stays", `<iframe src="https://player.vimeo.com/video/1"></iframe>`, `<iframe src="https://player.vimeo.com/video/1"></iframe>`},
		{"bad id stays", `<iframe src="https://www.youtube.com/embed/short"></iframe>`, `<iframe src="https://www.youtube.com/embed/short"></iframe>`},
		{"javascript stays", `<iframe src="javascript:alert(1)//youtube.com/embed/abc123XYZ_-"></iframe>`, `<iframe src="javascript:alert(1)//youtube.com/embed/abc123XYZ_-"></iframe>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := youtubeEmbeds(tt.in); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestFillBodyKeepsAYoutubeVideo(t *testing.T) {
	var it Item
	fillBody(&it, `<p>Look:</p><iframe src="https://www.youtube.com/embed/abc123XYZ_-" title="Talk"></iframe>`, true, "https://blog.example", "")
	want := "Look:\n\n[![Talk](https://i.ytimg.com/vi/abc123XYZ_-/hqdefault.jpg)](https://www.youtube.com/watch?v=abc123XYZ_-)"
	if it.Content != want {
		t.Errorf("got  %q\nwant %q", it.Content, want)
	}
}
